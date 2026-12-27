// Package panel — спільне для сторінок адмінки (заміна панелі Filament): доступ,
// права глядача, меню з лічильниками, розбір пошуку й сортування списків.
package panel

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/admin"
	"app/actions/conversations"
	"app/actions/openreviews"
	"app/actions/puzzles"
	"app/models"
	"app/policies"
)

type contextKey struct{}

// Access пускає в адмінку лише того, кому її відкриває User::canAccessPanel; іншим — 403.
// Ставиться після auth.Authenticate і accounts.EnsureActive.
type Access struct{}

func (Access) Handle(r *web.Request, next web.Next) *web.Response {
	viewer, err := policies.LoadAdminViewer(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	if !viewer.CanAccessPanel() {
		return web.Abort(http.StatusForbidden)
	}

	return next(r.WithContext(context.WithValue(r.Context(), contextKey{}, viewer)))
}

// Viewer — права того, хто відкрив адмінку (зібрані middleware Access).
func Viewer(ctx context.Context) *policies.AdminViewer {
	viewer, _ := ctx.Value(contextKey{}).(*policies.AdminViewer)
	if viewer == nil {
		return &policies.AdminViewer{}
	}

	return viewer
}

// Authorize — 403, якщо правило адмінки не дозволяє.
func Authorize(r *web.Request, allowed bool) error {
	return auth.Authorize(r, policies.Admin(allowed))
}

// NavItem — пункт меню адмінки.
type NavItem struct {
	Key   string  `json:"key"`
	Label string  `json:"label"`
	Href  string  `json:"href"`
	Badge *int    `json:"badge"`
	Group *string `json:"group"`
}

const accessGroup = "Доступ"

// Nav — розділи, які глядач може бачити, у порядку navigationSort Filament.
// Лічильники — як getNavigationBadge: нових заявок; нуль — без лічильника.
func Nav(ctx context.Context, viewer *policies.AdminViewer) ([]NavItem, error) {
	group := accessGroup
	items := []NavItem{}

	if viewer.CanViewLessonRequests() {
		count, err := admin.NewLessonRequestsCount(ctx)
		if err != nil {
			return nil, err
		}
		items = append(items, NavItem{Key: "lesson-requests", Label: "Заявки на заняття", Href: "/admin/lesson-requests", Badge: badge(count)})
	}
	if viewer.CanViewTeacherApplications() {
		count, err := admin.PendingApplicationsCount(ctx)
		if err != nil {
			return nil, err
		}
		items = append(items, NavItem{Key: "teacher-applications", Label: "Заявки викладачів", Href: "/admin/teacher-applications", Badge: badge(count)})
	}
	if viewer.CanViewUsers() {
		items = append(items, NavItem{Key: "users", Label: "Користувачі", Href: "/admin/users"})
	}
	if viewer.CanViewCourses() {
		items = append(items, NavItem{Key: "courses", Label: "Курси", Href: "/admin/courses"})
	}
	if viewer.CanViewGroups() {
		items = append(items, NavItem{Key: "groups", Label: "Групи", Href: "/admin/groups"})
	}
	if viewer.CanViewGradingScales() {
		items = append(items, NavItem{Key: "grading-scales", Label: "Шкали оцінок", Href: "/admin/grading-scales"})
	}
	if viewer.CanViewPuzzles() {
		items = append(items, NavItem{Key: "puzzles", Label: "Головоломки", Href: "/admin/puzzles"})
	}
	if viewer.CanViewBonusLessons() {
		count, err := puzzles.PendingBonusLessonsCount(ctx)
		if err != nil {
			return nil, err
		}
		items = append(items, NavItem{Key: "bonus-lessons", Label: "Бонусні заняття", Href: "/admin/bonus-lessons", Badge: badge(count)})
	}
	if viewer.CanViewMessageReports() {
		count, err := conversations.PendingReportsCount(ctx)
		if err != nil {
			return nil, err
		}
		items = append(items, NavItem{Key: "message-reports", Label: "Скарги на повідомлення", Href: "/admin/message-reports", Badge: badge(count)})
	}
	if viewer.CanManageOpenCourses() {
		// Число — роботи відкритих курсів, які чекають у черзі й ніким не взяті.
		count, err := openreviews.WaitingCount(ctx)
		if err != nil {
			return nil, err
		}
		items = append(items, NavItem{Key: "free-learning", Label: "Відкриті курси", Href: "/admin/free-learning", Badge: badge(count)})
	}
	if viewer.CanManageNmt() {
		items = append(items, NavItem{Key: "nmt", Label: "Підготовка до НМТ", Href: "/admin/nmt"})
	}
	if viewer.CanViewRoles() {
		items = append(items, NavItem{Key: "roles", Label: "Ролі", Href: "/admin/roles", Group: &group})
	}
	if viewer.CanViewPermissions() {
		items = append(items, NavItem{Key: "permissions", Label: "Права", Href: "/admin/permissions", Group: &group})
	}

	return items, nil
}

func badge(count int) *int {
	if count == 0 {
		return nil
	}

	return &count
}

// Render — сторінка адмінки: props сторінки, `can` і спільне `admin` = {nav, can}.
func Render(r *web.Request, component string, props inertia.Props, can map[string]bool) *web.Response {
	nav, err := Nav(r, Viewer(r))
	if err != nil {
		return web.Fail(err)
	}
	if can == nil {
		can = map[string]bool{}
	}

	props["admin"] = inertia.Props{"nav": nav, "can": can}
	props["can"] = can

	return inertia.Render(component, props)
}

// Sort — колонка й напрям сортування списку.
type Sort struct {
	Column    string `json:"column"`
	Direction string `json:"direction"`
}

// Desc — чи за спаданням.
func (s Sort) Desc() bool { return s.Direction == "desc" }

// ParseSort — ?sort=&direction= з адреси; невідома колонка чи напрям — як за замовчуванням.
func ParseSort(r *web.Request, columns []string, fallback Sort) Sort {
	query := r.URL.Query()
	column := query.Get("sort")
	if !slices.Contains(columns, column) {
		return fallback
	}

	direction := query.Get("direction")
	if direction != "asc" && direction != "desc" {
		direction = "asc"
	}

	return Sort{Column: column, Direction: direction}
}

// Search — ?search= без пробілів по краях.
func Search(r *web.Request) string {
	return strings.TrimSpace(r.URL.Query().Get("search"))
}

// Ternary — фільтр «так / ні / усі» з ?name=1|0; інше — nil.
func Ternary(r *web.Request, name string) *bool {
	switch r.URL.Query().Get(name) {
	case "1", "true":
		value := true
		return &value
	case "0", "false":
		value := false
		return &value
	}

	return nil
}

// ID — ціле додатне з ?name=; інше — nil.
func ID(r *web.Request, name string) *int64 {
	id, err := strconv.ParseInt(r.URL.Query().Get(name), 10, 64)
	if err != nil || id <= 0 {
		return nil
	}

	return &id
}

// Nullable — "" як nil для props filters.
func Nullable(value string) *string {
	if value == "" {
		return nil
	}

	return &value
}

// RuleBroken — текст порушеного бізнес-правила (input.Invalid з дії), якщо err — саме
// воно. Filament показував такі відмови сповіщенням, а не помилкою поля.
func RuleBroken(err error) (string, bool) {
	var invalid *web.InputError
	if !errors.As(err, &invalid) || len(invalid.Fields) == 0 || len(invalid.Fields[0].Messages) == 0 {
		return "", false
	}

	return invalid.Fields[0].Messages[0], true
}

// Refuse — відмова сповіщенням: флеш `error` і назад.
func Refuse(r *web.Request, message string) *web.Response {
	inertia.Flash(r, "error", message)

	return web.Back()
}
