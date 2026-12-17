package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// Хеш слова "password", згенерований Laravel PHP (password_hash, cost 12), — префікс $2y$.
const phpBcryptHash = "$2y$12$AMi6GfSM9eD3N9vP8and3e9fvDG1Kdr.kKd0yuRxddSteOnooxeaC"

func TestGuestCanRegisterAndIsLoggedIn(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":                  {"Оля Коваль"},
		"email":                 {"Olya@Example.com"},
		"password":              {"secret-pass"},
		"password_confirmation": {"secret-pass"},
	}).AssertRedirect("/dashboard").AssertAuthenticated()

	client.AssertDatabaseHas("users", map[string]any{"email": "olya@example.com"})
	client.Get("/dashboard").AssertOK().AssertInertia("Dashboard").AssertProp("auth.user.email", "olya@example.com")
}

func TestRegistrationRejectsTakenEmailAndShortPassword(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, func(u *models.User) { u.Email = "taken@example.com" })

	client.Post("/register", url.Values{
		"name":                  {"Хтось"},
		"email":                 {"TAKEN@example.com"},
		"password":              {"short"},
		"password_confirmation": {"short"},
	}).AssertInvalid("email", "password")
}

func TestUserCanLogInAndOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)

	client.Post("/logout", nil).AssertRedirect("/").AssertGuest()
	client.Get("/dashboard").AssertRedirect("/login")
}

func TestWrongPasswordFailsOnEmailField(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}}).AssertInvalid("email").AssertGuest()
}

func TestLoginIsThrottledAfterFiveAttempts(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for range 5 {
		client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}})
	}

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertInvalid("email").AssertGuest()
}

// Припущення про перенос даних: паролі, захешовані Laravel PHP, приймаються без змін.
func TestPasswordHashedByLaravelPHPIsAccepted(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.Password = new(phpBcryptHash) })

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticatedAs(&user)
}
