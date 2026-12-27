package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/mailtest"

	"app/access"
	"app/mails"
	"app/models"
	"app/tests"
)

// Сценарії G18: сторінка «Стати викладачем» і нові поля заявки.

func TestTeachingPageKnowsWhoIsLooking(t *testing.T) {
	w := newFreeWorld(t)
	w.handIn(w.student, w.issue(nil), "3/4")

	w.client.NewBrowser().Get("/teach").AssertOK().AssertInertia("Teaching/Show").
		AssertProp("viewer", "guest").AssertProp("waiting", 1)
	if sitemap := w.client.NewBrowser().Get("/sitemap.xml").AssertOK().Body; !strings.Contains(sitemap, "/teach</loc>") {
		t.Fatalf("у карті сайту немає /teach:\n%s", sitemap)
	}

	person := userWithRole(t, w.client, access.Student)
	if err := access.Sync(w.client.Context(), person.ID, nil); err != nil {
		t.Fatal(err)
	}
	as(w.client, person).Get("/teach").AssertOK().AssertProp("viewer", "newcomer")
	application(t, w.client, person, models.ApplicationPending, nil)
	as(w.client, person).Get("/teach").AssertOK().AssertProp("viewer", "applicant")
	as(w.client, w.teacher).Get("/teach").AssertOK().AssertProp("viewer", "teacher")
	as(w.client, w.student).Get("/teach").AssertOK().AssertProp("viewer", "other")
	as(w.client, w.admin).Get("/teach").AssertOK().AssertProp("viewer", "other")

	// Розділ відкритих курсів вимкнено: сторінка є, про чергу мовчить.
	w.settings(false, 4).AssertOK()
	w.client.NewBrowser().Get("/teach").AssertOK().AssertProp("waiting", nil)
}

func editedForm(edit func(url.Values)) url.Values {
	data := applyForm("math")
	edit(data)

	return data
}

func TestTeacherApplicationRequiresEducation(t *testing.T) {
	client := tests.New(t)
	newcomer(t, client)
	form := editedForm

	client.Post("/teacher-application", form(func(v url.Values) { v.Del("education") })).AssertInvalid("education")
	client.Post("/teacher-application", form(func(v url.Values) { v.Set("education", "   ") })).AssertInvalid("education")
	client.Post("/teacher-application", form(func(v url.Values) { v.Set("education", strings.Repeat("a", 1001)) })).
		AssertInvalid("education")
}

// Посилання відкриває адміністратор, тож схеми, крім http і https, не приймаємо.
func TestTeacherApplicationAcceptsOnlyWebLinks(t *testing.T) {
	client := tests.New(t)
	user := newcomer(t, client)
	form := editedForm

	for _, link := range []string{"javascript:alert(1)", "data:text/html,x", "ftp://example.com/diploma", "диплом"} {
		client.Post("/teacher-application", form(func(v url.Values) { v.Set("profile_url", link) })).AssertInvalid("profile_url")
	}

	client.Post("/teacher-application", form(func(v url.Values) {
		v.Set("profile_url", "https://example.com/olena")
		v.Set("wants_open_reviews", "1")
	})).AssertRedirect("/application")
	client.AssertDatabaseHas("teacher_applications", db.Values{
		"user_id": user.ID, "education": "Pedagogical university",
		"profile_url": "https://example.com/olena", "wants_open_reviews": true,
	})
	client.Get("/application").AssertProp("application.education", "Pedagogical university").
		AssertProp("application.wants_open_reviews", true)

	// Прапорець — лише побажання: до схвалення ні згоди, ні черги.
	if client.Find[models.User](user.ID).ReviewsOpenCourses {
		t.Fatal("заявка сама ввімкнула згоду перевіряти")
	}
	client.Get("/open-reviews").AssertRedirect("/application")
}

func TestApprovalTurnsOnOpenReviewsOnlyForThoseWhoAsked(t *testing.T) {
	w := newFreeWorld(t)
	emails := mailtest.New(w.client)
	apply := func(wants bool) (models.User, models.TeacherApplication) {
		user := userWithRole(t, w.client, access.Student)
		if err := access.Sync(w.client.Context(), user.ID, nil); err != nil {
			t.Fatal(err)
		}
		post(as(w.client, user), "/teacher-application", values{
			"subjects": []string{"math"}, "experience": "Рік", "education": "Університет", "wants_open_reviews": wants,
		}).AssertOK()
		id, err := db.Table("teacher_applications").WhereEq("user_id", user.ID).Value[int64](w.client.Context(), "id")
		if err != nil {
			t.Fatal(err)
		}

		return user, w.client.Find[models.TeacherApplication](id)
	}
	approve := func(user models.User, app models.TeacherApplication) (models.User, mails.TeacherApplicationApproved) {
		post(as(w.client, w.admin).From("/admin/teacher-applications"), applicationPath(app, "/approval"), nil).AssertOK()
		letters := mailsTo[mails.TeacherApplicationApproved](emails, user)
		if len(letters) != 1 {
			t.Fatalf("листів про схвалення: %d", len(letters))
		}

		return w.client.Find[models.User](user.ID), letters[0]
	}

	willing, app := apply(true)
	as(w.client, w.admin).Get(applicationPath(app)).AssertOK().
		AssertProp("application.wants_open_reviews", true).AssertProp("application.education", "Університет")
	willing, letter := approve(willing, app)
	if !willing.ReviewsOpenCourses || !strings.HasSuffix(letter.QueueURL, "/open-reviews") {
		t.Fatalf("згода = %v, посилання = %q", willing.ReviewsOpenCourses, letter.QueueURL)
	}
	as(w.client, willing).Get("/open-reviews").AssertOK()

	other, app := apply(false)
	other, letter = approve(other, app)
	if other.ReviewsOpenCourses || letter.QueueURL != "" {
		t.Fatalf("згода = %v, посилання = %q", other.ReviewsOpenCourses, letter.QueueURL)
	}

	// Відхилена заявка згоди не вмикає.
	refused, app := apply(true)
	post(as(w.client, w.admin).From(applicationPath(app)), applicationPath(app, "/rejection"), values{"reason": "Мало досвіду"}).AssertOK()
	if w.client.Find[models.User](refused.ID).ReviewsOpenCourses {
		t.Fatal("відмова ввімкнула згоду перевіряти")
	}
}

func TestStudentCannotApplyEvenWithTheCheckbox(t *testing.T) {
	client := tests.New(t)
	student := userWithRole(t, client, access.Student)

	post(as(client, student).WithoutRedirects(), "/teacher-application", values{
		"subjects": []string{"math"}, "experience": "Рік", "education": "Університет", "wants_open_reviews": true,
	}).AssertRedirect("/dashboard")
	client.AssertDatabaseCount("teacher_applications", 0)
	if client.Find[models.User](student.ID).ReviewsOpenCourses {
		t.Fatal("учень увімкнув згоду перевіряти")
	}
}
