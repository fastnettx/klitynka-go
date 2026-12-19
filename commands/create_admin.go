package commands

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/console"
	"go.laravel.com/date"

	"app/access"
	"app/actions/users"
)

// CreateAdmin — перший адміністратор на сервері (у PHP — make:filament-user і роль
// admin вручну). Пароль вводиться приховано й нікуди не пишеться, пошта одразу
// підтверджена: такий акаунт створює власник сервера сам для себе. Решту адмінів
// і ролі далі змінюють в адмінці.
//
// На сервері: dc run --rm app admin:create
type CreateAdmin struct{}

func (*CreateAdmin) Name() string { return "admin:create" }
func (*CreateAdmin) Description() string {
	return "Створити адміністратора (перший вхід в адмінку)"
}

func (*CreateAdmin) Run(ctx context.Context, c *console.Console) error {
	name, err := c.Ask(ctx, "Імʼя", console.Required())
	if err != nil {
		return err
	}

	email, err := c.Ask(ctx, "Пошта", console.Required(), console.Validate(func(value string) error {
		if !strings.Contains(value, "@") {
			return errors.New("Це не схоже на адресу пошти.")
		}
		return nil
	}))
	if err != nil {
		return err
	}

	password, err := c.Secret(ctx, "Пароль (щонайменше 8 символів)", console.Required(), console.Validate(func(value string) error {
		if len([]rune(value)) < 8 {
			return errors.New("Щонайменше 8 символів.")
		}
		return nil
	}))
	if err != nil {
		return err
	}

	// Ролі й права — ті самі, що засіває деплой; повторний запуск нічого не ламає,
	// а без них першому адміну не було б що призначити.
	if err := access.Seed(ctx); err != nil {
		return err
	}

	user, err := users.CreateByAdmin(ctx, users.NewUser{
		Name:       strings.TrimSpace(name),
		Email:      strings.ToLower(strings.TrimSpace(email)),
		Password:   password,
		VerifiedAt: date.Now(ctx),
		Roles:      []access.Role{access.Admin},
		SetRoles:   true,
	})
	if err != nil {
		return err
	}

	c.Successf("Адміністратора створено: %s. Вхід — /login, адмінка — /admin.", user.Email)

	return nil
}
