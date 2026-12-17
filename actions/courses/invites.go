package courses

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/input"
	"app/models"
)

// inviteLifetime — індивідуальний код діє тиждень.
const inviteLifetime = 7 * 24 * time.Hour

// Статуси запрошення: обчислюються, колонки немає.
const (
	InviteActive  = "active"
	InviteUsed    = "used"
	InviteExpired = "expired"
)

// InviteStatus — використане, прострочене чи чинне.
func InviteStatus(ctx context.Context, invite *models.CourseInvite) string {
	switch {
	case invite.UsedAt != nil:
		return InviteUsed
	case !invite.ExpiresAt.After(date.Now(ctx)):
		return InviteExpired
	default:
		return InviteActive
	}
}

// CreateInvite — одноразовий код на 7 днів. З поштою спрацює лише для цього акаунта.
func CreateInvite(ctx context.Context, course *models.Course, creatorID int64, email *string) (models.CourseInvite, error) {
	// Збіг коду з паралельно створеним — нова спроба з іншим кодом.
	for range codeAttempts {
		invite := models.CourseInvite{
			CourseID:  course.ID,
			Email:     email,
			CreatedBy: &creatorID,
			ExpiresAt: date.Now(ctx).Add(inviteLifetime),
		}

		err := db.Transaction(ctx, func(ctx context.Context) error {
			code, err := generateCode(ctx, inviteCodeLength)
			if err != nil {
				return err
			}
			invite.Code = code

			return model.Create(ctx, &invite)
		})
		if !db.IsUniqueViolation(err) {
			return invite, err
		}
	}

	return models.CourseInvite{}, errNoUniqueCode
}

// RevokeInvite видаляє невикористане запрошення (і прострочене теж).
func RevokeInvite(ctx context.Context, invite *models.CourseInvite) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		fresh, err := model.Query[models.CourseInvite]().WhereEq("id", invite.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if fresh.UsedAt != nil {
			return input.Invalid("invite", "This invite has already been used.")
		}

		return model.Delete(ctx, &fresh)
	})
}
