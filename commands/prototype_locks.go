package commands

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// PrototypeLocks — перевірка G0 (кроки 7–9 плану): справжні паралельні транзакції проти
// робочої бази. У `go test` цього не перевірити: кожен тест іде в одній незакомітченій
// транзакції, а транзакції застосунку стають у ній savepoint-ами.
//
// Запуск: laravel prototype:locks
type PrototypeLocks struct{}

func (*PrototypeLocks) Name() string { return "prototype:locks" }
func (*PrototypeLocks) Description() string {
	return "G0: перевірити блокування рядків, after-commit і унікальні ключі на справжній базі"
}

const holdFor = 400 * time.Millisecond

func (*PrototypeLocks) Run(ctx context.Context, c *console.Console) error {
	user := models.User{Name: "lock-probe", Email: fmt.Sprintf("lock-probe-%d@example.test", time.Now().UnixNano()), Password: new("-")}
	if err := model.Create(ctx, &user); err != nil {
		return err
	}
	defer func() { _ = model.Delete(ctx, &user) }()

	failed := 0
	check := func(name string, err error) {
		if err != nil {
			failed++
			c.Line("FAIL  " + name + ": " + err.Error())
			return
		}
		c.Line("ok    " + name)
	}

	forUpdate := func(ctx context.Context) error {
		_, err := model.Query[models.User]().WhereEq("id", user.ID).LockForUpdate().First(ctx)
		return err
	}
	shared := func(ctx context.Context) error {
		_, err := model.Query[models.User]().WhereEq("id", user.ID).SharedLock().First(ctx)
		return err
	}
	raw := func(clause string) func(ctx context.Context) error {
		return func(ctx context.Context) error {
			_, err := db.Select[int64](ctx, "select id from users where id = ? "+clause, user.ID)
			return err
		}
	}

	check("LockForUpdate (модель) блокує другий LockForUpdate NOWAIT",
		expectConflict(ctx, forUpdate, func(ctx context.Context) error {
			_, err := model.Query[models.User]().WhereEq("id", user.ID).LockForUpdate().NoWait().First(ctx)
			return err
		}))

	check("SharedLock пропускає другий SharedLock",
		expectNoConflict(ctx, shared, func(ctx context.Context) error {
			_, err := model.Query[models.User]().WhereEq("id", user.ID).SharedLock().NoWait().First(ctx)
			return err
		}))

	check("SharedLock блокує LockForUpdate NOWAIT (db.Table)",
		expectConflict(ctx, shared, func(ctx context.Context) error {
			_, err := db.Table("users").WhereEq("id", user.ID).LockForUpdate().NoWait().Value[int64](ctx, "id")
			return err
		}))

	// Блокування складу курсу в PHP — FOR NO KEY UPDATE: вставки з зовнішнім ключем на рядок
	// (FOR KEY SHARE) проходять, а другий запис складу чекає.
	check("сирий FOR NO KEY UPDATE пропускає FOR KEY SHARE (вставка з FK)",
		expectNoConflict(ctx, raw("for no key update"), raw("for key share nowait")))
	check("сирий FOR NO KEY UPDATE блокує другий FOR NO KEY UPDATE NOWAIT",
		expectConflict(ctx, raw("for no key update"), raw("for no key update nowait")))

	check("LockForUpdate без NOWAIT чекає, поки перша транзакція завершиться", expectWait(ctx, forUpdate))

	check("AfterCommit не виконується після відкату й виконується один раз після коміту", checkAfterCommit(ctx))

	check("дубль унікального ключа розпізнається db.IsUniqueViolation", func() error {
		dup := models.User{Name: "dup", Email: user.Email, Password: new("-")}
		err := db.Transaction(ctx, func(ctx context.Context) error { return model.Create(ctx, &dup) })
		if !db.IsUniqueViolation(err) {
			return fmt.Errorf("очікували порушення унікальності, отримали %v", err)
		}
		return nil
	}())

	if failed > 0 {
		return fmt.Errorf("%d перевірок не пройшли", failed)
	}
	c.Line("Усі перевірки пройдені.")
	return nil
}

// hold відкриває транзакцію, бере блокування й тримає його holdFor.
func hold(ctx context.Context, lock func(context.Context) error, locked chan<- error) <-chan error {
	done := make(chan error, 1)
	go func() {
		done <- db.Transaction(ctx, func(ctx context.Context) error {
			if err := lock(ctx); err != nil {
				locked <- err
				return err
			}
			locked <- nil
			time.Sleep(holdFor)
			return nil
		})
	}()
	return done
}

func inSecondTx(ctx context.Context, first, second func(context.Context) error) error {
	locked := make(chan error, 1)
	done := hold(ctx, first, locked)
	if err := <-locked; err != nil {
		return fmt.Errorf("перша транзакція не взяла блокування: %w", err)
	}
	err := db.Transaction(ctx, second)
	if holdErr := <-done; holdErr != nil {
		return fmt.Errorf("перша транзакція: %w", holdErr)
	}
	return err
}

func expectConflict(ctx context.Context, first, second func(context.Context) error) error {
	err := inSecondTx(ctx, first, second)
	if err == nil {
		return errors.New("друга транзакція отримала рядок, а мала наткнутися на блокування")
	}
	if db.FailureOf(err) != db.LockTimeout {
		return fmt.Errorf("очікували db.LockTimeout, отримали %v", err)
	}
	return nil
}

func expectNoConflict(ctx context.Context, first, second func(context.Context) error) error {
	return inSecondTx(ctx, first, second)
}

func expectWait(ctx context.Context, lock func(context.Context) error) error {
	start := time.Now()
	if err := inSecondTx(ctx, lock, lock); err != nil {
		return err
	}
	if waited := time.Since(start); waited < holdFor-50*time.Millisecond {
		return fmt.Errorf("друга транзакція не чекала: %v", waited)
	}
	return nil
}

func checkAfterCommit(ctx context.Context) error {
	var runs atomic.Int32
	register := func(ctx context.Context) error {
		return db.AfterCommit(ctx, func(context.Context) error { runs.Add(1); return nil })
	}

	rollback := errors.New("відкат")
	if err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := register(ctx); err != nil {
			return err
		}
		return rollback
	}); !errors.Is(err, rollback) {
		return fmt.Errorf("відкат: %v", err)
	}
	if runs.Load() != 0 {
		return errors.New("AfterCommit виконався після відкату")
	}

	if err := db.Transaction(ctx, func(ctx context.Context) error {
		// Вкладена транзакція — savepoint: функція має чекати зовнішнього коміту.
		return db.Transaction(ctx, register)
	}); err != nil {
		return err
	}
	if n := runs.Load(); n != 1 {
		return fmt.Errorf("після коміту AfterCommit виконався %d разів", n)
	}
	return nil
}
