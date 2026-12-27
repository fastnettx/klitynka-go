// Package access — глобальні ролі й права (заміна spatie/permission).
//
// Глобальна роль каже, ким людина є на платформі; що вона може в конкретному
// курсі, вирішує роль у курсі (models.EnrollmentRole) у політиках. Набір ролей і
// прав задає лише Seed — адмінка їх тільки показує, як у PHP-версії з розділу 12.
package access

import (
	"context"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Role — назва глобальної ролі.
type Role string

const (
	Admin   Role = "admin"
	Teacher Role = "teacher"
	Student Role = "student"
	Parent  Role = "parent"
)

// Roles — усі ролі по порядку.
var Roles = []Role{Admin, Teacher, Student, Parent}

// Label — назва ролі для адмінки; невідома роль показується як є.
func (r Role) Label() string {
	switch r {
	case Admin:
		return "Адміністратор"
	case Teacher:
		return "Викладач"
	case Student:
		return "Учень"
	case Parent:
		return "Батьки"
	default:
		return string(r)
	}
}

// SelfAssignable — ролі, які людина обирає сама на екрані «Хто ви?».
// Викладачем стають лише через заявку, яку підтверджує адміністратор.
var SelfAssignable = []Role{Student, Parent}

// Permission — глобальне право (PermissionsGlobalEnum у PHP).
type Permission string

const (
	RolesView                 Permission = "roles.view"
	PermissionsView           Permission = "permissions.view"
	UsersView                 Permission = "users.view"
	UsersCreate               Permission = "users.create"
	UsersUpdate               Permission = "users.update"
	UsersDelete               Permission = "users.delete"
	UsersActivate             Permission = "users.activate"
	UsersRolesUpdate          Permission = "users.roles.update"
	CoursesView               Permission = "courses.view"
	CoursesCreate             Permission = "courses.create"
	CoursesUpdate             Permission = "courses.update"
	CoursesDelete             Permission = "courses.delete"
	CoursesArchive            Permission = "courses.archive"
	CoursesMembersManage      Permission = "courses.members.manage"
	TopicsManage              Permission = "topics.manage"
	ProblemsCreate            Permission = "problems.create"
	ProblemsManage            Permission = "problems.manage"
	TeacherApplicationsView   Permission = "teacher-applications.view"
	TeacherApplicationsReview Permission = "teacher-applications.review"
	LessonRequestsView        Permission = "lesson-requests.view"
	LessonRequestsUpdate      Permission = "lesson-requests.update"
	PuzzlesView               Permission = "puzzles.view"
	PuzzlesCreate             Permission = "puzzles.create"
	PuzzlesUpdate             Permission = "puzzles.update"
	PuzzlesDelete             Permission = "puzzles.delete"
	BonusLessonsView          Permission = "bonus-lessons.view"
	BonusLessonsManage        Permission = "bonus-lessons.manage"
	// Скарги на повідомлення в розмовах (G16).
	MessageReportsView   Permission = "message-reports.view"
	MessageReportsReview Permission = "message-reports.review"
	// Відкриті курси (G17): позначати курс відкритим і керувати лімітом; брати
	// роботи відкритих курсів зі спільної черги.
	OpenCoursesManage Permission = "open-courses.manage"
	OpenReviewsTake   Permission = "open-reviews.take"
	// Підготовка до НМТ (G14): теми, тести, шкала балів — лише адміністратор.
	NmtManage Permission = "nmt.manage"
)

// Permissions — усі права по порядку.
var Permissions = []Permission{
	RolesView, PermissionsView,
	UsersView, UsersCreate, UsersUpdate, UsersDelete, UsersActivate, UsersRolesUpdate,
	CoursesView, CoursesCreate, CoursesUpdate, CoursesDelete, CoursesArchive, CoursesMembersManage,
	TopicsManage, ProblemsCreate, ProblemsManage,
	TeacherApplicationsView, TeacherApplicationsReview,
	LessonRequestsView, LessonRequestsUpdate,
	PuzzlesView, PuzzlesCreate, PuzzlesUpdate, PuzzlesDelete,
	BonusLessonsView, BonusLessonsManage,
	MessageReportsView, MessageReportsReview,
	OpenCoursesManage, OpenReviewsTake,
	NmtManage,
}

// RolePermissions — права кожної ролі. Адміністратор має всі. Решту доступу
// дає роль у курсі, тому учню й батькам глобальні права не потрібні.
var RolePermissions = map[Role][]Permission{
	Admin:   Permissions,
	Teacher: {CoursesCreate, ProblemsCreate, OpenReviewsTake},
	Student: {},
	Parent:  {},
}

// Seed приводить таблиці ролей і прав до RolePermissions: додає відсутнє,
// видаляє права й ролі, яких більше немає. Можна запускати скільки завгодно разів.
func Seed(ctx context.Context) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		now := date.Now(ctx)

		names := make([]string, len(Permissions))
		for i, p := range Permissions {
			names[i] = string(p)
		}
		if _, err := db.Table("permissions").WhereNotIn("name", names).Delete(ctx); err != nil {
			return err
		}
		for _, name := range names {
			if _, err := db.Exec(ctx,
				"insert into permissions (name, created_at, updated_at) values (?, ?, ?) on conflict (name) do nothing",
				name, now, now); err != nil {
				return err
			}
		}

		roleNames := make([]string, len(Roles))
		for i, r := range Roles {
			roleNames[i] = string(r)
		}
		if _, err := db.Table("roles").WhereNotIn("name", roleNames).Delete(ctx); err != nil {
			return err
		}
		for _, role := range Roles {
			if _, err := db.Exec(ctx,
				"insert into roles (name, created_at, updated_at) values (?, ?, ?) on conflict (name) do nothing",
				string(role), now, now); err != nil {
				return err
			}
			if err := syncRolePermissions(ctx, role, RolePermissions[role]); err != nil {
				return err
			}
		}

		return nil
	})
}

func syncRolePermissions(ctx context.Context, role Role, permissions []Permission) error {
	roleID, err := db.Table("roles").WhereEq("name", string(role)).Value[int64](ctx, "id")
	if err != nil {
		return err
	}
	if _, err := db.Table("role_permissions").WhereEq("role_id", roleID).Delete(ctx); err != nil {
		return err
	}
	if len(permissions) == 0 {
		return nil
	}

	names := make([]string, len(permissions))
	for i, p := range permissions {
		names[i] = string(p)
	}
	_, err = db.Exec(ctx,
		"insert into role_permissions (role_id, permission_id) select ?, id from permissions where name in (?)",
		roleID, db.In(names))

	return err
}

// RolesOf — глобальні ролі користувача по порядку Roles.
func RolesOf(ctx context.Context, userID int64) ([]Role, error) {
	names, err := db.Select[string](ctx,
		"select r.name from roles r join user_roles ur on ur.role_id = r.id where ur.user_id = ?", userID)
	if err != nil {
		return nil, err
	}

	roles := make([]Role, 0, len(names))
	for _, role := range Roles {
		if slices.Contains(names, string(role)) {
			roles = append(roles, role)
		}
	}

	return roles, nil
}

// PermissionsOf — усі права, які користувач має через свої ролі, по порядку Permissions.
func PermissionsOf(ctx context.Context, userID int64) ([]Permission, error) {
	names, err := db.Select[string](ctx,
		`select distinct p.name from permissions p
		 join role_permissions rp on rp.permission_id = p.id
		 join user_roles ur on ur.role_id = rp.role_id
		 where ur.user_id = ?`, userID)
	if err != nil {
		return nil, err
	}

	permissions := make([]Permission, 0, len(names))
	for _, p := range Permissions {
		if slices.Contains(names, string(p)) {
			permissions = append(permissions, p)
		}
	}

	return permissions, nil
}

// HasRole — чи має користувач цю глобальну роль.
func HasRole(ctx context.Context, userID int64, role Role) (bool, error) {
	return db.Table("user_roles").
		Join("roles", "roles.id", "=", "user_roles.role_id").
		WhereEq("user_roles.user_id", userID).
		WhereEq("roles.name", string(role)).
		Exists(ctx)
}

// Can — чи має користувач глобальне право через будь-яку зі своїх ролей.
func Can(ctx context.Context, userID int64, permission Permission) (bool, error) {
	return db.Table("user_roles").
		Join("role_permissions", "role_permissions.role_id", "=", "user_roles.role_id").
		Join("permissions", "permissions.id", "=", "role_permissions.permission_id").
		WhereEq("user_roles.user_id", userID).
		WhereEq("permissions.name", string(permission)).
		Exists(ctx)
}

// Assign додає користувачу роль; якщо вона вже є, нічого не змінює.
func Assign(ctx context.Context, userID int64, role Role) error {
	_, err := db.Exec(ctx,
		`insert into user_roles (user_id, role_id) select ?, id from roles where name = ?
		 on conflict do nothing`, userID, string(role))

	return err
}

// Sync робить ролі користувача рівно такими, як передано.
func Sync(ctx context.Context, userID int64, roles []Role) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Table("user_roles").WhereEq("user_id", userID).Delete(ctx); err != nil {
			return err
		}
		for _, role := range roles {
			if err := Assign(ctx, userID, role); err != nil {
				return err
			}
		}

		return DropParentLinksOfLostRoles(ctx, userID)
	})
}

// DropParentLinksOfLostRoles — DropParentLinksOfLostRolesService: учень, що став
// викладачем, — уже не дитина: батьки не мають далі читати його роботи, а він сам не
// має кабінету учня, щоб відвʼязати їх. Так само й батьки без ролі батьків. Тому разом
// із роллю зникають і привʼязки цієї ролі. Викликати після кожної зміни ролей, що
// може роль забрати (Sync; адмінка — G8).
func DropParentLinksOfLostRoles(ctx context.Context, userID int64) error {
	roles, err := RolesOf(ctx, userID)
	if err != nil {
		return err
	}
	if !slices.Contains(roles, Student) {
		if _, err := db.Table("parent_links").WhereEq("student_id", userID).Delete(ctx); err != nil {
			return err
		}
	}
	if !slices.Contains(roles, Parent) {
		if _, err := db.Table("parent_links").WhereEq("parent_id", userID).Delete(ctx); err != nil {
			return err
		}
	}

	return nil
}

// ActiveUsersWith — активні користувачі, що мають право через свої ролі: кому писати про
// нову заявку викладача чи на заняття.
func ActiveUsersWith(ctx context.Context, permission Permission) ([]models.User, error) {
	return model.Query[models.User]().
		WhereEq("is_active", true).
		WhereRaw(`exists (select 1 from user_roles ur
			join role_permissions rp on rp.role_id = ur.role_id
			join permissions p on p.id = rp.permission_id
			where ur.user_id = users.id and p.name = ?)`, string(permission)).
		OrderBy("id").
		Get(ctx)
}
