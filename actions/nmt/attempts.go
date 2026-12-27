package nmt

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/answercheck"
	"app/input"
	"app/models"
)

// grace — скільки після кінця часу ще приймаємо відповідь. Таймер у браузері запускається,
// лише коли сторінка завантажилась, тож на повільному звʼязку спізнюється, а останнє
// збереження йде рівно на його нулі: дорога до сервера не має коштувати балів.
const grace = 15 * time.Second

// Owner — чия спроба: учня, який увійшов, або гостя з ключем у куці.
type Owner struct {
	// UserID — 0 у гостя.
	UserID int64
	// GuestKey — порожній, якщо гість тестів ще не починав.
	GuestKey string
}

// Owns — чи належить спроба цій людині. Спробу гостя, яку ще не перенесено в акаунт,
// видно за ключем і після входу.
func (o Owner) Owns(attempt *models.NmtAttempt) bool {
	if attempt.UserID != nil {
		return *attempt.UserID == o.UserID
	}

	return o.GuestKey != "" && attempt.GuestKey != nil && *attempt.GuestKey == o.GuestKey
}

// ownedBy — та сама умова для запиту; параметри — UserID, GuestKey.
const ownedBy = `(a.user_id = ? or (a.user_id is null and a.guest_key = ? and a.guest_key <> ''))`

// Deadline — коли вийде час спроби; nil — без таймера.
func Deadline(attempt *models.NmtAttempt, test *models.NmtTest) *time.Time {
	if !attempt.WithTimer {
		return nil
	}

	return new(attempt.StartedAt.Add(time.Duration(test.DurationMinutes) * time.Minute))
}

func expired(attempt *models.NmtAttempt, test *models.NmtTest, now time.Time) bool {
	deadline := Deadline(attempt, test)

	return deadline != nil && now.After(deadline.Add(grace))
}

// Start починає спробу. Якщо в людини вже є незавершена спроба цього тесту — повертає
// її: подвійне натискання чи друга вкладка не заводять нову.
func Start(ctx context.Context, owner Owner, testID int64, withTimer bool) (models.NmtAttempt, error) {
	var attempt models.NmtAttempt
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, `select pg_advisory_xact_lock(hashtext('nmt_attempt'), hashtext(?))`,
			fmt.Sprintf("%d|%s", owner.UserID, owner.GuestKey)); err != nil {
			return err
		}
		// Спільний замок: зміна складу й публікація тесту чекають, доки спроба зʼявиться.
		test, err := model.Query[models.NmtTest]().WhereEq("id", testID).SharedLock().First(ctx)
		if err != nil {
			return err
		}

		open, err := db.Select[int64](ctx, `select a.id from nmt_attempts a
			where a.nmt_test_id = ? and a.finished_at is null and `+ownedBy+` order by a.id desc`,
			testID, owner.UserID, owner.GuestKey)
		if err != nil {
			return err
		}
		now := date.Now(ctx)
		for _, id := range open {
			if attempt, err = model.Find[models.NmtAttempt](ctx, id); err != nil {
				return err
			}
			if !expired(&attempt, &test, now) {
				return nil
			}
			if _, err := Finish(ctx, id); err != nil {
				return err
			}
		}
		if !test.IsPublished {
			return input.Invalid("test", "This test is no longer available.")
		}

		attempt = models.NmtAttempt{NmtTestID: testID, WithTimer: withTimer, StartedAt: now}
		if test.Kind == models.NmtFull {
			scale, err := scaleOf(ctx, test.Year)
			if err != nil {
				return err
			}
			if scale != nil {
				attempt.Scale = &scale.Points
			}
		}
		if owner.UserID != 0 {
			attempt.UserID = &owner.UserID
		} else {
			attempt.GuestKey = &owner.GuestKey
		}

		return model.Create(ctx, &attempt)
	})

	return attempt, err
}

// lockAttempt — спроба під замком і її тест.
func lockAttempt(ctx context.Context, id int64) (models.NmtAttempt, models.NmtTest, error) {
	attempt, err := model.Query[models.NmtAttempt]().WhereEq("id", id).LockForUpdate().First(ctx)
	if err != nil {
		return attempt, models.NmtTest{}, err
	}
	test, err := model.Find[models.NmtTest](ctx, attempt.NmtTestID)

	return attempt, test, err
}

// Answer зберігає відповідь, доки спроба відкрита й час не вийшов. Відмова — у полі
// `attempt`: за ним сторінка розуміє, що спробу закрито, і показує результат.
func Answer(ctx context.Context, attemptID, problemID int64, raw json.RawMessage) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		attempt, test, err := lockAttempt(ctx, attemptID)
		if err != nil {
			return err
		}
		if attempt.FinishedAt != nil {
			return input.Invalid("attempt", "This attempt is already finished.")
		}
		if expired(&attempt, &test, date.Now(ctx)) {
			return input.Invalid("attempt", "The time is up.")
		}

		problem, err := model.Query[models.Problem]().
			WhereEq("id", problemID).
			WhereExists(db.Table("nmt_test_problems").
				WhereColumn("nmt_test_problems.problem_id", "=", "problems.id").
				WhereEq("nmt_test_problems.nmt_test_id", test.ID)).
			First(ctx)
		if err != nil {
			return err
		}
		value, err := answercheck.NormalizeAnswerValue(problem.AnswerType, problem.AnswerSpec.V, raw)
		if err != nil {
			return err
		}
		var stored any
		if value != nil {
			stored = db.JSON[json.RawMessage]{V: value}
		}
		_, err = db.Exec(ctx, `insert into nmt_attempt_answers (nmt_attempt_id, problem_id, value) values (?, ?, ?)
			on conflict (nmt_attempt_id, problem_id) do update set value = excluded.value`, attempt.ID, problem.ID, stored)

		return err
	})
}

// TimeIsUp — чи справді вийшов час спроби за годинником сервера.
func TimeIsUp(ctx context.Context, attempt *models.NmtAttempt) (bool, error) {
	test, err := model.Find[models.NmtTest](ctx, attempt.NmtTestID)
	if err != nil {
		return false, err
	}
	deadline := Deadline(attempt, &test)

	return deadline != nil && !date.Now(ctx).Before(*deadline), nil
}

// Finish перевіряє відповіді й записує результат. Повторний виклик нічого не змінює.
// Задача без відповіді — 0 балів. Час завершення не пізніший за кінець відведеного.
func Finish(ctx context.Context, attemptID int64) (models.NmtAttempt, error) {
	var attempt models.NmtAttempt
	err := db.Transaction(ctx, func(ctx context.Context) error {
		var test models.NmtTest
		var err error
		if attempt, test, err = lockAttempt(ctx, attemptID); err != nil || attempt.FinishedAt != nil {
			return err
		}

		items, err := itemsOf(ctx, &attempt)
		if err != nil {
			return err
		}
		score, maxScore := numeric.FromInt(0), numeric.FromInt(0)
		for _, item := range items {
			checked, points := answercheck.Score(item.AnswerType, item.AnswerSpec.V, item.value(), false, int64(item.Points))
			if points == nil {
				// Публікація таких задач не пропускає; якщо тип усе ж не той — 0 балів.
				points = new(numeric.FromInt(0))
			}
			maxScore = maxScore.Add(numeric.FromInt(int64(item.Points)))
			score = score.Add(*points)
			if _, err := db.Exec(ctx, `insert into nmt_attempt_answers (nmt_attempt_id, problem_id, result, points) values (?, ?, ?, ?)
				on conflict (nmt_attempt_id, problem_id) do update set result = excluded.result, points = excluded.points`,
				attempt.ID, item.ProblemID, models.AnswerResult(checked), *points); err != nil {
				return err
			}
		}

		finishedAt := date.Now(ctx)
		if deadline := Deadline(&attempt, &test); deadline != nil && finishedAt.After(*deadline) {
			finishedAt = *deadline
		}

		return model.Update(ctx, &attempt, db.Values{
			"finished_at": finishedAt, "score": score, "max_score": maxScore, "scaled_score": scaledScore(&attempt, score),
		})
	})

	return attempt, err
}

// scaledScore — бал 100–200 за шкалою спроби; nil — тест тематичний або набрано менше за
// перший рядок шкали (поріг не подолано).
func scaledScore(attempt *models.NmtAttempt, score numeric.Decimal) *int16 {
	if attempt.Scale == nil {
		return nil
	}
	for _, point := range attempt.Scale.V {
		if score.Cmp(numeric.FromInt(int64(point.Score))) == 0 {
			return new(int16(point.Result))
		}
	}

	return nil
}

// FinishExpired закриває спроби, у яких вийшов час, а «Завершити» ніхто не натиснув.
// Кожна — окремою транзакцією: збій на одній не лишає відкритими решту.
func FinishExpired(ctx context.Context) (int, error) {
	ids, err := db.Select[int64](ctx, `select a.id from nmt_attempts a join nmt_tests t on t.id = a.nmt_test_id
		where a.finished_at is null and a.with_timer
		and a.started_at + make_interval(mins => t.duration_minutes::int) < ? order by a.id`,
		date.Now(ctx).UTC().Add(-grace))
	if err != nil {
		return 0, err
	}

	finished := 0
	var failures []error
	for _, id := range ids {
		if _, err := Finish(ctx, id); err != nil {
			failures = append(failures, fmt.Errorf("спроба %d: %w", id, err))
			continue
		}
		finished++
	}

	return finished, errors.Join(failures...)
}

// Claim переносить спроби гостя в акаунт учня; повертає, скільки їх було.
func Claim(ctx context.Context, userID int64, guestKey string) (int64, error) {
	if guestKey == "" {
		return 0, nil
	}
	result, err := db.Exec(ctx, `update nmt_attempts set user_id = ?, guest_key = null
		where guest_key = ? and user_id is null`, userID, guestKey)
	if err != nil {
		return 0, err
	}

	return result.RowsAffected()
}
