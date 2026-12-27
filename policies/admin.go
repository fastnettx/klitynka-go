package policies

import (
	"context"
	"slices"

	"go.laravel.com/auth"

	"app/access"
	"app/models"
)

// Адмінка — як ресурси Filament у PHP-версії: кожна функція Can… повторює свій can…
// (canViewAny, canCreate, canEdit, canDelete…). Права читаються один раз на запит
// (LoadAdminViewer у middleware адмінки), тож сторінка рахує свої прапорці без запитів.

// AdminViewer — глобальні ролі й права користувача, що відкрив адмінку.
type AdminViewer struct {
	UserID      int64
	active      bool
	admin       bool
	permissions []access.Permission
}

// LoadAdminViewer читає ролі й права користувача.
func LoadAdminViewer(ctx context.Context, user *models.User) (*AdminViewer, error) {
	roles, err := access.RolesOf(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	permissions, err := access.PermissionsOf(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	return NewAdminViewer(user, roles, permissions), nil
}

// NewAdminViewer — з уже прочитаних ролей і прав (спільні props кожної сторінки).
func NewAdminViewer(user *models.User, roles []access.Role, permissions []access.Permission) *AdminViewer {
	return &AdminViewer{
		UserID:      user.ID,
		active:      user.IsActive,
		admin:       slices.Contains(roles, access.Admin),
		permissions: permissions,
	}
}

func (v *AdminViewer) can(permission access.Permission) bool {
	return slices.Contains(v.permissions, permission)
}

// panelPermissions — будь-яке з них відкриває адмінку (User::canAccessPanel).
var panelPermissions = []access.Permission{
	access.UsersView, access.CoursesView, access.RolesView, access.PermissionsView,
	access.TeacherApplicationsView, access.LessonRequestsView,
	access.PuzzlesView, access.BonusLessonsView, access.MessageReportsView,
	access.OpenCoursesManage, access.NmtManage,
}

// CanAccessPanel — User::canAccessPanel: активний акаунт і роль адміністратора або
// право переглядати хоч один розділ.
func (v *AdminViewer) CanAccessPanel() bool {
	return v.active && (v.admin || slices.ContainsFunc(panelPermissions, v.can))
}

// Користувачі (UserResource).

func (v *AdminViewer) CanViewUsers() bool  { return v.can(access.UsersView) }
func (v *AdminViewer) CanCreateUser() bool { return v.can(access.UsersCreate) }

// CanEditUser — форма відкривається і тому, хто змінює лише ролі.
func (v *AdminViewer) CanEditUser() bool {
	return v.can(access.UsersUpdate) || v.can(access.UsersRolesUpdate)
}

// CanUpdateUserProfile — імʼя, пошта, підтвердження, пароль.
func (v *AdminViewer) CanUpdateUserProfile() bool { return v.can(access.UsersUpdate) }
func (v *AdminViewer) CanUpdateUserRoles() bool   { return v.can(access.UsersRolesUpdate) }
func (v *AdminViewer) CanDeleteUser() bool        { return v.can(access.UsersDelete) }
func (v *AdminViewer) CanActivateUser() bool      { return v.can(access.UsersActivate) }

// Заявки викладачів (TeacherApplicationResource).

func (v *AdminViewer) CanViewTeacherApplications() bool {
	return v.can(access.TeacherApplicationsView)
}

// CanReviewTeacherApplications — право ухвалювати рішення взагалі.
func (v *AdminViewer) CanReviewTeacherApplications() bool {
	return v.can(access.TeacherApplicationsReview)
}

// CanReviewTeacherApplication — canReview: лише заявка на розгляді.
func (v *AdminViewer) CanReviewTeacherApplication(application *models.TeacherApplication) bool {
	return application.Status == models.ApplicationPending && v.CanReviewTeacherApplications()
}

// Заявки на заняття (LessonRequestResource).

func (v *AdminViewer) CanViewLessonRequests() bool   { return v.can(access.LessonRequestsView) }
func (v *AdminViewer) CanUpdateLessonRequests() bool { return v.can(access.LessonRequestsUpdate) }

// CanSetLessonRequestStatus — кнопка статусу видна, якщо заявка ще не в ньому й не закрита.
func (v *AdminViewer) CanSetLessonRequestStatus(request *models.LessonRequest, status models.LessonRequestStatus) bool {
	return request.Status != status && request.Status != models.LessonRequestClosed && v.CanUpdateLessonRequests()
}

// Курси (CourseResource).

func (v *AdminViewer) CanViewCourses() bool  { return v.can(access.CoursesView) }
func (v *AdminViewer) CanCreateCourse() bool { return v.can(access.CoursesCreate) }
func (v *AdminViewer) CanEditCourse() bool   { return v.can(access.CoursesUpdate) }

// CanDeleteCourses — canDeleteAny: право видаляти курси взагалі.
func (v *AdminViewer) CanDeleteCourses() bool { return v.can(access.CoursesDelete) }

// CanDeleteCourse — canDelete: як і в API, лише курс в архіві.
func (v *AdminViewer) CanDeleteCourse(course *models.Course) bool {
	return course.Status == models.CourseArchived && v.CanDeleteCourses()
}

// Групи (StudyGroupResource) — лише перегляд.

func (v *AdminViewer) CanViewGroups() bool { return v.can(access.CoursesView) }

// Шкали оцінок (GradingScaleResource).

func (v *AdminViewer) CanViewGradingScales() bool { return v.can(access.CoursesView) }

// CanEditGradingScale — лише системну; шкали курсів змінює викладач у застосунку.
func (v *AdminViewer) CanEditGradingScale(isSystem bool) bool {
	return isSystem && v.can(access.CoursesUpdate)
}

// Головоломки (G10) — без відповідника у Filament.

func (v *AdminViewer) CanViewPuzzles() bool  { return v.can(access.PuzzlesView) }
func (v *AdminViewer) CanCreatePuzzle() bool { return v.can(access.PuzzlesCreate) }
func (v *AdminViewer) CanEditPuzzle() bool   { return v.can(access.PuzzlesUpdate) }

// CanDeletePuzzle — лише чернетку: за опубліковану вже могли дати зірки.
func (v *AdminViewer) CanDeletePuzzle(puzzle *models.Puzzle) bool {
	return puzzle.Status == models.PuzzleDraft && v.can(access.PuzzlesDelete)
}

// Бонусні заняття (G10).

func (v *AdminViewer) CanViewBonusLessons() bool   { return v.can(access.BonusLessonsView) }
func (v *AdminViewer) CanManageBonusLessons() bool { return v.can(access.BonusLessonsManage) }

// Доступ (RoleResource, PermissionResource) — лише перегляд.

func (v *AdminViewer) CanViewRoles() bool       { return v.can(access.RolesView) }
func (v *AdminViewer) CanViewPermissions() bool { return v.can(access.PermissionsView) }

// Admin — правило адмінки: allowed уже обчислено з AdminViewer.
func Admin(allowed bool) auth.Ability[models.User] {
	return func(context.Context, *models.User) error { return auth.Allow(allowed) }
}

// Скарги на повідомлення (G16).

func (v *AdminViewer) CanViewMessageReports() bool   { return v.can(access.MessageReportsView) }
func (v *AdminViewer) CanReviewMessageReports() bool { return v.can(access.MessageReportsReview) }

// Відкриті курси (G17): позначка «Відкритий курс», ліміт і вимикач розділу.

func (v *AdminViewer) CanManageOpenCourses() bool { return v.can(access.OpenCoursesManage) }

// Підготовка до НМТ (G14): теми, тести, шкала й вимикач розділу.

func (v *AdminViewer) CanManageNmt() bool { return v.can(access.NmtManage) }
