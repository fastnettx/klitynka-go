package users

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/input"
	"app/models"
)

// Register створює акаунт без ролі й надсилає лист для підтвердження пошти. Людина не
// входить, доки не підтвердить адресу, — так у PHP-версії.
func Register(ctx context.Context, name, email, password string) (*models.User, error) {
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return nil, err
	}

	user := models.User{Name: name, Email: email, Password: &hashed}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &user); err != nil {
			if db.IsUniqueViolation(err) {
				// Дві одночасні реєстрації: перевірку унікальності пройшли обидві.
				return input.Invalid("email", "The email has already been taken.")
			}
			return err
		}
		if err := event.Dispatch(ctx, auth.Registered[models.User]{User: user}); err != nil {
			return err
		}

		// Лист у черзі чекає коміту транзакції.
		return SendVerificationLink(ctx, &user)
	})

	return &user, err
}
