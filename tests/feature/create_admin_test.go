package feature_test

import (
	"slices"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/access"
	"app/models"
	"app/tests"
)

func TestCreateAdminCommandCreatesVerifiedAdmin(t *testing.T) {
	client := tests.New(t)

	client.Command("admin:create",
		laraveltest.Answer("Імʼя", "Власник"),
		laraveltest.Answer("Пошта", "Owner@Example.com"),
		laraveltest.Answer("Пароль (щонайменше 8 символів)", "secret-password"),
	).AssertSuccessful().AssertErrorOutputContains("owner@example.com")

	admin, err := model.Query[models.User]().WhereEq("email", "owner@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if admin.EmailVerifiedAt == nil {
		t.Fatal("admin email is not verified")
	}
	assertPassword(t, client, admin, "secret-password")
	if roles := rolesOf(t, client, admin); !slices.Equal(roles, []access.Role{access.Admin}) {
		t.Fatalf("roles = %v", roles)
	}
}

func TestCreateAdminCommandRejectsTakenEmail(t *testing.T) {
	client := tests.New(t)
	userWithRole(t, client, access.Student, func(u *models.User) { u.Email = "taken@example.com" })

	client.Command("admin:create",
		laraveltest.Answer("Імʼя", "Власник"),
		laraveltest.Answer("Пошта", "taken@example.com"),
		laraveltest.Answer("Пароль (щонайменше 8 символів)", "secret-password"),
	).AssertFailed().AssertErrorOutputContains("зайнята")
}
