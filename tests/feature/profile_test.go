package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/auth/social"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"

	"app/access"
	"app/mails"
	"app/models"
	"app/tests"
)

// Сценарії — з ProfileApiTest і LessonRequestTest PHP-версії.

func TestProfileShowsAccountAndDefaults(t *testing.T) {
	client := tests.New(t)
	user := userWithRole(t, client, access.Student)
	logIn(t, client, user)

	client.Get("/profile").AssertOK().AssertInertia("Profile/Show").
		AssertProp("profile.email", user.Email).
		AssertProp("hasPassword", true).
		AssertProp("googleLinked", false).
		AssertProp("emailNotifications.weekly_digest", true)
}

func TestNameCanBeChangedButEmailIsIgnored(t *testing.T) {
	client := tests.New(t)
	user := userWithRole(t, client, access.Student)
	logIn(t, client, user)

	client.Put("/profile", url.Values{"name": {"  Нове імʼя "}, "email": {"hacker@example.com"}}).AssertValid()
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "name": "Нове імʼя", "email": user.Email})

	client.Put("/profile", url.Values{"name": {""}}).AssertInvalid("name")
}

func TestPasswordChangeRequiresCurrentPassword(t *testing.T) {
	client := tests.New(t)
	user := userWithRole(t, client, access.Student)
	logIn(t, client, user)

	client.Put("/profile/password", url.Values{"password": {"new-secret"}, "password_confirmation": {"new-secret"}}).
		AssertInvalid("current_password")
	client.Put("/profile/password", url.Values{
		"current_password": {"wrong"}, "password": {"new-secret"}, "password_confirmation": {"new-secret"},
	}).AssertInvalidMessage("current_password", "The password is incorrect.")

	client.Put("/profile/password", url.Values{
		"current_password": {"password"}, "password": {"new-secret"}, "password_confirmation": {"new-secret"},
	}).AssertValid()

	client.Post("/logout", nil)
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"new-secret"}}).AssertAuthenticated()
}

func TestPasswordChangeLogsOutOtherDevices(t *testing.T) {
	client := tests.New(t)
	user := userWithRole(t, client, access.Student)
	logIn(t, client, user)
	// Той самий застосунок, інша сесія — «інший пристрій».
	other := client.NewBrowser()
	logIn(t, other, user)

	client.Put("/profile/password", url.Values{
		"current_password": {"password"}, "password": {"new-secret"}, "password_confirmation": {"new-secret"},
	}).AssertValid()

	client.Get("/profile").AssertOK()
	other.Get("/profile").AssertRedirect("/login")
}

func TestGoogleOnlyUserSetsPasswordWithoutCurrent(t *testing.T) {
	client := tests.New(t)
	user := userWithRole(t, client, access.Student, func(u *models.User) { u.Password = nil })
	linkGoogle(t, client, user, "google-123")
	client.FakeSocial(social.Google, googleProfile(user.Email, true)).
		Get("/auth/google/callback").AssertAuthenticatedAs(&user)

	client.Get("/profile").AssertProp("hasPassword", false)
	client.Put("/profile/password", url.Values{
		"current_password": {"anything"}, "password": {"new-secret"}, "password_confirmation": {"new-secret"},
	}).AssertInvalidMessage("current_password", "The current password field is prohibited.")
	client.Put("/profile/password", url.Values{"password": {"new-secret"}, "password_confirmation": {"new-secret"}}).
		AssertValid()
	client.Get("/profile").AssertProp("hasPassword", true)
}

func TestNotificationSettingsStoreOnlyDisabledEvents(t *testing.T) {
	client := tests.New(t)
	user := userWithRole(t, client, access.Student)
	logIn(t, client, user)

	all := url.Values{}
	for _, key := range []string{"assignment_issued", "deadline_soon", "submission_returned", "submission_graded", "comment_added", "message_received", "parent_linked", "weekly_digest"} {
		all.Set("email["+key+"]", "1")
	}

	partial := url.Values{"email[weekly_digest]": {"0"}}
	client.Put("/profile/email-notifications", partial).AssertInvalid()

	unknown := cloneValues(all)
	unknown.Set("email[spam]", "1")
	client.Put("/profile/email-notifications", unknown).AssertInvalid()

	off := cloneValues(all)
	off.Set("email[weekly_digest]", "0")
	client.Put("/profile/email-notifications", off).AssertValid()
	fresh := client.Find[models.User](user.ID)
	if got := fresh.EmailNotifications; got == nil || len(got.V) != 1 || got.V["weekly_digest"] {
		t.Fatalf("stored settings = %+v", got)
	}
	client.Get("/profile").AssertProp("emailNotifications.weekly_digest", false).AssertProp("emailNotifications.deadline_soon", true)

	client.Put("/profile/email-notifications", all).AssertValid()
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "email_notifications": nil})
}

func cloneValues(v url.Values) url.Values {
	out := url.Values{}
	for k, vs := range v {
		out[k] = append([]string(nil), vs...)
	}
	return out
}

func TestGuestSendsLessonRequestAndStaffIsEmailed(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	admin := userWithRole(t, client, access.Admin)

	res := client.Post("/lesson-requests", url.Values{
		"name": {" Марія "}, "contact": {"+380501234567"}, "subject": {"geometry"}, "grade_level": {"9"}, "comment": {""},
	})
	assertFlash(t, client, res, "lessonRequested", "Марія")

	client.AssertDatabaseHas("lesson_requests", db.Values{
		"name": "Марія", "contact": "+380501234567", "subject": "geometry", "grade_level": 9, "comment": nil, "status": "new",
	})
	emails.AssertQueued(func(m mails.LessonRequestReceived, email mail.QueuedEmail) bool {
		return email.HasTo(admin.Email) && m.Name == "Марія"
	})
}

func TestLessonRequestValidatesInput(t *testing.T) {
	client := tests.New(t)

	client.Post("/lesson-requests", url.Values{"name": {""}, "contact": {"123"}, "subject": {"physics"}, "grade_level": {"12"}}).
		AssertInvalid("name", "contact", "subject", "grade_level")
	client.AssertDatabaseCount("lesson_requests", 0)
}

func TestHoneypotPretendsSuccessAndStoresNothing(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	res := client.Post("/lesson-requests", url.Values{"name": {"Бот"}, "contact": {"bot@example.com"}, "website": {"http://spam"}})
	assertFlash(t, client, res, "lessonRequested", "Бот")
	client.AssertDatabaseCount("lesson_requests", 0)
	emails.AssertNothingSent()
}

func TestLessonRequestsAreLimitedPerMinute(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	form := url.Values{"name": {"Марія"}, "contact": {"+380501234567"}}

	for range 3 {
		client.Post("/lesson-requests", form).AssertValid()
	}
	client.Post("/lesson-requests", form).AssertInvalidMessage("form", "Too Many Attempts.")
	client.AssertDatabaseCount("lesson_requests", 3)
}

// Відмова хвилинного ліміту не витрачає денний: за добу проходять рівно 30 заявок.
func TestMinuteRejectionsDoNotUseUpTheDailyLimit(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	client.Freeze()
	form := url.Values{"name": {"Марія"}, "contact": {"+380501234567"}}

	for i := range 10 {
		for range 3 {
			client.Post("/lesson-requests", form).AssertValid()
		}
		if i < 9 {
			client.Post("/lesson-requests", form).AssertInvalidMessage("form", "Too Many Attempts.")
			client.Travel(time.Minute)
		}
	}

	client.AssertDatabaseCount("lesson_requests", 30)
	client.Post("/lesson-requests", form).AssertInvalidMessage("form", "Too many requests today.")
}

func TestInvalidLessonRequestsCountTowardsTheLimit(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)

	for range 3 {
		client.Post("/lesson-requests", url.Values{"name": {""}}).AssertInvalid("name")
	}
	client.Post("/lesson-requests", url.Values{"name": {"Марія"}, "contact": {"+380501234567"}}).
		AssertInvalidMessage("form", "Too Many Attempts.")
}
