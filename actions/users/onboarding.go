package users

import (
	"context"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/access"
	"app/input"
	"app/models"
)

// Onboard — вибір «Хто ви?»: учень або батьки, один раз. Роль викладача так не взяти —
// для неї заявка. Незавершена заявка викладача скасовується: людина передумала.
// Рядок користувача блокується першим, як і в рішенні щодо заявки (G8), тож вибір
// ролі й схвалення заявки не перетнуться.
func Onboard(ctx context.Context, userID int64, role access.Role) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		user, err := model.Query[models.User]().WhereEq("id", userID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}

		roles, err := access.RolesOf(ctx, userID)
		if err != nil {
			return err
		}
		if slices.ContainsFunc(roles, func(r access.Role) bool { return r != access.Admin }) {
			return input.Invalid("role", "The role has already been chosen.")
		}

		if _, err := model.Query[models.TeacherApplication]().
			WhereEq("user_id", userID).
			WhereEq("status", models.ApplicationPending).
			Update(ctx, db.Values{"status": models.ApplicationCancelled}); err != nil {
			return err
		}

		if err := access.Assign(ctx, userID, role); err != nil {
			return err
		}

		return markOnboarded(ctx, &user)
	})
}

// markOnboarded ставить onboarded_at, якщо його ще немає.
func markOnboarded(ctx context.Context, user *models.User) error {
	if user.OnboardedAt != nil {
		return nil
	}

	return model.Update(ctx, user, db.Values{"onboarded_at": date.Now(ctx)})
}
