package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/access"
	"app/database/factories"
	"app/models"
)

// logIn входить паролем фабрики й перевіряє, що вхід удався.
func logIn(t *testing.T, client *laraveltest.Client, user models.User) {
	t.Helper()
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticatedAs(&user)
}

// userWithRole — підтверджений користувач із глобальною роллю (ролі й права засіяні).
func userWithRole(t *testing.T, client *laraveltest.Client, role access.Role, edit ...func(*models.User)) models.User {
	t.Helper()
	seedAccess(t, client)
	user := client.Create(factories.User, edit...)
	if err := access.Assign(client.Context(), user.ID, role); err != nil {
		t.Fatal(err)
	}

	return user
}

// seedAccess засіває ролі й права, як сидер permissions.
func seedAccess(t *testing.T, client *laraveltest.Client) {
	t.Helper()
	if err := access.Seed(client.Context()); err != nil {
		t.Fatal(err)
	}
}

// assertFlash перевіряє флеш Inertia на сторінці, куди привів редірект (клієнт іде за ним сам).
func assertFlash(t *testing.T, _ *laraveltest.Client, res *webtest.Response, key string, want any) {
	t.Helper()
	res.AssertFlash(key, want)
}
