package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/auth/social"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/access"
	"app/database/factories"
	"app/models"
	"app/tests"
)

// Сценарії — з GoogleAuthApiTest PHP-версії. Помилки — коди у флеші google_error.

const linkedToast = "Google привʼязано. Тепер можна входити й через нього."

func googleProfile(email string, verified bool) *social.Profile {
	return &social.Profile{ID: "google-123", Name: "Оля Google", Email: email, EmailVerified: verified}
}

func linkGoogle(t *testing.T, client *laraveltest.Client, owner models.User, providerID string) {
	t.Helper()
	account := models.SocialAccount{UserID: owner.ID, Provider: social.Google, ProviderID: providerID}
	if err := model.Create(client.Context(), &account); err != nil {
		t.Fatal(err)
	}
}

func TestNewUserSignsUpWithGoogleAndChoosesRole(t *testing.T) {
	client := tests.New(t)
	google := client.FakeSocial(social.Google, googleProfile("New@Example.com", true))

	google.Get("/auth/google/redirect").AssertRedirect("https://social.fake/google/authorize")
	google.Get("/auth/google/callback").AssertRedirect("/onboarding").AssertAuthenticated()

	client.AssertDatabaseHas("users", db.Values{"email": "new@example.com", "password": nil, "onboarded_at": nil})
	client.AssertDatabaseHas("social_accounts", db.Values{"provider": "google", "provider_id": "google-123"})
	client.Get("/onboarding").AssertOK().AssertInertia("Onboarding/Index")
}

func TestUnconfiguredGoogleReturnsToLoginWithCode(t *testing.T) {
	client := tests.New(t)

	res := client.Get("/auth/google/redirect").AssertRedirect("/login")
	assertFlash(t, client, res, "google_error", "google_not_configured")
}

func TestGoogleLinksExistingAccountByVerifiedEmailOnly(t *testing.T) {
	client := tests.New(t)
	user := userWithRole(t, client, access.Student, func(u *models.User) { u.Email = "olya@example.com" })

	unverified := client.FakeSocial(social.Google, googleProfile("olya@example.com", false))
	res := unverified.Get("/auth/google/callback").AssertRedirect("/login").AssertGuest()
	assertFlash(t, client, res, "google_error", "google_email_unverified")
	client.AssertDatabaseCount("social_accounts", 0)

	verified := client.FakeSocial(social.Google, googleProfile("olya@example.com", true))
	verified.Get("/auth/google/callback").AssertRedirect("/dashboard").AssertAuthenticatedAs(&user)
	client.AssertDatabaseHas("social_accounts", db.Values{"user_id": user.ID, "provider_id": "google-123"})
}

// Хтось зареєструвався з чужою поштою: вхід справжнього власника через Google
// підтверджує пошту й стирає пароль «сквотера».
func TestGoogleWipesPasswordOfUnverifiedSquatter(t *testing.T) {
	client := tests.New(t)
	squatter := client.Create(factories.User.State(factories.Unverified), func(u *models.User) { u.Email = "olya@example.com" })

	client.FakeSocial(social.Google, googleProfile("olya@example.com", true)).
		Get("/auth/google/callback").AssertAuthenticatedAs(&squatter)

	fresh, err := model.Find[models.User](client.Context(), squatter.ID)
	if err != nil || fresh.Password != nil || fresh.EmailVerifiedAt == nil {
		t.Fatalf("password must be wiped and email confirmed: %v %v %v", err, fresh.Password, fresh.EmailVerifiedAt)
	}
}

// Привʼязаний Google підтверджує непідтверджену пошту, лише якщо це та сама адреса.
func TestLinkedGoogleConfirmsOnlyTheSameEmail(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified), func(u *models.User) { u.Email = "olya@example.com" })
	linkGoogle(t, client, user, "google-123")

	other := client.FakeSocial(social.Google, googleProfile("other@gmail.com", true))
	res := other.Get("/auth/google/callback").AssertRedirect("/login").AssertGuest()
	assertFlash(t, client, res, "google_error", "google_email_unverified")

	same := client.FakeSocial(social.Google, googleProfile("Olya@Example.com", true))
	same.Get("/auth/google/callback").AssertAuthenticatedAs(&user)
	client.AssertDatabaseMissing("users", db.Values{"id": user.ID, "email_verified_at": nil})
}

func TestDeactivatedUserCannotSignInWithGoogle(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	linkGoogle(t, client, user, "google-123")
	deactivate(t, client, user)

	res := client.FakeSocial(social.Google, googleProfile(user.Email, true)).
		Get("/auth/google/callback").AssertRedirect("/login").AssertGuest()
	assertFlash(t, client, res, "google_error", "account_inactive")
}

func TestLoggedInUserLinksAndUnlinksGoogle(t *testing.T) {
	client := tests.New(t)
	user := userWithRole(t, client, access.Student)
	logIn(t, client, user)

	google := client.FakeSocial(social.Google, googleProfile("other-address@gmail.com", true))
	google.Post("/me/social-accounts/google", nil).AssertRedirect("https://social.fake/google/authorize")
	res := google.Get("/auth/google/callback").AssertRedirect("/profile")
	assertFlash(t, client, res, "toast", linkedToast)
	client.AssertDatabaseHas("social_accounts", db.Values{"user_id": user.ID, "provider_id": "google-123"})
	client.Get("/profile").AssertProp("googleLinked", true)

	client.Delete("/me/social-accounts/google").AssertValid()
	client.AssertDatabaseCount("social_accounts", 0)
}

func TestGoogleAccountOfAnotherUserIsNotLinked(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	linkGoogle(t, client, owner, "google-123")
	user := userWithRole(t, client, access.Student)
	logIn(t, client, user)

	google := client.FakeSocial(social.Google, googleProfile("x@gmail.com", true))
	google.Post("/me/social-accounts/google", nil)
	res := google.Get("/auth/google/callback").AssertRedirect("/profile").AssertAuthenticatedAs(&user)
	assertFlash(t, client, res, "google_error", "google_taken")
	client.AssertDatabaseCount("social_accounts", 1)
}

func TestUserWithoutPasswordCannotUnlinkTheOnlyLoginMethod(t *testing.T) {
	client := tests.New(t)
	user := userWithRole(t, client, access.Student, func(u *models.User) { u.Password = nil })
	linkGoogle(t, client, user, "google-123")
	client.FakeSocial(social.Google, googleProfile(user.Email, true)).
		Get("/auth/google/callback").AssertAuthenticatedAs(&user)

	client.Delete("/me/social-accounts/google").AssertInvalidMessage("password", "Set a password before unlinking Google.")
	client.AssertDatabaseCount("social_accounts", 1)
}

func TestCancelledGoogleLoginReturnsToLoginPage(t *testing.T) {
	client := tests.New(t)

	res := client.FakeSocialDenied(social.Google).Get("/auth/google/callback").AssertRedirect("/login")
	assertFlash(t, client, res, "google_error", "google_denied")
}

// Перевірку state робить фреймворк; тут — що підроблене повернення нікого не впускає.
func TestForgedCallbackDoesNotLogIn(t *testing.T) {
	client := tests.New(t)

	client.Get("/auth/google/callback?state=forged&code=x").AssertRedirect("/login").AssertGuest()
	client.AssertDatabaseCount("social_accounts", 0)
}

// Другий Google-акаунт із тією самою підтвердженою поштою — зрозуміла відмова, а не 500.
func TestSecondGoogleAccountWithSameEmailIsRefused(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.Email = "olya@example.com" })
	linkGoogle(t, client, user, "google-first")

	google := client.FakeSocial(social.Google, googleProfile("olya@example.com", true))
	res := google.Get("/auth/google/callback").AssertRedirect("/login").AssertGuest()
	assertFlash(t, client, res, "google_error", "google_already_linked")
	client.AssertDatabaseCount("social_accounts", 1)
}

// Повернення від Google без наміру привʼязки не підмінює сесію, у яку вже увійшли.
func TestGoogleCallbackDoesNotSwitchLoggedInUser(t *testing.T) {
	client := tests.New(t)
	user := userWithRole(t, client, access.Student)
	logIn(t, client, user)

	google := client.FakeSocial(social.Google, googleProfile("someone-else@example.com", true))
	google.Get("/auth/google/callback").AssertRedirect("/dashboard").AssertAuthenticatedAs(&user)
	client.AssertDatabaseCount("social_accounts", 0)
	client.AssertDatabaseMissing("users", db.Values{"email": "someone-else@example.com"})
}

// Кинута привʼязка застаріває: через 10 хвилин повернення від Google вже не привʼязує.
func TestAbandonedLinkExpires(t *testing.T) {
	client := tests.New(t)
	user := userWithRole(t, client, access.Student)
	logIn(t, client, user)

	google := client.FakeSocial(social.Google, googleProfile("x@gmail.com", true))
	google.Post("/me/social-accounts/google", nil)

	client.TravelTo(time.Now().Add(11 * time.Minute))
	google.Get("/auth/google/callback").AssertRedirect("/dashboard").AssertAuthenticatedAs(&user)
	client.AssertDatabaseCount("social_accounts", 0)
}

// Вимкнений акаунт із непідтвердженою поштою: Google його не чіпає — пароль лишається,
// привʼязки немає.
func TestGoogleDoesNotTouchDeactivatedAccount(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified), func(u *models.User) { u.Email = "olya@example.com" })
	deactivate(t, client, user)

	res := client.FakeSocial(social.Google, googleProfile("olya@example.com", true)).
		Get("/auth/google/callback").AssertRedirect("/login").AssertGuest()
	assertFlash(t, client, res, "google_error", "account_inactive")

	client.AssertDatabaseCount("social_accounts", 0)
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "email_verified_at": nil})
	client.AssertDatabaseMissing("users", db.Values{"id": user.ID, "password": nil})
}
