package feature_test

import (
	"encoding/json"
	"html"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/access"
	"app/models"
)

// Здачі учня — як SubmissionApiTest PHP-версії. Відмінність від PHP-API: екран
// і «Здати» — Inertia (сторінка й редірект із тостом), автозбереження й фото —
// JSON-ендпоїнти для fetch. Гонки (§11) — у actions/submissions/photos_test.go.

func TestTodoListsOwnWorkReturnedFirstThenByDeadlineAndMissedLast(t *testing.T) {
	w := newSubWorld(t)
	now := w.client.Now()
	noDeadline := w.issue(func(a *models.Assignment) { a.Title = "Без дедлайну" })
	later := w.issue(func(a *models.Assignment) { a.Title = "Пізніше"; a.DueAt = new(now.Add(5 * 24 * time.Hour)) })
	sooner := w.issue(func(a *models.Assignment) { a.Title = "Раніше"; a.DueAt = new(now.Add(24 * time.Hour)) })
	missed := w.issue(func(a *models.Assignment) { a.Title = "Пропущене"; a.DueAt = new(now.Add(time.Hour)) })
	returned := w.issue(func(a *models.Assignment) {
		a.Title = "Повернуте"
		a.AttemptsLimit = 2
		a.DueAt = new(now.Add(time.Hour))
	})
	// Повернення викладачем — G6: перша спроба `returned`, друга — в роботі.
	first := w.submissionOf(returned, w.student)
	w.submit(w.student, first).AssertOK()
	if _, err := db.Table("submissions").WhereEq("id", first.ID).Update(w.client.Context(), db.Values{"status": models.SubmissionReturned}); err != nil {
		t.Fatal(err)
	}
	create(t, w.client, &models.Submission{AssignmentID: returned.ID, StudentID: w.student.ID, Status: models.SubmissionInProgress, Attempt: 2})

	w.client.Travel(2 * time.Hour)
	res := w.todo(w.student)

	active := res.Prop[[]map[string]any]("todo.active")
	assertIDs(t, assignmentIDsOf(t, active), returned.ID, sooner.ID, later.ID, noDeadline.ID, missed.ID)
	res.AssertProp("todo.active.4.is_missed", true).
		AssertProp("todo.active.0.attempt", 2).
		AssertProp("todo.active.0.is_missed", false).
		AssertProp("todo.active.0.assignment.course.title", "Алгебра 8 клас").
		AssertProp("todo.active.0.assignment.problems_count", 3).
		AssertPropCount("todo.done", 0)
}

func TestTodoShowsOnlyOwnSubmissionsFromCoursesTheStudentStillStudies(t *testing.T) {
	w := newSubWorld(t)
	closed := w.issue(nil)
	w.setAssignmentStatus(closed, models.AssignmentClosed)
	draft := w.issue(func(a *models.Assignment) { a.Status = models.AssignmentDraft; a.PublishedAt = nil })
	_ = draft
	open := w.issue(func(a *models.Assignment) { a.Title = "Відкрите" })

	assertIDs(t, assignmentIDsOf(t, w.todo(w.student).Prop[[]map[string]any]("todo.active")), open.ID)

	if _, err := db.Table("enrollments").WhereEq("course_id", w.course.ID).WhereEq("user_id", w.classmate.ID).Delete(w.client.Context()); err != nil {
		t.Fatal(err)
	}
	w.todo(w.classmate).AssertPropCount("todo.active", 0)
	w.show(w.classmate, w.submissionOf(open, w.classmate)).AssertForbidden()

	// Викладач — без здач, списки порожні.
	w.todo(w.teacher).AssertPropCount("todo.active", 0).AssertPropCount("todo.done", 0)
}

func TestStudentSeesProblemsWithoutCorrectAnswers(t *testing.T) {
	w := newSubWorld(t)
	submission := w.submissionOf(w.issue(nil), w.student)

	res := w.show(w.student, submission).AssertOK().AssertInertia("Submissions/Show")
	res.AssertProp("submission.status", "assigned").
		AssertProp("submission.accepts_work", true).
		AssertProp("submission.is_own", true).
		AssertProp("submission.answers_visible", false).
		AssertProp("submission.score", nil).
		AssertProp("submission.problems.0.problem_id", w.number.ID).
		AssertProp("submission.problems.0.points", 4).
		AssertProp("submission.problems.0.options", nil).
		AssertProp("submission.problems.0.correct_answer", nil).
		AssertProp("submission.problems.1.options", []string{`$\frac12$`, `$\frac13$`}).
		AssertProp("submission.problems.1.answer.value", nil).
		AssertProp("submission.problems.1.answer.result", nil).
		AssertProp("submission.problems.1.answer.points", nil)

	// Початковий HTML (data-page) і відповідь Inertia-переходу — без правильних відповідей.
	full := res.Body
	// Посилання на фото оновлюються частковим перезавантаженням лише `submission`.
	reload := res.ReloadOnly("submission").AssertProp("submission.id", submission.ID)
	for _, body := range []string{full, html.UnescapeString(full), reload.Body} {
		for _, secret := range []string{"3/4", `3\/4`, "2x+2", `"correct"`, "answer_spec", "solution", "Розвʼязок"} {
			if strings.Contains(body, secret) {
				t.Errorf("student page leaks %q", secret)
			}
		}
	}
	if !strings.Contains(html.UnescapeString(full), "Умова задачі типу number") {
		t.Fatal("full page has no data-page props")
	}
}

func TestOnlyTheOwnerReachesASubmission(t *testing.T) {
	w := newSubWorld(t)
	submission := w.submissionOf(w.issue(nil), w.student)
	assistant := assistantIn(t, w.client, w.course)
	admin := userWithRole(t, w.client, access.Admin)

	for _, user := range []models.User{w.classmate, w.teacher, assistant, admin} {
		w.show(user, submission).AssertForbidden()
		w.answer(user, submission, w.number, "1").AssertForbidden()
		as(w.client, user).WithoutRedirects().PostJSON(subPath(submission, "/submit"), nil).AssertForbidden()
	}
	if got := w.reload(submission).Status; got != models.SubmissionAssigned {
		t.Fatalf("status = %s", got)
	}
}

func TestStudentOfAnotherCourseCannotReachTheSubmission(t *testing.T) {
	w := newSubWorld(t)
	submission := w.submissionOf(w.issue(nil), w.student)
	other := courseOf(t, w.client, userWithRole(t, w.client, access.Teacher), "Геометрія")
	stranger := studentIn(t, w.client, other, nil)

	w.show(stranger, submission).AssertForbidden()
}

func TestGuestCannotReachASubmission(t *testing.T) {
	w := newSubWorld(t)
	submission := w.submissionOf(w.issue(nil), w.student)

	w.client.WithoutRedirects().Get(subPath(submission)).AssertRedirect("/login")
	fetch(w.client).PutBody(subAnswerPath(submission, w.number), "application/json", []byte(`{"value":"1"}`)).AssertUnauthorized()
}

func TestDraftAnswerIsSavedAndMovesTheWorkInProgress(t *testing.T) {
	w := newSubWorld(t)
	submission := w.submissionOf(w.issue(nil), w.student)

	w.answer(w.student, submission, w.number, " 0,75 ").AssertNoContent()
	w.answer(w.student, submission, w.choice, 1).AssertNoContent()
	w.answer(w.student, submission, w.choice, 0).AssertNoContent()

	if got := w.reload(submission).Status; got != models.SubmissionInProgress {
		t.Fatalf("status = %s", got)
	}
	w.show(w.student, submission).
		AssertProp("submission.status", "in_progress").
		AssertProp("submission.problems.0.answer.value", "0,75").
		AssertProp("submission.problems.1.answer.value", 0)
	w.client.AssertDatabaseCount("answers", 2)

	w.answer(w.student, submission, w.number, nil).AssertNoContent()
	assertAnswerValue(t, w, submission, w.number, "")
}

func TestAnswerValueMustFitTheProblem(t *testing.T) {
	w := newSubWorld(t)
	submission := w.submissionOf(w.issue(nil), w.student)
	outside := w.problem(models.AnswerNumber, `{"value":"1","tolerance":0}`)

	// Формат помилки — як у PHP: {"message", "errors": {поле: [текст]}}.
	w.answer(w.student, submission, w.choice, 5).AssertUnprocessable().AssertExactJSON(map[string]any{
		"message": "Choose one of the options.",
		"errors":  map[string]any{"value": []string{"Choose one of the options."}},
	})
	w.answer(w.student, submission, w.choice, "0").AssertUnprocessable().AssertJSONPath("errors.value.0", "Choose one of the options.")
	w.answerRaw(w.student, submission, w.choice, `{"value":1.0}`).AssertUnprocessable().AssertJSONPath("errors.value.0", "Choose one of the options.")
	w.answer(w.student, submission, w.number, []string{"1"}).AssertUnprocessable().AssertJSONPath("errors.value.0", "The answer must be text.")
	w.answer(w.student, submission, w.expression, strings.Repeat("x", 501)).AssertUnprocessable().AssertJSONPath("errors.value.0", "The answer is too long.")
	w.answerRaw(w.student, submission, w.number, `{}`).AssertUnprocessable().AssertJSONPath("errors.value.0", "The value field must be present.")

	// Задача не з цього завдання — 404 з JSON {"message"}.
	res := w.answer(w.student, submission, outside, "1").AssertNotFound()
	if _, ok := res.JSON[map[string]any]()["message"]; !ok {
		t.Fatalf("404 body = %s", res.Body)
	}
	fetch(as(w.client, w.student)).PutBody(subPath(submission, "/answers/999999"), "application/json", []byte(`{"value":"1"}`)).AssertNotFound()
	w.client.AssertDatabaseCount("answers", 0)
}

// JSON-ендпоїнти віддають помилки як PHP-API: 403 і 404 — {"message"}, 429 —
// {"message": "Too Many Attempts."}.
func TestJSONEndpointsAnswerErrorsAsJSON(t *testing.T) {
	w := newSubWorld(t)
	submission := w.submissionOf(w.issue(nil), w.student)

	forbidden := w.answer(w.classmate, submission, w.number, "1").AssertForbidden()
	if message, _ := forbidden.JSON[map[string]any]()["message"].(string); message == "" {
		t.Fatalf("403 body = %s", forbidden.Body)
	}
	fetch(as(w.client, w.student)).PutBody("/submissions/999999/answers/1", "application/json", []byte(`{"value":"1"}`)).
		AssertNotFound().AssertJSONStructure([]string{"message"})
}

func TestAutosaveIsLimitedPerUser(t *testing.T) {
	w := newSubWorld(t)
	submission := w.submissionOf(w.issue(nil), w.student)
	// Лічильник поповнюється з часом — зупиняємо годинник.
	w.client.Freeze()

	// 120 на хвилину на користувача — один лічильник на всі здачі й задачі.
	for range 120 {
		w.answer(w.student, submission, w.number, "1").AssertNoContent()
	}
	w.answer(w.student, submission, w.choice, 1).AssertTooManyRequests().
		AssertExactJSON(map[string]any{"message": "Too Many Attempts."}).
		AssertHeaderPresent("Retry-After")
	// Лічильник свій у кожного користувача.
	w.answer(w.classmate, w.submissionOf(w.issue(nil), w.classmate), w.number, "1").AssertNoContent()
}

func TestPhotoUploadsAreLimitedPerUser(t *testing.T) {
	w := newSubWorld(t)
	submission := w.submissionOf(w.issue(nil), w.student)
	outside := w.problem(models.AnswerNumber, `{"value":"1","tolerance":0}`)
	w.client.Freeze()

	// Ліміт стоїть перед перевірками, тож рахуються й відмови (як throttle у PHP).
	for range 20 {
		w.upload(w.student, submission, outside, webtest.FakeImage("file", "a.png", 2, 2)).AssertNotFound()
	}
	w.upload(w.student, submission, w.number, webtest.FakeImage("file", "a.png", 2, 2)).AssertTooManyRequests().
		AssertExactJSON(map[string]any{"message": "Too Many Attempts."})
}

// Сторінка шле X-XSRF-TOKEN зі значенням cookie XSRF-TOKEN; без Sec-Fetch-Site
// (старий браузер, HTTP) лише токен пропускає запит.
func TestJSONEndpointsAcceptTheXSRFHeader(t *testing.T) {
	w := newSubWorld(t)
	submission := w.submissionOf(w.issue(nil), w.student)
	browser := as(w.client, w.student)
	// Як у браузері: сире (зашифроване) значення cookie, декодоване з URL.
	var token string
	for _, line := range browser.Get(subPath(submission)).AssertOK().Header.Values("Set-Cookie") {
		if set, err := http.ParseSetCookie(line); err == nil && set.Name == "XSRF-TOKEN" {
			token, _ = url.PathUnescape(set.Value)
		}
	}
	if token == "" {
		t.Fatal("no XSRF-TOKEN cookie")
	}
	crossSite := fetch(browser).WithHeader("Sec-Fetch-Site", "cross-site")

	crossSite.PutBody(subAnswerPath(submission, w.number), "application/json", []byte(`{"value":"1"}`)).AssertForbidden()
	crossSite.WithHeader("X-XSRF-TOKEN", token).
		PutBody(subAnswerPath(submission, w.number), "application/json", []byte(`{"value":"1"}`)).AssertNoContent()
}

func TestAutoCheckedWorkIsGradedAtOnce(t *testing.T) {
	w := newSubWorld(t)
	assignment := w.issue(nil)
	submission := w.submissionOf(assignment, w.student)
	w.answer(w.student, submission, w.number, "0,75").AssertNoContent()
	w.answer(w.student, submission, w.choice, 1).AssertNoContent()
	w.answer(w.student, submission, w.expression, `2\left(x+1\right)`).AssertNoContent()

	res := w.submit(w.student, submission).AssertOK().AssertInertia("Submissions/Show")
	assertFlash(t, w.client, res, "toast", "Роботу здано й оцінено")
	res.AssertProp("submission.status", "graded").
		AssertProp("submission.score", 6).
		AssertProp("submission.max_score", 9).
		AssertProp("submission.percent", 66.67).
		AssertProp("submission.grade_12", 7).
		AssertProp("submission.is_late", false).
		AssertProp("submission.accepts_work", false).
		AssertProp("submission.problems.0.answer.result", "correct").
		AssertProp("submission.problems.0.answer.points", 4).
		AssertProp("submission.problems.1.answer.result", "incorrect").
		AssertProp("submission.problems.1.answer.points", 0).
		AssertProp("submission.answers_visible", true).
		AssertProp("submission.problems.1.correct_answer.correct", 0)

	stored := w.reload(submission)
	if stored.GradedBy != nil || stored.SubmittedAt == nil || stored.GradedAt == nil {
		t.Fatalf("graded_by=%v submitted_at=%v graded_at=%v", stored.GradedBy, stored.SubmittedAt, stored.GradedAt)
	}

	// Автозбереження, що запізнилося після здачі, — відмова; здати вдруге — теж.
	w.answer(w.student, submission, w.number, "1").AssertUnprocessable().
		AssertJSONPath("errors.submission.0", "The work is already submitted.")
	again := w.submit(w.student, submission)
	if got := fieldErrors(again)["submission"]; len(got) != 1 || got[0] != "The work is already submitted." {
		t.Fatalf("errors = %v", fieldErrors(again))
	}
	assertAnswerValue(t, w, submission, w.number, `"0,75"`)
	w.todo(w.student).AssertProp("todo.done.0.status", "graded").AssertProp("todo.done.0.id", submission.ID)
}

func TestUnansweredProblemsCountAsZero(t *testing.T) {
	w := newSubWorld(t)
	submission := w.submissionOf(w.issue(nil), w.student)

	w.submit(w.student, submission).
		AssertProp("submission.status", "graded").
		AssertProp("submission.score", 0).
		AssertProp("submission.grade_12", 1)
	// Відповідь є для кожної задачі — і для непочатої.
	w.client.AssertDatabaseCount("answers", 3)
	w.client.AssertDatabaseHas("answers", db.Values{"submission_id": submission.ID, "problem_id": w.choice.ID, "auto_result": "incorrect", "auto_points": 0})
}

func TestWorkWithAnOpenAnswerWaitsForTheTeacher(t *testing.T) {
	w := newSubWorld(t)
	submission := w.submissionOf(w.issue(nil, subItem{w.number, 2}, subItem{w.text, 3}), w.student)
	w.answer(w.student, submission, w.number, "3/4").AssertNoContent()
	w.answer(w.student, submission, w.text, "Бо кути при основі рівні.").AssertNoContent()

	res := w.submit(w.student, submission)
	assertFlash(t, w.client, res, "toast", "Роботу здано")
	res.AssertProp("submission.status", "submitted").
		AssertProp("submission.score", nil).
		AssertProp("submission.grade_12", nil).
		AssertProp("submission.problems.0.answer.points", nil).
		AssertProp("submission.answers_visible", false)
	w.client.AssertDatabaseHas("answers", db.Values{"problem_id": w.number.ID, "auto_result": "correct", "auto_points": 2})
	w.client.AssertDatabaseHas("answers", db.Values{"problem_id": w.text.ID, "auto_result": "needs_review", "auto_points": nil})
}

func TestAfterTheDeadlineWorkIsMissedUnlessLateWorkIsAllowed(t *testing.T) {
	w := newSubWorld(t)
	now := w.client.Now()
	strict := w.issue(func(a *models.Assignment) { a.DueAt = new(now.Add(time.Hour)) })
	lenient := w.issue(func(a *models.Assignment) { a.DueAt = new(now.Add(time.Hour)); a.AllowLate = true })
	strictSub, lenientSub := w.submissionOf(strict, w.student), w.submissionOf(lenient, w.student)
	w.answer(w.student, strictSub, w.number, "3/4").AssertNoContent()

	w.client.Travel(2 * time.Hour)
	w.answer(w.student, strictSub, w.number, "1").AssertUnprocessable().
		AssertJSONPath("errors.submission.0", "The deadline has passed.")
	if got := fieldErrors(w.submit(w.student, strictSub))["submission"]; len(got) == 0 || got[0] != "The deadline has passed." {
		t.Fatalf("submit strict errors = %v", got)
	}
	w.show(w.student, strictSub).
		AssertProp("submission.is_missed", true).
		AssertProp("submission.accepts_work", false).
		AssertProp("submission.problems.0.answer.value", "3/4")

	w.answer(w.student, lenientSub, w.number, "3/4").AssertNoContent()
	w.submit(w.student, lenientSub).AssertProp("submission.is_late", true).AssertProp("submission.status", "graded")

	// Викладач переносить дедлайн — пропущене знову приймається, без запізнення.
	w.setDue(strict, new(w.client.Now().Add(24*time.Hour)))
	w.submit(w.student, strictSub).AssertProp("submission.is_late", false).AssertProp("submission.status", "graded")
}

func TestClosedAssignmentAndArchivedCourseAcceptNoWork(t *testing.T) {
	w := newSubWorld(t)
	closed := w.issue(nil)
	closedSub := w.submissionOf(closed, w.student)
	w.setAssignmentStatus(closed, models.AssignmentClosed)

	w.answer(w.student, closedSub, w.number, "1").AssertUnprocessable().
		AssertJSONPath("errors.submission.0", "The assignment is closed.")
	if got := fieldErrors(w.submit(w.student, closedSub))["submission"]; len(got) == 0 || got[0] != "The assignment is closed." {
		t.Fatalf("errors = %v", got)
	}

	other := w.submissionOf(w.issue(nil), w.student)
	if _, err := db.Table("courses").WhereEq("id", w.course.ID).Update(w.client.Context(), db.Values{"status": models.CourseArchived}); err != nil {
		t.Fatal(err)
	}
	if got := fieldErrors(w.submit(w.student, other))["submission"]; len(got) == 0 || got[0] != "The course is archived." {
		t.Fatalf("errors = %v", got)
	}
	w.upload(w.student, other, w.number, webtest.FakeImage("file", "a.png", 2, 2)).AssertUnprocessable().
		AssertJSONPath("errors.submission.0", "The course is archived.")
}

func TestCorrectAnswersFollowShowAnswersAfter(t *testing.T) {
	w := newSubWorld(t)
	now := w.client.Now()

	never := w.submissionOf(w.issue(func(a *models.Assignment) { a.ShowAnswersAfter = models.ShowAnswersNever }), w.student)
	w.submit(w.student, never).
		AssertProp("submission.status", "graded").
		AssertProp("submission.answers_visible", false).
		AssertProp("submission.problems.0.correct_answer", nil)

	afterDue := w.issue(func(a *models.Assignment) {
		a.ShowAnswersAfter = models.ShowAnswersAfterDue
		a.DueAt = new(now.Add(time.Hour))
	})
	dueSub := w.submissionOf(afterDue, w.student)
	w.submit(w.student, dueSub).AssertProp("submission.answers_visible", false)

	lateAllowed := w.issue(func(a *models.Assignment) {
		a.ShowAnswersAfter = models.ShowAnswersAfterDue
		a.DueAt = new(now.Add(time.Hour))
		a.AllowLate = true
	})
	noDeadline := w.issue(func(a *models.Assignment) { a.ShowAnswersAfter = models.ShowAnswersAfterDue })
	for _, a := range []models.Assignment{lateAllowed, noDeadline} {
		w.submit(w.student, w.submissionOf(a, w.student)).AssertProp("submission.answers_visible", false)
	}

	w.client.Travel(2 * time.Hour)
	w.show(w.student, dueSub).
		AssertProp("submission.answers_visible", true).
		AssertProp("submission.problems.0.correct_answer.value", "3/4")
	// Однокласник не здав — пропущено, але відповіді лише після закриття.
	classmateSub := w.submissionOf(afterDue, w.classmate)
	w.show(w.classmate, classmateSub).
		AssertProp("submission.is_missed", true).
		AssertProp("submission.answers_visible", false).
		AssertProp("submission.problems.0.correct_answer", nil)
	w.setAssignmentStatus(afterDue, models.AssignmentClosed)
	w.show(w.classmate, classmateSub).AssertProp("submission.answers_visible", true)

	for _, a := range []models.Assignment{lateAllowed, noDeadline} {
		w.show(w.student, w.submissionOf(a, w.student)).AssertProp("submission.answers_visible", false)
		w.setAssignmentStatus(a, models.AssignmentClosed)
		w.show(w.student, w.submissionOf(a, w.student)).AssertProp("submission.answers_visible", true)
	}

	withText := w.submissionOf(w.issue(nil, subItem{w.number, 1}, subItem{w.text, 1}), w.student)
	w.answer(w.student, withText, w.text, "Бо кути рівні.").AssertNoContent()
	w.submit(w.student, withText).
		AssertProp("submission.status", "submitted").
		AssertProp("submission.answers_visible", false)
}

// Стара спроба показує відповіді лише тоді, коли їх показує остання.
func TestOlderAttemptShowsAnswersOnlyWhenTheLatestDoes(t *testing.T) {
	w := newSubWorld(t)
	assignment := w.issue(func(a *models.Assignment) { a.AttemptsLimit = 2 })
	first := w.submissionOf(assignment, w.student)
	w.submit(w.student, first).AssertProp("submission.answers_visible", true)
	if _, err := db.Table("submissions").WhereEq("id", first.ID).Update(w.client.Context(), db.Values{"status": models.SubmissionGraded}); err != nil {
		t.Fatal(err)
	}
	second := models.Submission{AssignmentID: assignment.ID, StudentID: w.student.ID, Status: models.SubmissionInProgress, Attempt: 2}
	create(t, w.client, &second)

	w.show(w.student, first).AssertProp("submission.answers_visible", false).AssertProp("submission.problems.0.correct_answer", nil)
	w.show(w.student, second).
		AssertProp("submission.previous_attempt.id", first.ID).
		AssertProp("submission.previous_attempt.score", 0).
		AssertProp("submission.problems.0.previous.points", 0).
		AssertProp("submission.accepts_work", true)
}

func TestPhotosOfTheSolution(t *testing.T) {
	w := newSubWorld(t)
	file := w.problem(models.AnswerFile, `{}`)
	submission := w.submissionOf(w.issue(nil, subItem{file, 5}, subItem{w.number, 1}), w.student)

	w.upload(w.student, submission, file, webtest.File{Field: "file", Name: "розвʼязок.jpg", Content: jpegOf(t, 1)}).
		AssertCreated().
		AssertJSONPath("name", "розвʼязок").
		AssertJSONPath("file_name", "розвʼязок.jpg").
		AssertJSONPath("mime_type", "image/jpeg")
	w.show(w.student, submission).
		AssertProp("submission.status", "in_progress").
		AssertPropCount("submission.problems.0.answer.photos", 1)
	if url := w.show(w.student, submission).Prop[*string]("submission.problems.0.answer.photos.0.url"); url == nil {
		t.Fatal("photo has no url")
	}

	svg := webtest.File{Field: "file", Name: "photo.jpg", Content: []byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`)}
	w.upload(w.student, submission, file, svg).AssertUnprocessable().AssertJSONPath("errors.file.0", "Upload a JPG, PNG or WebP photo.")
	w.upload(w.student, submission, file, webtest.File{Field: "file", Name: "big.jpg", Content: jpegOf(t, 10241)}).
		AssertUnprocessable().AssertJSONPath("errors.file.0", "The photo must be at most 10 MB.")
	fetch(as(w.client, w.student)).Upload(subAnswerPath(submission, file)+"/photos", nil).
		AssertUnprocessable().AssertJSONPath("errors.file.0", "Choose a photo.")
	w.upload(w.classmate, submission, file, webtest.FakeImage("file", "a.png", 2, 2)).AssertForbidden()

	for range 4 {
		w.upload(w.student, submission, file, webtest.FakeImage("file", "p.png", 2, 2)).AssertCreated()
	}
	w.upload(w.student, submission, file, webtest.FakeImage("file", "six.png", 2, 2)).AssertUnprocessable().
		AssertJSONPath("errors.file.0", "A problem can have at most 5 photos.")
	if n := len(w.photoFiles()); n != 5 {
		t.Fatalf("files = %d, want 5", n)
	}

	// Фото однокласника не видалити через свою здачу.
	classmateSub := w.submissionOf(w.issue(nil, subItem{file, 5}), w.classmate)
	w.upload(w.classmate, classmateSub, file, webtest.FakeImage("file", "c.png", 2, 2)).AssertCreated()
	foreign := w.photoRows(classmateSub, file)[0]
	photos := w.photoRows(submission, file)
	fetch(as(w.client, w.student)).Delete(subAnswerPath(submission, file) + "/photos/" + itoa(foreign.ID)).AssertNotFound()
	fetch(as(w.client, w.student)).Delete(subAnswerPath(submission, w.number) + "/photos/" + itoa(photos[0].ID)).AssertNotFound()
	fetch(as(w.client, w.student)).Delete(subAnswerPath(submission, file) + "/photos/" + itoa(photos[0].ID)).AssertNoContent()
	if n := len(w.photoRows(submission, file)); n != 4 {
		t.Fatalf("photos = %d, want 4", n)
	}

	w.submit(w.student, submission).AssertProp("submission.status", "submitted")
	fetch(as(w.client, w.student)).Delete(subAnswerPath(submission, file)+"/photos/"+itoa(photos[1].ID)).
		AssertUnprocessable().AssertJSONPath("errors.submission.0", "The work is already submitted.")
	// Відповідь на файлову задачу без фото — нуль.
	w.client.AssertDatabaseHas("answers", db.Values{"submission_id": submission.ID, "problem_id": file.ID, "auto_result": "needs_review"})
}

func TestCourseScaleOverridesTheSystemOne(t *testing.T) {
	w := newSubWorld(t)
	scale := models.GradingScale{Name: "Сувора", OwnerID: &w.teacher.ID, Thresholds: db.JSON[[]models.GradeThreshold]{V: []models.GradeThreshold{
		{Grade: 12, Min: 100}, {Grade: 6, Min: 50}, {Grade: 1, Min: 0},
	}}}
	create(t, w.client, &scale)
	if _, err := db.Table("courses").WhereEq("id", w.course.ID).Update(w.client.Context(), db.Values{"grading_scale_id": scale.ID}); err != nil {
		t.Fatal(err)
	}
	submission := w.submissionOf(w.issue(nil), w.student)
	w.answer(w.student, submission, w.number, "3/4").AssertNoContent()
	w.answer(w.student, submission, w.choice, 0).AssertNoContent()

	w.submit(w.student, submission).
		AssertProp("submission.percent", 77.78).
		AssertProp("submission.grade_12", 6)
}

// Автозбереження й здача однієї здачі йдуть по черзі під замком здачі (FOR UPDATE).
// Справжньої паралельності в go test немає (кожен тест — одна транзакція, дії —
// savepoint-и), тож перевіряємо обидва можливі порядки: збережене до здачі
// зараховується, після — відмова, а оцінка не змінюється.
func TestAutosaveAndSubmitAreSerialized(t *testing.T) {
	w := newSubWorld(t)
	submission := w.submissionOf(w.issue(nil), w.student)

	w.answer(w.student, submission, w.number, "3/4").AssertNoContent()
	w.submit(w.student, submission).AssertProp("submission.score", 4)
	w.answer(w.student, submission, w.choice, 0).AssertUnprocessable().
		AssertJSONPath("errors.submission.0", "The work is already submitted.")

	stored := w.reload(submission)
	if stored.Score == nil || stored.Score.String() != "4.00" {
		t.Fatalf("score = %v", stored.Score)
	}
	assertAnswerValue(t, w, submission, w.choice, "")
}

func itoa(id int64) string {
	encoded, _ := json.Marshal(id)
	return string(encoded)
}

// assertAnswerValue — збережене значення відповіді як JSON; "" — SQL NULL або рядка немає.
func assertAnswerValue(t *testing.T, w *subWorld, submission models.Submission, problem models.Problem, want string) {
	t.Helper()
	answer, err := model.Query[models.Answer]().
		WhereEq("submission_id", submission.ID).
		WhereEq("problem_id", problem.ID).
		First(w.client.Context())
	if db.IsNotFound(err) && want == "" {
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	got := ""
	if answer.Value != nil {
		got = string(answer.Value.V)
	}
	if got != want {
		t.Fatalf("answer value = %s, want %s", got, want)
	}
}
