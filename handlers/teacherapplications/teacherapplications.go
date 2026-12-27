// Package teacherapplications — заявка на роль викладача: анкета, статус, скасування.
package teacherapplications

import (
	"time"

	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/accounts"
	"app/actions/users"
	"app/models"
)

// Application — заявка в props сторінки (як TeacherApplicationResource у PHP).
type Application struct {
	ID                 int64                           `json:"id"`
	Subjects           []models.Subject                `json:"subjects"`
	Experience         string                          `json:"experience"`
	Contact            *string                         `json:"contact"`
	Education          *string                         `json:"education"`
	ProfileURL         *string                         `json:"profile_url"`
	WantsOpenReviews   bool                            `json:"wants_open_reviews"`
	Status             models.TeacherApplicationStatus `json:"status"`
	RejectReason       *string                         `json:"reject_reason"`
	ReviewedAt         *time.Time                      `json:"reviewed_at"`
	ReapplyAvailableAt *time.Time                      `json:"reapply_available_at"`
	CreatedAt          time.Time                       `json:"created_at"`
}

func present(a *models.TeacherApplication) *Application {
	if a == nil {
		return nil
	}

	return &Application{
		ID:                 a.ID,
		Subjects:           a.Subjects.V,
		Experience:         a.Experience,
		Contact:            a.Contact,
		Education:          a.Education,
		ProfileURL:         a.ProfileURL,
		WantsOpenReviews:   a.WantsOpenReviews,
		Status:             a.Status,
		RejectReason:       a.RejectReason,
		ReviewedAt:         a.ReviewedAt,
		ReapplyAvailableAt: accounts.ReapplyAvailableAt(a),
		CreatedAt:          a.CreatedAt,
	}
}

// Create — анкета. Після відмови її можна заповнити лише коли мине тиждень.
func Create(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	latest, err := accounts.LatestApplication(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if !accounts.CanReapply(r, latest) {
		return web.Redirect("/application")
	}

	return inertia.Render("Onboarding/TeacherApplication", inertia.Props{
		"email":          user.Email,
		"hasApplication": latest != nil,
	})
}

type Form struct {
	Subjects   []models.Subject `json:"subjects"`
	Experience string           `json:"experience"`
	Contact    *string          `json:"contact"`
	Education  string           `json:"education"`
	// ProfileURL — диплом чи профіль; адміністратор відкриває його як посилання, тому
	// лише http і https.
	ProfileURL       *string `json:"profile_url"`
	WantsOpenReviews bool    `json:"wants_open_reviews"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Subjects, rule.Required, rule.Min(1), rule.Max(3),
			rule.Each(rule.Required, rule.Distinct, rule.In(models.SubjectMath, models.SubjectAlgebra, models.SubjectGeometry)),
		),
		rule.Field(&f.Experience, rule.Required, rule.Max(2000)),
		rule.Field(&f.Contact, rule.Max(255)),
		rule.Field(&f.Education, rule.Required, rule.Max(1000)),
		rule.Field(&f.ProfileURL, rule.URLSchemes("http", "https"), rule.Max(255)),
		rule.Field(&f.WantsOpenReviews, rule.Boolean),
	)
}

// Store подає заявку й веде на сторінку статусу.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	application := users.Application{
		Subjects:         form.Subjects,
		Experience:       form.Experience,
		Education:        form.Education,
		WantsOpenReviews: form.WantsOpenReviews,
	}
	if form.ProfileURL != nil {
		application.ProfileURL = *form.ProfileURL
	}
	if form.Contact != nil {
		application.Contact = *form.Contact
	}
	reviewURL := config.From(r).App.URL + "/admin/teacher-applications"
	if _, err := users.Apply(r, models.CurrentUser(r).ID, application, reviewURL); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/application")
}

// Show — статус заявки: на розгляді чи відхилена з причиною.
func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	latest, err := accounts.LatestApplication(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Onboarding/ApplicationStatus", inertia.Props{
		"email":       user.Email,
		"application": present(latest),
		"canReapply":  accounts.CanReapply(r, latest),
	})
}

// Destroy скасовує заявку, що на розгляді, і повертає до вибору «Хто ви?».
func Destroy(r *web.Request) *web.Response {
	if err := users.CancelApplication(r, models.CurrentUser(r).ID); err != nil {
		return web.Fail(err)
	}

	return accounts.Home(r)
}
