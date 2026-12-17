package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/access"
	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

// Сценарії — з AuthApiTest PHP-версії; замість токенів сесія.

// Хеш слова "password", згенерований Laravel PHP (password_hash, cost 12), — префікс $2y$.
const phpBcryptHash = "$2y$12$AMi6GfSM9eD3N9vP8and3e9fvDG1Kdr.kKd0yuRxddSteOnooxeaC"

func register(email string) url.Values {
	return url.Values{
		"name":                  {"Олена"},
		"email":                 {email},
		"password":              {"secret-pass"},
		"password_confirmation": {"secret-pass"},
	}
}

func TestRegistrationSendsConfirmationEmailAndDoesNotLogIn(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	res := client.Post("/register", register(" Olena@Example.com ")).AssertRedirect("/register").AssertGuest()
	assertFlash(t, client, res, "registered", "olena@example.com")

	client.AssertDatabaseHas("users", db.Values{"email": "olena@example.com", "email_verified_at": nil, "onboarded_at": nil})
	emails.AssertQueued(func(m mails.VerifyEmail, email mail.QueuedEmail) bool {
		return email.HasTo("olena@example.com") && strings.Contains(m.URL, "/email/verify/")
	})
}

func TestRegistrationValidatesInput(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, func(u *models.User) { u.Email = "taken@example.com" })

	client.Post("/register", url.Values{
		"name":                  {""},
		"email":                 {"TAKEN@example.com"},
		"password":              {"short"},
		"password_confirmation": {"other"},
	}).AssertInvalid("name", "email", "password")
}

func TestUnverifiedUserCannotLogin(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified))

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertInvalidMessage("email", "Your email address is not verified.").
		AssertGuest()
}

func TestWrongPasswordOfUnverifiedUserDoesNotRevealTheAccount(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified))

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}}).
		AssertInvalidMessage("email", "The provided credentials are incorrect.")
}

func TestDeactivatedUserCannotLogin(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	deactivate(t, client, user)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertInvalidMessage("email", "This account has been deactivated.").
		AssertGuest()
}

func TestDeactivatedUserIsLoggedOutOnNextRequest(t *testing.T) {
	client := tests.New(t)
	user := userWithRole(t, client, access.Student)
	logIn(t, client, user)

	deactivate(t, client, user)

	res := client.Get("/dashboard").AssertRedirect("/login").AssertGuest()
	assertFlash(t, client, res, "error", "This account has been deactivated.")
}

func TestLinkFromEmailVerifiesWithoutLoginAndThenUserCanSignIn(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	client.Post("/register", register("olena@example.com"))
	link := verificationLink(t, emails)

	client.Get(link).AssertRedirect("/email/verified?status=verified")
	client.Get("/email/verified?status=verified").AssertInertia("Auth/Verified").AssertProp("status", "verified")

	client.Post("/login", url.Values{"email": {"olena@example.com"}, "password": {"secret-pass"}}).
		AssertRedirect("/onboarding").
		AssertAuthenticated()
}

func TestSecondClickOnTheLinkSaysAlreadyVerified(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	client.Post("/register", register("olena@example.com"))
	link := verificationLink(t, emails)

	client.Get(link).AssertRedirect("/email/verified?status=verified")
	client.Get(link).AssertRedirect("/email/verified?status=already")
}

func TestTamperedOrExpiredLinkDoesNotVerify(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	client.Post("/register", register("olena@example.com"))
	link := verificationLink(t, emails)

	client.Get(link + "x").AssertRedirect("/email/verified?status=invalid")
	client.Get(strings.Replace(link, "/email/verify/", "/email/verify/9", 1)).AssertRedirect("/email/verified?status=invalid")

	client.TravelTo(time.Now().Add(61 * time.Minute))
	client.Get(link).AssertRedirect("/email/verified?status=invalid")
	client.AssertDatabaseHas("users", db.Values{"email": "olena@example.com", "email_verified_at": nil})

	// Невідомий статус сторінка показує як «не спрацювало».
	client.Get("/email/verified?status=hack").AssertProp("status", "invalid")
}

func TestLinkStopsWorkingAfterEmailChange(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	client.Post("/register", register("olena@example.com"))
	link := verificationLink(t, emails)

	if _, err := db.Table("users").WhereEq("email", "olena@example.com").
		Update(client.Context(), db.Values{"email": "new@example.com"}); err != nil {
		t.Fatal(err)
	}

	client.Get(link).AssertRedirect("/email/verified?status=invalid")
}

func TestResendSendsANewEmailOnlyToUnverifiedUsers(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	unverified := client.Create(factories.User.State(factories.Unverified))
	verified := client.Create(factories.User)

	for _, email := range []string{unverified.Email, verified.Email, "nobody@example.com"} {
		res := client.Post("/email/verification-notification", url.Values{"email": {email}})
		assertFlash(t, client, res, "status", "If the address is registered and not yet confirmed, we have sent a new email.")
	}

	emails.AssertQueuedTimes[mails.VerifyEmail](1)
	emails.AssertQueued(func(_ mails.VerifyEmail, email mail.QueuedEmail) bool { return email.HasTo(unverified.Email) })
}

func TestResendIsRateLimitedPerAddress(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)

	for range 5 {
		client.Post("/email/verification-notification", url.Values{"email": {"a@example.com"}}).AssertValid()
	}
	client.Post("/email/verification-notification", url.Values{"email": {"a@example.com"}}).
		AssertInvalidMessage("email", "Too Many Attempts.")
	client.Post("/email/verification-notification", url.Values{"email": {"b@example.com"}}).AssertValid()
}

func TestLimitsAreCountedPerRouteNotShared(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)

	for _, email := range []string{"a@example.com", "b@example.com", "c@example.com", "d@example.com", "e@example.com", "f@example.com"} {
		client.Post("/login", url.Values{"email": {email}, "password": {"wrong"}})
	}

	client.Post("/register", register("fresh@example.com")).AssertRedirect("/register")
	assertFlash(t, client, client.Post("/forgot-password", url.Values{"email": {"fresh@example.com"}}), "sent", "fresh@example.com")
}

func TestUserCanLogInWithAnyCaseAndOut(t *testing.T) {
	client := tests.New(t)
	user := userWithRole(t, client, access.Student, func(u *models.User) { u.Email = "test@example.com" })

	client.Post("/login", url.Values{"email": {"Test@Example.com"}, "password": {"password"}}).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)

	client.Post("/logout", nil).AssertRedirect("/").AssertGuest()
	client.Get("/dashboard").AssertRedirect("/login")
}

func TestLoginRejectsInvalidPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}}).AssertInvalid("email").AssertGuest()
}

func TestUserWithoutPasswordCannotLoginWithPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.Password = nil })

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"anything"}}).AssertInvalid("email").AssertGuest()
}

func TestLoginIsThrottledAfterFiveAttempts(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for range 5 {
		client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}})
	}

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertInvalidMessage("email", "Too Many Attempts.").
		AssertGuest()
}

func TestLoginReturnsToTheIntendedPageOnlyForReadyAccounts(t *testing.T) {
	client := tests.New(t)
	user := userWithRole(t, client, access.Student)

	client.Get("/profile").AssertRedirect("/login")
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertRedirect("/profile")

	// Без ролі людина спершу обирає, хто вона, — збережена адреса не важить.
	other := tests.New(t)
	fresh := other.Create(factories.User)
	other.Get("/profile").AssertRedirect("/login")
	other.Post("/login", url.Values{"email": {fresh.Email}, "password": {"password"}}).AssertRedirect("/onboarding")
}

func TestForgotPasswordAnswersTheSameForAnyAddress(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)

	assertFlash(t, client, client.Post("/forgot-password", url.Values{"email": {user.Email}}), "sent", user.Email)
	assertFlash(t, client, client.Post("/forgot-password", url.Values{"email": {"nobody@example.com"}}), "sent", "nobody@example.com")

	emails.AssertQueuedTimes[mails.ResetPassword](1)
	emails.AssertQueued(func(m mails.ResetPassword, email mail.QueuedEmail) bool {
		return email.HasTo(user.Email) && strings.Contains(m.URL, "/reset-password/") &&
			strings.Contains(m.URL, "email="+url.QueryEscape(user.Email)) && m.Minutes == 60
	})
}

func TestPasswordCanBeResetWithTheEmailedTokenAndConfirmsTheEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))

	client.Post("/forgot-password", url.Values{"email": {user.Email}})
	token := resetToken(t, emails)

	client.Get("/reset-password/"+token+"?email="+url.QueryEscape(user.Email)).
		AssertInertia("Auth/ResetPassword").AssertProp("token", token).AssertProp("email", user.Email)

	res := client.Post("/reset-password", url.Values{
		"token": {token}, "email": {user.Email}, "password": {"new-secret"}, "password_confirmation": {"new-secret"},
	})
	res.AssertRedirect("/login")
	assertFlash(t, client, res, "status", "Password changed. You can sign in now.")

	fresh, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil || fresh.EmailVerifiedAt == nil {
		t.Fatalf("reset must confirm the email: %v", err)
	}
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertInvalid("email")
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"new-secret"}}).AssertAuthenticated()
}

func TestResetWithInvalidTokenFails(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/reset-password", url.Values{
		"token": {"nope"}, "email": {user.Email}, "password": {"new-secret"}, "password_confirmation": {"new-secret"},
	}).AssertInvalidMessage("email", "This password reset token is invalid.")
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticated()
}

// Припущення про перенос даних: паролі, захешовані Laravel PHP, приймаються без змін.
func TestPasswordHashedByLaravelPHPIsAccepted(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.Password = new(phpBcryptHash) })

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticatedAs(&user)
}

func verificationLink(t *testing.T, emails *mailtest.Fake) string {
	t.Helper()
	queued := emails.Queued[mails.VerifyEmail]()
	if len(queued) == 0 {
		t.Fatal("no verification email")
	}

	return queued[len(queued)-1].Mailable.URL
}

func resetToken(t *testing.T, emails *mailtest.Fake) string {
	t.Helper()
	queued := emails.Queued[mails.ResetPassword]()
	if len(queued) == 0 {
		t.Fatal("no reset email")
	}
	u, err := url.Parse(queued[len(queued)-1].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}

	return strings.TrimPrefix(u.Path, "/reset-password/")
}

func deactivate(t *testing.T, client *laraveltest.Client, user models.User) {
	t.Helper()
	if _, err := db.Table("users").WhereEq("id", user.ID).Update(client.Context(), db.Values{"is_active": false}); err != nil {
		t.Fatal(err)
	}
}
