// Package accounts — етап акаунта й домашній екран, як utils/authFlow.js у PHP-версії.
// Людина без ролі ще не користується кабінетом: вона обирає, хто вона (онбординг), або
// чекає рішення щодо заявки викладача. Етап вирішує, куди її пускати й куди вести після входу.
package accounts

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/access"
	"app/models"
)

// Stage — етап акаунта.
type Stage string

const (
	// Ready — є роль: кабінет відкритий.
	Ready Stage = "ready"
	// Onboarding — ролі ще немає: екран «Хто ви?».
	Onboarding Stage = "onboarding"
	// ApplicationPending — заявка викладача на розгляді.
	ApplicationPending Stage = "application-pending"
	// ApplicationRejected — заявку відхилено, ролі немає.
	ApplicationRejected Stage = "application-rejected"
)

// ReapplyAfter — скільки чекати з нової заявкою після відмови.
const ReapplyAfter = 7 * 24 * time.Hour

// Account — те, що треба знати про користувача, щоб вирішити, куди його вести.
type Account struct {
	Roles       []access.Role
	Application *models.TeacherApplication
}

// Load читає ролі й останню заявку викладача.
func Load(ctx context.Context, userID int64) (Account, error) {
	roles, err := access.RolesOf(ctx, userID)
	if err != nil {
		return Account{}, err
	}

	application, err := LatestApplication(ctx, userID)

	return Account{Roles: roles, Application: application}, err
}

// LatestApplication — остання заявка викладача (за id) або nil.
func LatestApplication(ctx context.Context, userID int64) (*models.TeacherApplication, error) {
	application, err := model.Query[models.TeacherApplication]().
		WhereEq("user_id", userID).
		OrderByDesc("id").
		First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &application, nil
}

// Stage — етап за ролями й заявкою.
func (a Account) Stage() Stage {
	if len(a.Roles) > 0 {
		return Ready
	}
	if a.Application == nil {
		return Onboarding
	}

	switch a.Application.Status {
	case models.ApplicationPending:
		return ApplicationPending
	case models.ApplicationRejected:
		return ApplicationRejected
	default:
		return Onboarding
	}
}

// Has — чи є в акаунта роль.
func (a Account) Has(role access.Role) bool {
	return slices.Contains(a.Roles, role)
}

// HomePath — куди вести після входу. Викладач, що водночас учень, бачить кабінет учня.
func (a Account) HomePath() string {
	switch a.Stage() {
	case Onboarding:
		return "/onboarding"
	case ApplicationPending, ApplicationRejected:
		return "/application"
	}

	if a.Has(access.Teacher) && !a.Has(access.Student) {
		return "/dashboard"
	}
	if a.Has(access.Teacher) || a.Has(access.Admin) {
		return coursesPath
	}

	return "/dashboard"
}

// coursesPath — домашній екран адміністратора й викладача-учня. Сторінки курсів
// ще немає (G3), тож поки — кабінет; G3 поверне сюди "/courses", як у PHP-версії.
const coursesPath = "/dashboard"

// ReapplyAvailableAt — коли можна знову подати заявку після відмови, або nil.
func ReapplyAvailableAt(application *models.TeacherApplication) *time.Time {
	if application == nil || application.Status != models.ApplicationRejected || application.ReviewedAt == nil {
		return nil
	}

	at := application.ReviewedAt.Add(ReapplyAfter)

	return &at
}

// CanReapply — чи можна подати нову заявку зараз.
func CanReapply(ctx context.Context, application *models.TeacherApplication) bool {
	at := ReapplyAvailableAt(application)

	return at == nil || !at.After(date.Now(ctx))
}

// Home — редірект на домашній екран поточного користувача, з урахуванням сторінки,
// куди він ішов до входу (лише для готового акаунта, як у PHP-версії).
func Home(r *web.Request) *web.Response {
	account, err := Load(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}

	if account.Stage() == Ready {
		return auth.RedirectIntended(account.HomePath())
	}

	return web.Redirect(account.HomePath())
}

// RequireStage пускає лише користувачів на одному з етапів, інших веде додому.
// Ставиться після auth.Authenticate.
type RequireStage struct {
	Stages []Stage
}

func (m RequireStage) Handle(r *web.Request, next web.Next) *web.Response {
	account, err := Load(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	if slices.Contains(m.Stages, account.Stage()) {
		return next(r)
	}

	return web.Redirect(account.HomePath())
}

// EnsureActive виводить вимкнений акаунт: адмін міг вимкнути його, поки сесія жива.
// У PHP-версії це робило видалення токенів; сесію так не видалиш, тож перевіряємо на вході.
type EnsureActive struct{}

func (EnsureActive) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil || user.IsActive {
		return next(r)
	}

	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "error", "This account has been deactivated.")

	return web.RedirectRoute("login")
}
