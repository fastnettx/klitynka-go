package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/auth/social"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func googleProfile(email string, verified bool) *social.Profile {
	return &social.Profile{ID: "google-123", Name: "Оля Google", Email: email, EmailVerified: verified}
}

func logIn(t *testing.T, client *laraveltest.Client, user models.User) {
	t.Helper()
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticatedAs(&user)
}

func TestNewUserSignsUpWithGoogle(t *testing.T) {
	client := tests.New(t)
	google := client.FakeSocial(social.Google, googleProfile("new@example.com", true))

	google.Get("/auth/google/redirect").AssertRedirect("https://social.fake/google/authorize")
	google.Get("/auth/google/callback").AssertRedirect("/dashboard")

	client.Get("/dashboard").AssertOK()
	client.AssertDatabaseHas("users", db.Values{"email": "new@example.com", "password": nil})
	client.AssertDatabaseHas("social_accounts", db.Values{"provider": "google", "provider_id": "google-123"})
}

func TestGoogleLinksExistingAccountByVerifiedEmailOnly(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.Email = "olya@example.com" })

	unverified := client.FakeSocial(social.Google, googleProfile("olya@example.com", false))
	unverified.Get("/auth/google/callback").AssertRedirect("/login")
	client.AssertDatabaseCount("social_accounts", 0)

	verified := client.FakeSocial(social.Google, googleProfile("olya@example.com", true))
	verified.Get("/auth/google/callback").AssertRedirect("/dashboard").AssertAuthenticatedAs(&user)
	client.AssertDatabaseHas("social_accounts", db.Values{"user_id": user.ID, "provider_id": "google-123"})
}

func TestLoggedInUserLinksAndUnlinksGoogle(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	logIn(t, client, user)

	google := client.FakeSocial(social.Google, googleProfile("other-address@gmail.com", true))
	google.Post("/me/social-accounts/google", nil).AssertRedirect("https://social.fake/google/authorize")
	google.Get("/auth/google/callback").AssertRedirect("/dashboard").AssertSessionHas("status", "Google привʼязано.")
	client.AssertDatabaseHas("social_accounts", db.Values{"user_id": user.ID, "provider_id": "google-123"})

	client.Delete("/me/social-accounts/google").AssertSessionHas("status", "Google відвʼязано.")
	client.AssertDatabaseCount("social_accounts", 0)
}

func TestGoogleAccountOfAnotherUserIsNotLinked(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	taken := models.SocialAccount{UserID: owner.ID, Provider: social.Google, ProviderID: "google-123"}
	if err := model.Create(client.Context(), &taken); err != nil {
		t.Fatal(err)
	}
	user := client.Create(factories.User)
	logIn(t, client, user)

	google := client.FakeSocial(social.Google, googleProfile("x@gmail.com", true))
	google.Post("/me/social-accounts/google", nil)
	google.Get("/auth/google/callback").AssertSessionHas("status", "Цей Google-акаунт привʼязаний до іншого користувача.")
	client.AssertDatabaseCount("social_accounts", 1)
}

func TestGoogleOnlyUserCannotUnlinkLastLoginMethod(t *testing.T) {
	client := tests.New(t)
	google := client.FakeSocial(social.Google, googleProfile("only-google@example.com", true))
	google.Get("/auth/google/callback").AssertRedirect("/dashboard")

	client.Delete("/me/social-accounts/google").AssertInvalid("google")
	client.AssertDatabaseCount("social_accounts", 1)
}

func TestCancelledGoogleLoginReturnsToLoginPage(t *testing.T) {
	client := tests.New(t)
	client.FakeSocialDenied(social.Google).Get("/auth/google/callback").AssertRedirect("/login")
}

// Другий Google-акаунт із тією самою підтвердженою поштою — зрозуміла відмова, а не 500.
func TestSecondGoogleAccountWithSameEmailIsRefused(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.Email = "olya@example.com" })
	first := models.SocialAccount{UserID: user.ID, Provider: social.Google, ProviderID: "google-first"}
	if err := model.Create(client.Context(), &first); err != nil {
		t.Fatal(err)
	}

	google := client.FakeSocial(social.Google, googleProfile("olya@example.com", true))
	google.Get("/auth/google/callback").AssertRedirect("/login").AssertGuest()
	client.AssertDatabaseCount("social_accounts", 1)
}

// Повернення від Google без наміру привʼязки не підмінює сесію, у яку вже увійшли.
func TestGoogleCallbackDoesNotSwitchLoggedInUser(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	logIn(t, client, user)

	google := client.FakeSocial(social.Google, googleProfile("someone-else@example.com", true))
	google.Get("/auth/google/callback").AssertRedirect("/dashboard").AssertAuthenticatedAs(&user)
	client.AssertDatabaseCount("social_accounts", 0)
	client.AssertDatabaseMissing("users", db.Values{"email": "someone-else@example.com"})
}

// Кинута привʼязка застаріває: через 10 хвилин повернення від Google вже не привʼязує.
func TestAbandonedLinkExpires(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	logIn(t, client, user)

	google := client.FakeSocial(social.Google, googleProfile("x@gmail.com", true))
	google.Post("/me/social-accounts/google", nil)

	client.TravelTo(time.Now().Add(11 * time.Minute))
	google.Get("/auth/google/callback").AssertRedirect("/dashboard").AssertSessionMissing("status")
	client.AssertDatabaseCount("social_accounts", 0)
}
