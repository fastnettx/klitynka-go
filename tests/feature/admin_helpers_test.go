package feature_test

import (
	"fmt"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/access"
	"app/models"
)

// Адмінка (G8) — порт тестів Filament PHP-версії: AccessControlApiTest,
// AdminFilamentTest, CourseFilamentTest, StudyGroupFilamentTest,
// TeacherApplicationFilamentTest, UserApiTest, UserFilamentTest. Livewire-перевірки
// («кнопку приховано», «поле вимкнене») стали перевірками прапорців `can` у props і
// відповіді 403 на прямий запит.

// grant дає ролі глобальні права, як `Role::givePermissionTo` у PHP-тестах.
func grant(t *testing.T, client *laraveltest.Client, role access.Role, permissions ...access.Permission) {
	t.Helper()
	for _, permission := range permissions {
		if _, err := db.Exec(client.Context(),
			`insert into role_permissions (role_id, permission_id)
			 select r.id, p.id from roles r, permissions p where r.name = ? and p.name = ?
			 on conflict do nothing`, string(role), string(permission)); err != nil {
			t.Fatal(err)
		}
	}
}

func userPath(user models.User, suffix ...string) string {
	path := fmt.Sprintf("/admin/users/%d", user.ID)
	for _, s := range suffix {
		path += s
	}

	return path
}

// rows — рядки списку адмінки (paginator або масив).
func rows(res *webtest.Response) []map[string]any {
	var out []map[string]any
	items := res.Prop[any]("items")
	if page, ok := items.(map[string]any); ok {
		items = page["data"]
	}
	list, _ := items.([]any)
	for _, item := range list {
		row, _ := item.(map[string]any)
		out = append(out, row)
	}

	return out
}

// rowIDsOf — id рядків списку.
func rowIDsOf(res *webtest.Response) []int64 {
	var ids []int64
	for _, row := range rows(res) {
		ids = append(ids, num(row["id"]))
	}

	return ids
}

func assertListed(t *testing.T, res *webtest.Response, want ...int64) {
	t.Helper()
	got := rowIDsOf(res)
	for _, id := range want {
		if !slices.Contains(got, id) {
			t.Errorf("row %d is not listed: %v", id, got)
		}
	}
}

func assertNotListed(t *testing.T, res *webtest.Response, unwanted ...int64) {
	t.Helper()
	got := rowIDsOf(res)
	for _, id := range unwanted {
		if slices.Contains(got, id) {
			t.Errorf("row %d must not be listed: %v", id, got)
		}
	}
}

func rolesOf(t *testing.T, client *laraveltest.Client, user models.User) []access.Role {
	t.Helper()
	roles, err := access.RolesOf(client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}

	return roles
}
