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

// Сценарії — з ProfileApiTest (онбординг) і TeacherApplicationApiTest PHP-версії.

func application(t *testing.T, client *laraveltest.Client, user models.User, status models.TeacherApplicationStatus, reviewedAt *time.Time) models.TeacherApplication {
	t.Helper()
	app := models.TeacherApplication{
		UserID:     user.ID,
		Subjects:   db.NewJSON([]models.Subject{models.SubjectAlgebra}),
		Experience: "Five years at school",
		Status:     status,
		ReviewedAt: reviewedAt,
	}
	if status == models.ApplicationRejected {
		app.RejectReason = new("Мало досвіду")
	}
	if err := model.Create(client.Context(), &app); err != nil {
		t.Fatal(err)
	}

	return app
}

func newcomer(t *testing.T, client *laraveltest.Client) models.User {
	t.Helper()
	seedAccess(t, client)
	user := client.Create(factories.User)
	logIn(t, client, user)

	return user
}

func applyForm(subjects ...string) url.Values {
	return url.Values{"subjects[]": subjects, "experience": {"  Five years at school  "}, "contact": {""}, "education": {"  Pedagogical university  "}}
}

func TestNewcomerIsSentToOnboardingEverywhere(t *testing.T) {
	client := tests.New(t)
	newcomer(t, client)

	client.Get("/dashboard").AssertRedirect("/onboarding")
	client.Get("/profile").AssertRedirect("/onboarding")
	client.Get("/application").AssertRedirect("/onboarding")
	client.Get("/").AssertRedirect("/onboarding")
	client.Get("/onboarding").AssertOK().AssertInertia("Onboarding/Index")
}

func TestNewcomerBecomesStudent(t *testing.T) {
	client := tests.New(t)
	user := newcomer(t, client)

	client.Post("/onboarding", url.Values{"role": {"student"}}).AssertRedirect("/dashboard")

	roles, _ := access.RolesOf(client.Context(), user.ID)
	if len(roles) != 1 || roles[0] != access.Student {
		t.Fatalf("roles = %v", roles)
	}
	client.AssertDatabaseMissing("users", db.Values{"id": user.ID, "onboarded_at": nil})
	client.Get("/onboarding").AssertRedirect("/dashboard")
}

func TestOnboardingAcceptsOnlyStudentOrParentAndOnlyOnce(t *testing.T) {
	client := tests.New(t)
	newcomer(t, client)

	client.Post("/onboarding", url.Values{"role": {"teacher"}}).AssertInvalid("role")
	client.Post("/onboarding", url.Values{"role": {"admin"}}).AssertInvalid("role")
	client.Post("/onboarding", url.Values{"role": {"parent"}}).AssertRedirect("/dashboard")

	// Повторний вибір: етап уже не «онбординг», тож маршрут веде додому.
	client.Post("/onboarding", url.Values{"role": {"student"}}).AssertRedirect("/dashboard")
}

func TestTeacherApplicationIsSubmittedAndReviewersAreEmailed(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	admin := userWithRole(t, client, access.Admin)
	user := newcomer(t, client)

	client.Get("/onboarding/teacher").AssertOK().AssertInertia("Onboarding/TeacherApplication")
	client.Post("/teacher-application", applyForm("math", "geometry")).AssertRedirect("/application")

	client.AssertDatabaseHas("teacher_applications", db.Values{
		"user_id": user.ID, "status": "pending", "experience": "Five years at school", "contact": nil,
	})
	client.AssertDatabaseMissing("users", db.Values{"id": user.ID, "onboarded_at": nil})
	emails.AssertQueued(func(m mails.TeacherApplicationSubmitted, email mail.QueuedEmail) bool {
		return email.HasTo(admin.Email) && m.Email == user.Email && strings.HasSuffix(m.URL, "/admin/teacher-applications")
	})

	client.Get("/application").AssertOK().AssertInertia("Onboarding/ApplicationStatus").
		AssertProp("application.status", "pending")
	client.Get("/dashboard").AssertRedirect("/application")
	client.Get("/onboarding/teacher").AssertRedirect("/application")
}

func TestTeacherApplicationValidatesSubjects(t *testing.T) {
	client := tests.New(t)
	newcomer(t, client)

	client.Post("/teacher-application", url.Values{"experience": {"x"}}).AssertInvalid("subjects")
	client.Post("/teacher-application", applyForm("math", "algebra", "geometry", "math")).AssertInvalid("subjects")
	client.Post("/teacher-application", applyForm("math", "math")).AssertInvalid("subjects.1")
	client.Post("/teacher-application", applyForm("physics")).AssertInvalid("subjects.0")
	client.Post("/teacher-application", url.Values{"subjects[]": {"math"}, "experience": {strings.Repeat("a", 2001)}}).
		AssertInvalid("experience")
}

func TestPendingApplicationCanBeCancelledOrSwitchedToStudent(t *testing.T) {
	client := tests.New(t)
	user := newcomer(t, client)
	app := application(t, client, user, models.ApplicationPending, nil)

	client.Delete("/teacher-application").AssertRedirect("/onboarding")
	client.AssertDatabaseHas("teacher_applications", db.Values{"id": app.ID, "status": "cancelled"})

	second := application(t, client, user, models.ApplicationPending, nil)
	client.Post("/onboarding", url.Values{"role": {"student"}}).AssertRedirect("/dashboard")
	client.AssertDatabaseHas("teacher_applications", db.Values{"id": second.ID, "status": "cancelled"})
}

func TestCancellingWithoutPendingApplicationFails(t *testing.T) {
	client := tests.New(t)
	user := newcomer(t, client)
	application(t, client, user, models.ApplicationRejected, new(time.Now()))

	client.Delete("/teacher-application").AssertInvalidMessage("application", "There is no application under review.")
}

func TestRejectedApplicantCanReapplyOnlyAfterSevenDays(t *testing.T) {
	client := tests.New(t)
	user := newcomer(t, client)
	reviewed := time.Now().Add(-6 * 24 * time.Hour)
	application(t, client, user, models.ApplicationRejected, &reviewed)

	client.Get("/application").AssertProp("application.status", "rejected").AssertProp("canReapply", false)
	client.Get("/onboarding/teacher").AssertRedirect("/application")
	// Дата в UTC, як у PHP (app.timezone = UTC).
	client.Post("/teacher-application", applyForm("math")).
		AssertInvalidMessage("subjects", "You can apply again after "+reviewed.UTC().Add(7*24*time.Hour).Format("2006-01-02")+".")

	client.TravelTo(time.Now().Add(25 * time.Hour))
	logIn(t, client, user) // сесія за добу спливла
	client.Get("/application").AssertProp("canReapply", true)
	client.Post("/teacher-application", applyForm("math")).AssertRedirect("/application")
}

func TestTeacherCannotApplyAgain(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	logIn(t, client, teacher)

	client.Get("/onboarding/teacher").AssertRedirect("/dashboard")
	client.Post("/teacher-application", applyForm("math")).AssertRedirect("/dashboard")
	client.AssertDatabaseCount("teacher_applications", 0)
}
