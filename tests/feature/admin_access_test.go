package feature_test

import (
	"fmt"
	"net/http"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/access"
	"app/database/factories"
	"app/models"
	"app/tests"
)

// Порт AccessControlApiTest і доступу до панелі: хто відкриває адмінку, що бачить у
// меню і що отримує на прямий запит без права.

func TestAdminChangesAUsersRoles(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, access.Admin)
	user := client.Create(factories.User)

	put(as(client, admin).From(userPath(user, "/edit")), userPath(user), values{
		"name": user.Name, "email": user.Email, "roles": []string{"teacher"},
	}).AssertOK().AssertFlash("toast", "Збережено")

	if roles := rolesOf(t, client, user); !slices.Equal(roles, []access.Role{access.Teacher}) {
		t.Fatalf("roles = %v", roles)
	}
}

func TestAdminCanListUsers(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, access.Admin)

	res := as(client, admin).Get("/admin/users").AssertOK().AssertInertia("Admin/Users/Index")
	assertListed(t, res, admin.ID)
	res.AssertProp("items.per_page", 20).
		AssertProp("can.create", true).
		AssertProp("admin.can.create", true)
}

func TestUserWithoutPermissionIsForbidden(t *testing.T) {
	client := tests.New(t)
	seedAccess(t, client)

	as(client, client.Create(factories.User)).Get("/admin/users").AssertForbidden()
}

// Ролі й права задає сидер; маршрутів, щоб їх змінити, в адмінці немає.
func TestRolesAndPermissionsCannotBeEditedInTheAdminPanel(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, access.Admin)
	browser := as(client, admin).WithoutRedirects()

	for _, res := range []*webtest.Response{
		post(browser, "/admin/roles", values{"name": "manager"}),
		post(browser, "/admin/permissions", values{"name": "reports.view"}),
		put(browser, "/admin/roles/admin", values{"permissions": []string{"users.view"}}),
		browser.Get("/admin/roles/create"),
	} {
		if status := res.Status; status != http.StatusNotFound && status != http.StatusMethodNotAllowed {
			t.Errorf("status = %d, want 404 or 405", status)
		}
	}
}

func TestSeederRemovesPermissionsThatNoLongerExist(t *testing.T) {
	client := tests.New(t)
	seedAccess(t, client)
	if err := db.Table("permissions").Insert(client.Context(), db.Values{"name": "roles.create"}); err != nil {
		t.Fatal(err)
	}

	seedAccess(t, client)

	client.AssertDatabaseMissing("permissions", db.Values{"name": "roles.create"}).
		AssertDatabaseMissing("permissions", db.Values{"name": "users.permissions.update"}).
		AssertDatabaseHas("permissions", db.Values{"name": "roles.view"})
}

func TestSeederRevokesUnknownRoles(t *testing.T) {
	client := tests.New(t)
	user := userWithRole(t, client, access.Teacher)
	ctx := client.Context()
	if err := db.Table("roles").Insert(ctx, db.Values{"name": "manager"}); err != nil {
		t.Fatal(err)
	}
	grant(t, client, "manager", access.UsersView)
	if err := access.Assign(ctx, user.ID, "manager"); err != nil {
		t.Fatal(err)
	}

	seedAccess(t, client)

	// В адмінці їх уже не видно й не прибрати — отже, не мають і діяти.
	if can, _ := access.Can(ctx, user.ID, access.UsersView); can {
		t.Error("the unknown role still grants users.view")
	}
	if roles := rolesOf(t, client, user); !slices.Equal(roles, []access.Role{access.Teacher}) {
		t.Errorf("roles = %v", roles)
	}
	names, err := db.Table("roles").OrderBy("name").Pluck[string](ctx, "name")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(names, []string{"admin", "parent", "student", "teacher"}) {
		t.Errorf("roles table = %v", names)
	}
}

// test_filament_access_control_resources_require_permissions_and_are_read_only.
func TestAccessControlPagesRequirePermissionsAndAreReadOnly(t *testing.T) {
	client := tests.New(t)
	seedAccess(t, client)
	plain := client.Create(factories.User)
	admin := userWithRole(t, client, access.Admin)

	for _, path := range []string{"/admin", "/admin/roles", "/admin/permissions", "/admin/users", "/admin/users/create",
		userPath(plain, "/edit"), "/admin/courses", "/admin/courses/create"} {
		as(client, plain).Get(path).AssertForbidden()
	}
	as(client, plain).Get("/dashboard").AssertProp("admin_access", false)

	as(client, admin).Get("/admin/roles").AssertOK().AssertInertia("Admin/Roles/Index").
		AssertProp("can", map[string]any{})
	as(client, admin).Get("/admin/permissions").AssertOK().AssertInertia("Admin/Permissions/Index")
	as(client, admin).Get("/admin/users/create").AssertOK().AssertInertia("Admin/Users/Form")
	as(client, admin).Get(userPath(plain, "/edit")).AssertOK().AssertProp("can.delete", true)
	as(client, admin).Get("/admin/courses/create").AssertOK().AssertInertia("Admin/Courses/Form")
	as(client, admin).Get("/courses").AssertProp("admin_access", true)
}

func TestRolesPageListsRolesWithUsersAndPermissions(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, access.Admin)
	userWithRole(t, client, access.Teacher)

	res := as(client, admin).Get("/admin/roles").AssertOK()
	byName := map[string]map[string]any{}
	for _, row := range rows(res) {
		byName[row["name"].(string)] = row
	}
	if got := byName["teacher"]; got["label"] != "Викладач" || num(got["users_count"]) < 1 ||
		!slices.Equal(anyStrings(got["permissions"]), []string{"courses.create", "open-reviews.take", "problems.create"}) {
		t.Errorf("teacher row = %v", got)
	}
	if got := byName["student"]; len(anyStrings(got["permissions"])) != 0 {
		t.Errorf("student row = %v", got)
	}

	perms := rows(as(client, admin).Get("/admin/permissions?search=courses.cr"))
	if len(perms) != 1 || perms[0]["name"] != "courses.create" ||
		dig(perms[0], "roles") == nil || len(perms[0]["roles"].([]any)) != 2 {
		t.Fatalf("permissions = %v", perms)
	}
}

func anyStrings(value any) []string {
	list, _ := value.([]any)
	out := []string{}
	for _, item := range list {
		s, _ := item.(string)
		out = append(out, s)
	}

	return out
}

func TestGuestIsSentToLoginAndBackToTheAdminPanel(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, access.Admin)

	client.Get("/admin/users").AssertRedirect("/login").AssertGuest()
	client.Post("/login", map[string][]string{"email": {admin.Email}, "password": {"password"}}).
		AssertRedirect("/admin/users")
}

func TestStudentsTeachersAndParentsAreForbidden(t *testing.T) {
	client := tests.New(t)
	for _, role := range []access.Role{access.Student, access.Teacher, access.Parent} {
		user := userWithRole(t, client, role)
		as(client, user).Get("/admin").AssertForbidden()
		as(client, user).Get("/admin/teacher-applications").AssertForbidden()
		as(client, user).Get("/admin/lesson-requests").AssertForbidden()
		as(client, user).Get("/admin/groups").AssertForbidden()
		as(client, user).Get("/admin/grading-scales").AssertForbidden()
	}
}

func TestDeactivatedAdminIsLoggedOutOfThePanel(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, access.Admin)
	logIn(t, client, admin)
	deactivate(t, client, admin)

	client.Get("/admin/users").AssertRedirect("/login").AssertGuest()
}

func TestAdminHomeOpensTheFirstSectionAndTheMenuFollowsPermissions(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, access.Admin)
	client.Create(factories.LessonRequest)
	client.Create(factories.LessonRequest, func(r *models.LessonRequest) { r.Status = models.LessonRequestClosed })
	client.Create(factories.TeacherApplication)

	as(client, admin).WithoutRedirects().Get("/admin").AssertRedirect("/admin/lesson-requests")
	res := as(client, admin).Get("/admin/users").AssertOK()
	nav := res.Prop[[]map[string]any]("admin.nav")
	keys := []string{}
	for _, item := range nav {
		keys = append(keys, item["key"].(string))
	}
	want := []string{"lesson-requests", "teacher-applications", "users", "courses", "groups", "grading-scales", "puzzles", "bonus-lessons", "message-reports", "free-learning", "nmt", "roles", "permissions"}
	if !slices.Equal(keys, want) {
		t.Fatalf("nav = %v", keys)
	}
	if num(nav[0]["badge"]) != 1 || num(nav[1]["badge"]) != 1 || nav[2]["badge"] != nil {
		t.Errorf("badges = %v %v %v", nav[0]["badge"], nav[1]["badge"], nav[2]["badge"])
	}
	if nav[11]["group"] != "Доступ" || nav[10]["group"] != nil || nav[0]["group"] != nil {
		t.Errorf("groups = %v %v %v", nav[11]["group"], nav[10]["group"], nav[0]["group"])
	}

	// Учитель із правом лише переглядати користувачів бачить один розділ.
	viewer := userWithRole(t, client, access.Teacher)
	grant(t, client, access.Teacher, access.UsersView)
	as(client, viewer).WithoutRedirects().Get("/admin").AssertRedirect("/admin/users")
	if nav := as(client, viewer).Get("/admin/users").Prop[[]map[string]any]("admin.nav"); len(nav) != 1 {
		t.Errorf("viewer nav = %v", nav)
	}
}

// Хто має лише права перегляду, на кожну зміну отримує 403, а не помилки полів.
func TestViewOnlyUserIsForbiddenEveryChange(t *testing.T) {
	client := tests.New(t)
	// Роль батьків не має власних глобальних прав — лише видані тут права перегляду.
	viewer := userWithRole(t, client, access.Parent)
	teacher := userWithRole(t, client, access.Teacher)
	// Після userWithRole: він засіває права наново.
	grant(t, client, access.Parent, access.UsersView, access.CoursesView, access.RolesView, access.PermissionsView,
		access.TeacherApplicationsView, access.LessonRequestsView)
	user := client.Create(factories.User)
	course := courseOf(t, client, teacher)
	application := client.Create(factories.TeacherApplication)
	lesson := client.Create(factories.LessonRequest)
	systemID := systemScale(t, client).ID

	browser := as(client, viewer).WithoutRedirects()
	browser.Get("/admin/users").AssertOK().AssertProp("can", map[string]any{
		"create": false, "edit": false, "activate": false, "delete": false,
	})
	for _, res := range []*webtest.Response{
		browser.Get("/admin/users/create"),
		post(browser, "/admin/users", values{"name": "X", "email": "x@example.com", "password": "password1"}),
		browser.Get(userPath(user, "/edit")),
		put(browser, userPath(user), values{"name": "X", "email": user.Email}),
		browser.Delete(userPath(user)),
		post(browser, userPath(user, "/activation"), values{"is_active": false}),
		post(browser, pathf("/admin/teacher-applications/%d/approval", application.ID), nil),
		post(browser, pathf("/admin/teacher-applications/%d/rejection", application.ID), values{"reason": "Ні"}),
		put(browser, pathf("/admin/lesson-requests/%d/status", lesson.ID), values{"status": "contacted"}),
		browser.Delete(pathf("/admin/lesson-requests/%d", lesson.ID)),
		browser.Get("/admin/courses/create"),
		post(browser, "/admin/courses", values{"title": "X"}),
		browser.Get(pathf("/admin/courses/%d/edit", course.ID)),
		put(browser, pathf("/admin/courses/%d", course.ID), values{"title": "X"}),
		browser.Delete(pathf("/admin/courses/%d", course.ID)),
		browser.Get(pathf("/admin/grading-scales/%d/edit", systemID)),
		put(browser, pathf("/admin/grading-scales/%d", systemID), values{"min_12": 90}),
	} {
		res.AssertForbidden()
	}

	client.AssertModelExists(&user).AssertModelExists(&course).AssertModelExists(&lesson)
	if fresh := client.Find[models.TeacherApplication](application.ID); fresh.Status != models.ApplicationPending {
		t.Errorf("application status = %s", fresh.Status)
	}
}

var pathf = fmt.Sprintf

func systemScale(t *testing.T, client *laraveltest.Client) models.GradingScale {
	t.Helper()
	scale, err := model.Query[models.GradingScale]().WhereNull("owner_id").OrderBy("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return scale
}
