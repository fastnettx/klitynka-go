package users

import (
	"context"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/access"
	"app/accounts"
	"app/input"
	"app/mails"
	"app/models"
)

// Application — анкета викладача.
type Application struct {
	Subjects   []models.Subject
	Experience string
	Contact    string
}

// Apply подає заявку викладача. Рядок користувача блокується, тож дві паралельні заявки
// не пройдуть. Роль не змінюється до рішення адміністратора. Листи рецензентам ідуть
// після коміту (черга чекає транзакцію).
func Apply(ctx context.Context, userID int64, form Application, reviewURL string) (*models.TeacherApplication, error) {
	var application models.TeacherApplication

	err := db.Transaction(ctx, func(ctx context.Context) error {
		user, err := model.Query[models.User]().WhereEq("id", userID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}

		teacher, err := access.HasRole(ctx, userID, access.Teacher)
		if err != nil {
			return err
		}
		if teacher {
			return input.Invalid("subjects", "You are already a teacher.")
		}

		latest, err := accounts.LatestApplication(ctx, userID)
		if err != nil {
			return err
		}
		if latest != nil && latest.Status == models.ApplicationPending {
			return input.Invalid("subjects", "Your application is already under review.")
		}
		if at := accounts.ReapplyAvailableAt(latest); at != nil && at.After(date.Now(ctx)) {
			return input.Invalid("subjects", "You can apply again after "+at.Format("2006-01-02")+".")
		}

		application = models.TeacherApplication{
			UserID:     userID,
			Subjects:   db.JSON[[]models.Subject]{V: form.Subjects},
			Experience: strings.TrimSpace(form.Experience),
			Status:     models.ApplicationPending,
		}
		if contact := strings.TrimSpace(form.Contact); contact != "" {
			application.Contact = &contact
		}
		if err := model.Create(ctx, &application); err != nil {
			return err
		}
		if err := markOnboarded(ctx, &user); err != nil {
			return err
		}

		return notifyReviewers(ctx, user, application, reviewURL)
	})

	return &application, err
}

// CancelApplication скасовує заявку, що на розгляді.
func CancelApplication(ctx context.Context, userID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		application, err := model.Query[models.TeacherApplication]().
			WhereEq("user_id", userID).
			WhereEq("status", models.ApplicationPending).
			LockForUpdate().
			First(ctx)
		if db.IsNotFound(err) {
			return input.Invalid("application", "There is no application under review.")
		}
		if err != nil {
			return err
		}

		return model.Update(ctx, &application, db.Values{"status": models.ApplicationCancelled})
	})
}

// notifyReviewers — лист кожному активному користувачу з правом розглядати заявки.
func notifyReviewers(ctx context.Context, applicant models.User, application models.TeacherApplication, reviewURL string) error {
	reviewers, err := access.ActiveUsersWith(ctx, access.TeacherApplicationsReview)
	if err != nil {
		return err
	}

	message := mails.TeacherApplicationSubmitted{
		Name:       applicant.Name,
		Email:      applicant.Email,
		Subjects:   application.Subjects.V,
		Experience: application.Experience,
		URL:        reviewURL,
	}
	for _, reviewer := range reviewers {
		if err := mail.To(&reviewer).Queue(ctx, message); err != nil {
			return err
		}
	}

	return nil
}
