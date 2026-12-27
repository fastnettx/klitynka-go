package users

import (
	"context"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/access"
	"app/accounts"
	"app/actions/freelearning"
	"app/input"
	"app/mails"
	"app/models"
)

// Application — анкета викладача.
type Application struct {
	Subjects   []models.Subject
	Experience string
	Contact    string
	Education  string
	ProfileURL string
	// WantsOpenReviews — готовий перевіряти роботи відкритих курсів (діє після схвалення).
	WantsOpenReviews bool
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
			UserID:           userID,
			Subjects:         db.JSON[[]models.Subject]{V: form.Subjects},
			Experience:       strings.TrimSpace(form.Experience),
			Status:           models.ApplicationPending,
			WantsOpenReviews: form.WantsOpenReviews,
		}
		if contact := strings.TrimSpace(form.Contact); contact != "" {
			application.Contact = &contact
		}
		if education := strings.TrimSpace(form.Education); education != "" {
			application.Education = &education
		}
		if profileURL := strings.TrimSpace(form.ProfileURL); profileURL != "" {
			application.ProfileURL = &profileURL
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
		Name:             applicant.Name,
		Email:            applicant.Email,
		Subjects:         application.Subjects.V,
		Experience:       application.Experience,
		WantsOpenReviews: application.WantsOpenReviews,
		URL:              reviewURL,
	}
	if application.Education != nil {
		message.Education = *application.Education
	}
	for _, reviewer := range reviewers {
		if err := mail.To(&reviewer).Queue(ctx, message); err != nil {
			return err
		}
	}

	return nil
}

// alreadyDecided — відмова LockPendingTeacherApplicationService.
const alreadyDecided = "Only an application under review can be decided."

// lockPending — LockPendingTeacherApplicationService: блокує рядки заявника й заявки
// (у такому порядку, як онбординг, що теж скасовує заявку) і перевіряє, що заявка ще
// на розгляді. Тоді «Підтвердити» адміністратора й «увійти як учень» заявника йдуть по
// черзі, а двоє адміністраторів не вирішать ту саму заявку двічі. Викликати в транзакції.
func lockPending(ctx context.Context, applicationID int64) (models.TeacherApplication, models.User, error) {
	application, err := model.Find[models.TeacherApplication](ctx, applicationID)
	if err != nil {
		return application, models.User{}, err
	}
	user, err := model.Query[models.User]().WhereEq("id", application.UserID).LockForUpdate().First(ctx)
	if err != nil {
		return application, user, err
	}
	application, err = model.Query[models.TeacherApplication]().WhereEq("id", applicationID).LockForUpdate().First(ctx)
	if err != nil {
		return application, user, err
	}
	if application.Status != models.ApplicationPending {
		return application, user, input.Invalid("application", alreadyDecided)
	}

	return application, user, nil
}

// Approve — ApproveTeacherApplicationService: людина отримує роль викладача й лист.
// Одна глобальна роль на людину: учень чи батьки, що стали викладачем, більше не мають
// кабінету учня чи батьків (і привʼязок батьків — Sync їх прибирає). Лист у черзі
// чекає коміту.
func Approve(ctx context.Context, applicationID, reviewerID int64, appURL string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		application, user, err := lockPending(ctx, applicationID)
		if err != nil {
			return err
		}

		if err := model.Update(ctx, &application, db.Values{
			"status":      models.ApplicationApproved,
			"reviewed_by": reviewerID,
			"reviewed_at": date.Now(ctx),
		}); err != nil {
			return err
		}

		current, err := access.RolesOf(ctx, user.ID)
		if err != nil {
			return err
		}
		roles := []access.Role{}
		for _, role := range append(current, access.Teacher) {
			if !slices.Contains(access.SelfAssignable, role) && !slices.Contains(roles, role) {
				roles = append(roles, role)
			}
		}
		if err := access.Sync(ctx, user.ID, roles); err != nil {
			return err
		}

		approved := mails.TeacherApplicationApproved{URL: appURL}
		if application.WantsOpenReviews {
			// Згоду людина дала в заявці, але діє вона лише разом із роллю викладача.
			if err := model.Update(ctx, &user, db.Values{"reviews_open_courses": true}); err != nil {
				return err
			}
			enabled, err := freelearning.Enabled(ctx)
			if err != nil {
				return err
			}
			if enabled {
				approved.QueueURL = strings.TrimRight(appURL, "/") + "/open-reviews"
			}
		}

		return mail.To(&user).Queue(ctx, approved)
	})
}

// Reject — RejectTeacherApplicationService: відмова з причиною й лист заявнику.
func Reject(ctx context.Context, applicationID, reviewerID int64, reason, appURL string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		application, user, err := lockPending(ctx, applicationID)
		if err != nil {
			return err
		}

		now := date.Now(ctx)
		if err := model.Update(ctx, &application, db.Values{
			"status":        models.ApplicationRejected,
			"reviewed_by":   reviewerID,
			"reviewed_at":   now,
			"reject_reason": reason,
		}); err != nil {
			return err
		}

		return mail.To(&user).Queue(ctx, mails.TeacherApplicationRejected{
			Reason:      reason,
			ReapplyFrom: now.Add(accounts.ReapplyAfter).Format("02.01.2006"),
			URL:         appURL,
		})
	})
}
