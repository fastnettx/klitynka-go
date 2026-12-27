package admin

import (
	"context"
	"time"

	"go.laravel.com/auth/social"
	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"app/models"
)

// ApplicationRow — рядок списку заявок викладачів.
type ApplicationRow struct {
	ID            int64                           `json:"id"`
	User          ApplicantProps                  `json:"user"`
	Subjects      []Option                        `json:"subjects"`
	Status        models.TeacherApplicationStatus `json:"status"`
	StatusLabel   string                          `json:"status_label"`
	RegisteredVia string                          `json:"registered_via"`
	CreatedAt     time.Time                       `json:"created_at"`
	CanReview     bool                            `json:"can_review"`
	// WantsOpenReviews — готовий перевіряти роботи відкритих курсів.
	WantsOpenReviews bool `json:"wants_open_reviews"`
}

// ApplicantProps — заявник.
type ApplicantProps struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// ApplicationCard — картка заявки: рядок списку, анкета й рішення.
type ApplicationCard struct {
	ApplicationRow
	Experience   string         `json:"experience"`
	Contact      *string        `json:"contact"`
	Education    *string        `json:"education"`
	ProfileURL   *string        `json:"profile_url"`
	Reviewer     *ReviewerProps `json:"reviewer"`
	ReviewedAt   *time.Time     `json:"reviewed_at"`
	RejectReason *string        `json:"reject_reason"`
}

// ReviewerProps — хто розглянув заявку.
type ReviewerProps struct {
	Name string `json:"name"`
}

// Applications — TeacherApplicationResource::table: пошук за іменем і поштою заявника,
// фільтр статусу (nil — усі), за датою подання.
func Applications(ctx context.Context, list List, status *models.TeacherApplicationStatus, page pagination.Page, canReview func(*models.TeacherApplication) bool) (*pagination.Paginator[ApplicationRow], error) {
	query := model.Query[models.TeacherApplication]().With("user.social_accounts")
	if list.Search != "" {
		pattern := likePattern(list.Search)
		query = query.WhereRaw(`exists (select 1 from users u where u.id = teacher_applications.user_id
			and (u.name ilike ? escape '!' or u.email ilike ? escape '!'))`, pattern, pattern)
	}
	if status != nil {
		query = query.WhereEq("status", *status)
	}

	applications, err := query.OrderByRaw(list.order("created_at")).Paginate(ctx, page)
	if err != nil {
		return nil, err
	}

	return applications.Map[ApplicationRow](func(application models.TeacherApplication) ApplicationRow {
		return applicationRow(&application, canReview(&application))
	}), nil
}

// Application — картка заявки.
func Application(ctx context.Context, application *models.TeacherApplication, canReview bool) (ApplicationCard, error) {
	if err := model.Load(ctx, application, "user.social_accounts", "reviewer"); err != nil {
		return ApplicationCard{}, err
	}

	card := ApplicationCard{
		ApplicationRow: applicationRow(application, canReview),
		Experience:     application.Experience,
		Contact:        application.Contact,
		Education:      application.Education,
		ProfileURL:     application.ProfileURL,
		ReviewedAt:     application.ReviewedAt,
		RejectReason:   application.RejectReason,
	}
	if application.Reviewer != nil {
		card.Reviewer = &ReviewerProps{Name: application.Reviewer.Name}
	}

	return card, nil
}

func applicationRow(application *models.TeacherApplication, canReview bool) ApplicationRow {
	subjects := make([]Option, len(application.Subjects.V))
	for i, subject := range application.Subjects.V {
		subjects[i] = Option{Value: subject, Label: subject.Label()}
	}

	row := ApplicationRow{
		ID:               application.ID,
		Subjects:         subjects,
		Status:           application.Status,
		StatusLabel:      application.Status.Label(),
		CreatedAt:        application.CreatedAt,
		CanReview:        canReview,
		WantsOpenReviews: application.WantsOpenReviews,
	}
	if user := application.User; user != nil {
		row.User = ApplicantProps{Name: user.Name, Email: user.Email}
		row.RegisteredVia = registeredVia(user)
	}

	return row
}

// registeredVia — як людина входить: пошта, Google або обидва.
func registeredVia(user *models.User) string {
	google := false
	for _, account := range user.SocialAccounts {
		if account.Provider == social.Google {
			google = true
		}
	}
	hasPassword := user.Password != nil && *user.Password != ""

	switch {
	case google && hasPassword:
		return "Пошта + Google"
	case google:
		return "Google"
	default:
		return "Пошта"
	}
}

// ApplicationStatusOptions — статуси для фільтра.
func ApplicationStatusOptions() []Option {
	options := make([]Option, len(models.TeacherApplicationStatuses))
	for i, status := range models.TeacherApplicationStatuses {
		options[i] = Option{Value: status, Label: status.Label()}
	}

	return options
}
