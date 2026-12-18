package feature_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/webtest"

	"app/access"
	"app/models"
)

// Перевірка робіт — як ReviewApiTest PHP-версії. Відмінність від PHP-API: черга й
// екран перевірки — сторінки Inertia, «Оцінити» й «Повернути» — форми з редіректом
// назад і тостом, коментар — JSON-ендпоїнт для fetch, а список коментарів — prop.
// Збій повернення посеред копіювання фото — в actions/submissions/review_return_test.go.

// ---- черга -------------------------------------------------------------------

func TestQueueHasOneCardPerStudentAndAssignmentInThreeStates(t *testing.T) {
	w := newRevWorld(t)
	id := w.issue(nil)
	waiting := w.handIn(w.student, id, "0.75")
	w.client.Travel(time.Minute)
	graded := w.handIn(w.classmate, id, "0.75")
	w.grade(graded, []values{w.textMark(6, nil)}).AssertOK()
	returned := w.handIn(w.other, id, "0.75")
	w.returnWork(returned, nil).AssertOK()
	// Індивідуальний учень ще не здав — його в черзі немає.

	res := w.queue(w.teacher).AssertOK().AssertInertia("Reviews/Queue")
	got := cardsOf(res, "queue")
	want := [][2]any{{waiting.ID, "submitted"}, {returned.ID, "returned"}, {graded.ID, "graded"}}
	if !slices.Equal(got, want) {
		t.Fatalf("queue = %v, want %v", got, want)
	}
	res.AssertProp("queue.0.unchecked_count", 1).
		AssertProp("queue.0.student.name", w.student.Name).
		AssertProp("queue.0.student.group.name", "8-А").
		AssertProp("queue.0.student.group.color", "blue").
		AssertProp("queue.0.assignment.title", "Системи рівнянь").
		AssertProp("queue.2.grade_12", 12).
		AssertProp("queue.2.score", 10).
		AssertProp("course.title", "Алгебра 8 клас").
		AssertProp("course.status", "active").
		AssertProp("filters.group", nil).
		AssertPropCount("options.students", 3).
		AssertPropCount("options.groups", 2).
		AssertPropCount("options.assignments", 1).
		AssertProp("options.has_individuals", false)
}

func TestResubmittedReworkReplacesTheReturnedCard(t *testing.T) {
	w := newRevWorld(t)
	id := w.issue(nil)
	first := w.handIn(w.student, id, "0.75")
	w.returnWork(first, nil).AssertOK()
	second := w.handIn(w.student, id, "0.75", 2)

	res := w.queue(w.teacher).AssertOK()
	if got := cardsOf(res, "queue"); !slices.Equal(got, [][2]any{{second.ID, "submitted"}}) {
		t.Fatalf("queue = %v", got)
	}
	res.AssertProp("queue.0.attempt", 2)
}

func TestReturnedCardsComeNewestFirst(t *testing.T) {
	w := newRevWorld(t)
	id := w.issue(nil)
	earlier := w.handIn(w.student, id, "0.75")
	w.client.Travel(time.Minute)
	later := w.handIn(w.classmate, id, "0.75")
	// Першою повернули раніше здану — у колонці вона має стояти нижче.
	w.returnWork(earlier, nil).AssertOK()
	w.client.Travel(time.Minute)
	w.returnWork(later, nil).AssertOK()

	assertIDs(t, cardIDs(w.queue(w.teacher).AssertOK(), "queue"), later.ID, earlier.ID)
}

func TestQueueFiltersByGroupIndividualStudentAndAssignment(t *testing.T) {
	w := newRevWorld(t)
	id := w.issue(nil)
	another := w.issue(func(a *models.Assignment) { a.Title = "Інше завдання" })
	mine := w.handIn(w.student, id, "0.75")
	foreign := w.handIn(w.other, id, "0.75")
	single := w.handIn(w.individual, id, "0.75")
	extra := w.handIn(w.student, another, "0.75")

	ids := func(query string) []int64 {
		ids := cardIDs(w.queue(w.teacher, query).AssertOK(), "queue")
		slices.Sort(ids)
		return ids
	}
	sorted := func(ids ...int64) []int64 { slices.Sort(ids); return ids }

	assertIDs(t, ids("?group="+itoa(w.groupB.ID)), foreign.ID)
	assertIDs(t, ids("?group=individual"), single.ID)
	assertIDs(t, ids("?student="+itoa(w.student.ID)), sorted(mine.ID, extra.ID)...)
	assertIDs(t, ids("?assignment="+itoa(another.ID)), extra.ID)

	// Фільтр — у props; варіанти фільтрів — з усієї черги.
	w.queue(w.teacher, "?group=individual&student="+itoa(w.individual.ID)).AssertOK().
		AssertProp("filters.group", "individual").
		AssertProp("filters.student", w.individual.ID).
		AssertProp("filters.assignment", nil).
		AssertPropCount("queue", 1).
		AssertPropCount("options.students", 3).
		AssertPropCount("options.assignments", 2).
		AssertProp("options.has_individuals", true)

	// Неправильний фільтр відкидається, як інші фільтри GET-сторінок (у PHP-API — 422).
	w.queue(w.teacher, "?group=abc").AssertOK().AssertProp("filters.group", nil).AssertPropCount("queue", 4)
}

func TestLimitedAssistantSeesAndReviewsOnlyOwnGroups(t *testing.T) {
	w := newRevWorld(t)
	assistant := assistantIn(t, w.client, w.course, w.group)
	id := w.issue(nil)
	mine := w.handIn(w.student, id, "0.75")
	foreign := w.handIn(w.other, id, "0.75")
	individual := w.handIn(w.individual, id, "0.75")

	assertIDs(t, cardIDs(w.queue(assistant).AssertOK(), "queue"), mine.ID)

	w.review(assistant, mine).AssertOK().AssertInertia("Reviews/Show")
	w.grade(mine, []values{w.textMark(5, nil)}, assistant).AssertOK()

	for _, hidden := range []models.Submission{foreign, individual} {
		w.review(assistant, hidden).AssertForbidden()
		w.grade(hidden, []values{w.textMark(5, nil)}, assistant).AssertForbidden()
		w.returnWork(hidden, nil, assistant).AssertForbidden()
		w.comment(assistant, hidden, values{"body": "Привіт"}).AssertForbidden()
	}

	// Асистент без обмежень бачить усіх.
	full := assistantIn(t, w.client, w.course)
	w.queue(full).AssertOK().AssertPropCount("queue", 3)
}

func TestStudentsAndOutsidersCannotReview(t *testing.T) {
	w := newRevWorld(t)
	id := w.issue(nil)
	submission := w.handIn(w.student, id, "0.75")
	stranger := userWithRole(t, w.client, access.Teacher)
	courseOf(t, w.client, stranger, "Чужий курс")

	for _, user := range []models.User{w.student, w.classmate, stranger} {
		w.queue(user).AssertForbidden()
		w.review(user, submission).AssertForbidden()
		w.grade(submission, []values{w.textMark(6, nil)}, user).AssertForbidden()
		w.returnWork(submission, nil, user).AssertForbidden()
	}
	w.comment(w.classmate, submission, values{"body": "Підглядаю"}).AssertForbidden()

	guest := w.client.NewBrowser().WithoutRedirects()
	guest.Get(coursePath(w.course, "/review")).AssertRedirect("/login")
	guest.Get(reviewPath(submission)).AssertRedirect("/login")
	fetch(w.client.NewBrowser()).PostBody(subPath(submission, "/comments"), "application/json", []byte(`{"body":"x"}`)).AssertUnauthorized()

	if got := w.reload(submission).Status; got != models.SubmissionSubmitted {
		t.Fatalf("status = %s", got)
	}
}

// ---- екран перевірки й оцінювання ------------------------------------------------

func TestReviewScreenShowsAnswersAutoResultsAndCorrectAnswers(t *testing.T) {
	w := newRevWorld(t)
	submission := w.handIn(w.student, w.issue(nil), "0.5")

	w.review(w.teacher, submission).AssertOK().AssertInertia("Reviews/Show").
		AssertProp("submission.status", "submitted").
		AssertProp("submission.assignment.course.status", "active").
		AssertProp("submission.grade_block", nil).
		AssertProp("submission.return_block", nil).
		AssertProp("submission.answers_seen", false).
		AssertProp("submission.student.group.name", "8-А").
		AssertProp("submission.assignment.attempts_limit", 2).
		AssertProp("submission.assignment.course.grading_scale.0", values{"grade": 12, "min": 96}).
		AssertProp("submission.problems.0.correct_answer.value", "3/4").
		AssertProp("submission.problems.0.solution", "Розвʼязок: 3/4 і 2x+2.").
		AssertProp("submission.problems.0.answer.value", "0.5").
		AssertProp("submission.problems.0.answer.auto_result", "incorrect").
		AssertProp("submission.problems.0.answer.points", 0).
		AssertProp("submission.problems.1.answer.auto_result", "needs_review").
		AssertProp("submission.problems.1.answer.teacher_points", nil).
		AssertProp("submission.attempts.0.id", submission.ID).
		AssertProp("can.comment", true).
		AssertPropCount("comments", 0).
		AssertPropCount("queue", 1)
}

func TestTeacherGradesWithPartialPointsAndNotes(t *testing.T) {
	w := newRevWorld(t)
	submission := w.handIn(w.student, w.issue(nil), "0.5")

	// Число — неправильно (0 з 4), але викладач дає 1,5 за хід розвʼязку; текст —
	// 4,5 з 6. Разом 6 з 10 → 60% → 7 за стандартною шкалою.
	w.grade(submission, []values{
		{"problem_id": w.number.ID, "teacher_points": 1.5, "teacher_note": "  Хід правильний, арифметика — ні.  "},
		w.textMark(4.5, "Не перевірено підстановкою."),
	}).AssertOK().AssertInertia("Reviews/Show").
		AssertFlash("toast", "Оцінено: 7").
		AssertProp("submission.status", "graded").
		AssertProp("submission.score", 6).
		AssertProp("submission.max_score", 10).
		AssertProp("submission.percent", 60).
		AssertProp("submission.grade_12", 7).
		AssertProp("submission.problems.0.answer.teacher_points", 1.5).
		AssertProp("submission.problems.0.answer.teacher_note", "Хід правильний, арифметика — ні.")

	if got := w.reload(submission).GradedBy; got == nil || *got != w.teacher.ID {
		t.Fatalf("graded_by = %v", got)
	}

	// Учень бачить бали, нотатки й оцінку.
	w.show(w.student, submission).AssertOK().
		AssertProp("submission.grade_12", 7).
		AssertProp("submission.problems.0.answer.points", 1.5).
		AssertProp("submission.problems.1.answer.teacher_note", "Не перевірено підстановкою.")

	// Переоцінити можна; null повертає бал автоперевірки.
	w.grade(submission, []values{{"problem_id": w.number.ID, "teacher_points": nil, "teacher_note": nil}}).AssertOK().
		AssertProp("submission.score", 4.5).
		AssertProp("submission.problems.0.answer.teacher_note", nil)
}

func TestGradingRejectsWrongPointsAndUncheckedProblems(t *testing.T) {
	w := newRevWorld(t)
	submission := w.handIn(w.student, w.issue(nil), "0.75")
	foreign := w.problem(models.AnswerNumber, `{"value":"1","tolerance":0}`)

	assertOnlyMessage(t, w.grade(submission, []values{w.textMark(6.5, nil)}),
		"problems.0.teacher_points", "Points cannot exceed the points for the problem.")
	assertOnlyMessage(t, w.grade(submission, []values{w.textMark(-1, nil)}),
		"problems.0.teacher_points", "Points cannot be negative.")
	assertOnlyMessage(t, w.grade(submission, []values{w.textMark(1.255, nil)}),
		"problems.0.teacher_points", "Points can have at most two decimals.")
	assertOnlyMessage(t, w.grade(submission, []values{{"problem_id": foreign.ID, "teacher_points": 1, "teacher_note": nil}}),
		"problems.0.problem_id", "The problem is not in this assignment.")
	// Без нотатки в запиті збережена нотатка стерлась би — тому поле обовʼязкове.
	w.grade(submission, []values{{"problem_id": w.text.ID, "teacher_points": 2}}).AssertInvalid("problems.0.teacher_note")
	w.grade(submission, []values{w.textMark(1, nil), w.textMark(2, nil)}).AssertInvalid("problems.0.problem_id", "problems.1.problem_id")
	put(w.visit(w.teacher).From(reviewPath(submission)), subPath(submission, "/grade"), values{}).AssertInvalid("problems")
	// Розгорнута відповідь чекає балів викладача — без них оцінки немає.
	assertOnlyMessage(t, w.grade(submission, []values{}), "submission", "Give points for every problem that needs review.")

	if got := w.reload(submission).Status; got != models.SubmissionSubmitted {
		t.Fatalf("status = %s", got)
	}
	points, err := db.Table("answers").WhereEq("submission_id", submission.ID).WhereEq("problem_id", w.text.ID).
		Value[*string](w.client.Context(), "teacher_points")
	if err != nil || points != nil {
		t.Fatalf("teacher_points = %v (%v)", points, err)
	}
}

func TestOnlyHandedInWorkInAnActiveCourseCanBeGraded(t *testing.T) {
	w := newRevWorld(t)
	id := w.issue(nil)
	draft := w.attempt(w.classmate, id, 1)

	assertOnlyMessage(t, w.grade(draft, []values{w.textMark(6, nil)}), "submission", "Only handed-in work can be reviewed.")
	assertOnlyMessage(t, w.returnWork(draft, nil), "submission", "Only handed-in work can be reviewed.")

	submission := w.handIn(w.student, id, "0.75")
	w.archiveCourse()

	assertOnlyMessage(t, w.grade(submission, []values{w.textMark(6, nil)}), "submission",
		"The course is archived. Its work can no longer be reviewed.")
	w.review(w.teacher, submission).AssertOK().
		AssertProp("submission.grade_block", "The course is archived. Its work can no longer be reviewed.")
}

// ---- повернення --------------------------------------------------------------

func TestReturnKeepsTheAttemptAsHistoryAndOpensACopy(t *testing.T) {
	w := newRevWorld(t)
	id := w.issue(nil)
	first := w.attempt(w.student, id, 1)
	w.upload(w.student, first, w.text, webtest.File{Field: "file", Name: "хід.jpg", Content: jpegOf(t, 1)}).AssertCreated()
	submission := w.handIn(w.student, id, "0.5")

	w.returnWork(submission, values{"problems": []values{w.textMark(2, "Поясніть другий крок.")}}).
		AssertOK().AssertInertia("Reviews/Show").
		AssertFlash("toast", "Роботу повернуто на доопрацювання").
		AssertProp("submission.status", "returned").
		AssertProp("submission.score", 2).
		AssertProp("submission.return_block", "Only handed-in work can be reviewed.").
		AssertProp("submission.attempts.1.attempt", 2).
		AssertProp("submission.attempts.1.status", "in_progress")

	next := w.attempt(w.student, id, 2)
	if next.Status != models.SubmissionInProgress {
		t.Fatalf("next status = %s", next.Status)
	}
	assertAnswerValue(t, w.subWorld, next, w.number, `"0.5"`)
	assertAnswerValue(t, w.subWorld, next, w.text, `"x = 2, y = 3"`)
	copied := w.photoRows(next, w.text)
	original := w.photoRows(submission, w.text)
	if len(copied) != 1 || len(original) != 1 || copied[0].ID == original[0].ID || copied[0].Path == original[0].Path {
		t.Fatalf("photos: copy %v, original %v", copied, original)
	}
	if n := len(w.photoFiles()); n != 2 {
		t.Fatalf("photo files = %d, want 2", n)
	}
	teacherPoints, err := db.Table("answers").WhereEq("submission_id", next.ID).WhereEq("problem_id", w.text.ID).
		Value[*string](w.client.Context(), "teacher_points")
	if err != nil || teacherPoints != nil {
		t.Fatalf("copy teacher_points = %v (%v)", teacherPoints, err)
	}

	// Учень бачить нову спробу з тим, що сказав викладач.
	w.show(w.student, next).AssertOK().
		AssertProp("submission.attempt", 2).
		AssertProp("submission.accepts_work", true).
		AssertProp("submission.score", nil).
		AssertProp("submission.previous_attempt.score", 2).
		AssertProp("submission.problems.1.previous.points", 2).
		AssertProp("submission.problems.1.previous.teacher_note", "Поясніть другий крок.").
		AssertProp("submission.problems.1.answer.photos.0.file_name", "хід.jpg")

	// Стара спроба — лише історія: змінити її не можна.
	w.answer(w.student, submission, w.number, "3/4").AssertUnprocessable()

	// Виправив і здав — нова спроба оцінюється як звичайна.
	w.answer(w.student, next, w.number, "3/4").AssertNoContent()
	w.submit(w.student, next).AssertOK()
	w.grade(next, []values{w.textMark(6, nil)}).AssertOK().
		AssertProp("submission.score", 10).
		AssertProp("submission.grade_12", 12)
}

func TestReturnWithoutPointsForOpenProblemsHasNoMadeUpGrade(t *testing.T) {
	w := newRevWorld(t)
	id := w.issue(nil)
	submission := w.handIn(w.student, id, "0.75")

	// Розгорнуту задачу не оцінено — 0 за неї був би вигадкою.
	w.returnWork(submission, nil).AssertOK().
		AssertProp("submission.score", 4).
		AssertProp("submission.percent", nil).
		AssertProp("submission.grade_12", nil)

	next := w.attempt(w.student, id, 2)
	w.show(w.student, submission).AssertOK().
		AssertProp("submission.score", 4).
		AssertProp("submission.percent", nil).
		AssertProp("submission.grade_12", nil)
	w.show(w.student, next).AssertOK().
		AssertProp("submission.previous_attempt.percent", nil).
		AssertProp("submission.previous_attempt.grade_12", nil)
}

func TestReviewScreenWarnsWhenTheStudentAlreadySeesAnswers(t *testing.T) {
	w := newRevWorld(t)
	submission := w.handIn(w.student, w.issue(nil), "0.75")
	w.review(w.teacher, submission).AssertOK().AssertProp("submission.answers_seen", false)

	// Після оцінювання відповіді видно учню — повернути можна, але екран попереджає.
	w.grade(submission, []values{w.textMark(3, nil)}).AssertOK().
		AssertProp("submission.answers_seen", true).
		AssertProp("submission.return_block", nil)
}

func TestWorkOfAStudentWhoLeftCannotBeGradedOrCommented(t *testing.T) {
	w := newRevWorld(t)
	submission := w.handIn(w.student, w.issue(nil), "0.75")
	if _, err := db.Table("enrollments").WhereEq("course_id", w.course.ID).WhereEq("user_id", w.student.ID).
		Delete(w.client.Context()); err != nil {
		t.Fatal(err)
	}

	w.review(w.teacher, submission).AssertOK().
		AssertProp("submission.grade_block", "The student is no longer in the course.")
	assertOnlyMessage(t, w.grade(submission, []values{w.textMark(3, nil)}), "submission", "The student is no longer in the course.")
	w.comment(w.teacher, submission, values{"body": "Молодець."}).AssertUnprocessable().
		AssertJSONPath("errors.submission.0", "The student is no longer in the course.")
	if got := w.reload(submission).Status; got != models.SubmissionSubmitted {
		t.Fatalf("status = %s", got)
	}
}

func TestReturnNeedsAttemptsLeftAndAnOpenAssignment(t *testing.T) {
	w := newRevWorld(t)
	single := w.issue(func(a *models.Assignment) { a.AttemptsLimit = 1 })
	assertOnlyMessage(t, w.returnWork(w.handIn(w.student, single, "0.75"), nil), "submission",
		"No attempts left. The work cannot be returned.")

	open := w.issue(func(a *models.Assignment) { a.Title = "Друге" })
	first := w.handIn(w.student, open, "0.75")
	w.returnWork(first, nil).AssertOK()
	second := w.handIn(w.student, open, "0.75", 2)
	assertOnlyMessage(t, w.returnWork(second, nil), "submission", "No attempts left. The work cannot be returned.")

	closed := w.issue(func(a *models.Assignment) { a.Title = "Закрите" })
	done := w.handIn(w.classmate, closed, "0.75")
	w.setAssignmentStatus(closed, models.AssignmentClosed)
	assertOnlyMessage(t, w.returnWork(done, nil), "submission", "The assignment is closed. The work cannot be returned.")

	count, err := db.Table("submissions").WhereEq("assignment_id", closed.ID).WhereEq("student_id", w.classmate.ID).Count(w.client.Context())
	if err != nil || count != 1 {
		t.Fatalf("attempts = %d (%v)", count, err)
	}
}

func TestReturnedWorkIgnoresTheDeadlineAndIsNotLate(t *testing.T) {
	w := newRevWorld(t)
	id := w.issue(func(a *models.Assignment) {
		a.DueAt = new(w.client.Now().Add(time.Hour))
		a.ShowAnswersAfter = models.ShowAnswersAfterDue
	})
	first := w.handIn(w.student, id, "0.75")
	w.client.Travel(2 * time.Hour)

	// Після дедлайну без пізньої здачі — повернути можна, і здати теж.
	w.returnWork(first, nil).AssertOK()
	next := w.attempt(w.student, id, 2)

	// Поки нова спроба в роботі, правильних відповідей не видно навіть у старій.
	w.show(w.student, first).AssertOK().
		AssertProp("submission.answers_visible", false).
		AssertProp("submission.problems.0.correct_answer", nil)
	w.show(w.student, next).AssertOK().
		AssertProp("submission.is_missed", false).
		AssertProp("submission.accepts_work", true)

	w.submit(w.student, next).AssertOK().AssertProp("submission.is_late", false)

	// Здав — тепер обидві спроби показують відповіді.
	w.show(w.student, first).AssertOK().AssertProp("submission.answers_visible", true)
	w.show(w.student, next).AssertOK().AssertProp("submission.answers_visible", true)
}

func TestAssignmentCountsStudentsNotAttempts(t *testing.T) {
	w := newRevWorld(t)
	id := w.issue(nil)
	first := w.handIn(w.student, id, "0.75")
	w.returnWork(first, nil).AssertOK()
	w.handIn(w.student, id, "0.75", 2)

	as(w.client, w.teacher).Get(coursePath(w.course, "/assignments/"+itoa(id.ID))).AssertOK().
		AssertProp("assignment.submissions_count", 4).
		AssertProp("assignment.submitted_count", 1)
}

// ---- коментарі ---------------------------------------------------------------

func TestTeacherAndStudentTalkAcrossAttempts(t *testing.T) {
	w := newRevWorld(t)
	id := w.issue(nil)
	first := w.handIn(w.student, id, "0.75")

	w.comment(w.teacher, first, values{"body": "  Перевірте другий рядок.  ", "problem_id": w.text.ID}).
		AssertCreated().
		AssertJSONPath("body", "Перевірте другий рядок.").
		AssertJSONPath("problem_id", w.text.ID).
		AssertJSONPath("attempt", 1).
		AssertJSONPath("is_staff", true).
		AssertJSONPath("author.name", w.teacher.Name)

	w.returnWork(first, nil).AssertOK()
	next := w.attempt(w.student, id, 2)

	// Учень відповідає з нової спроби й бачить усю розмову.
	w.client.Travel(time.Second)
	w.comment(w.student, next, values{"body": "Виправив знак."}).
		AssertCreated().
		AssertJSONPath("is_staff", false).
		AssertJSONPath("problem_id", nil)

	thread := func(res *webtest.Response) [][3]any {
		comments := res.Prop[[]map[string]any]("comments")
		out := make([][3]any, len(comments))
		for i, c := range comments {
			out[i] = [3]any{c["body"], c["attempt"], c["is_staff"]}
		}
		return out
	}
	want := [][3]any{{"Перевірте другий рядок.", float64(1), true}, {"Виправив знак.", float64(2), false}}
	if got := thread(w.show(w.student, next).AssertOK()); !slices.Equal(got, want) {
		t.Fatalf("student thread = %v", got)
	}
	if got := thread(w.review(w.teacher, first).AssertOK()); !slices.Equal(got, want) {
		t.Fatalf("teacher thread = %v", got)
	}
}

func TestCommentsArePrivateAndValidated(t *testing.T) {
	w := newRevWorld(t)
	submission := w.handIn(w.student, w.issue(nil), "0.75")
	foreign := w.problem(models.AnswerNumber, `{"value":"1","tolerance":0}`)

	w.comment(w.classmate, submission, values{"body": "Підглядаю"}).AssertForbidden()
	w.comment(w.student, submission, values{"body": ""}).AssertUnprocessable().AssertJSONPath("errors.body.0", "The body field is required.")
	w.comment(w.student, submission, values{"body": strings.Repeat("а", 2001)}).AssertUnprocessable()
	w.comment(w.student, submission, values{"body": "Питання", "problem_id": foreign.ID}).AssertUnprocessable().
		AssertJSONPath("errors.problem_id.0", "The problem is not in this assignment.")

	w.archiveCourse()
	w.comment(w.teacher, submission, values{"body": "Пізно"}).AssertUnprocessable().
		AssertJSONPath("errors.submission.0", "The course is archived. Comments are closed.")

	w.client.AssertDatabaseCount("comments", 0)
	// Однокласник не бачить чужої розмови навіть як prop.
	w.show(w.classmate, submission).AssertForbidden()
}

func TestCommentsAreThrottled(t *testing.T) {
	w := newRevWorld(t)
	submission := w.handIn(w.student, w.issue(nil), "0.75")

	for range 20 {
		w.comment(w.student, submission, values{"body": "Питання"}).AssertCreated()
	}
	w.comment(w.student, submission, values{"body": "Ще одне"}).AssertTooManyRequests()
	w.client.AssertDatabaseCount("comments", 20)
}

// ---- головна викладача ---------------------------------------------------------

func TestTeachingOverviewCountsWaitingWorkDeadlinesAndOverdueStudents(t *testing.T) {
	w := newRevWorld(t)
	now := w.client.Now()
	soon := w.issue(func(a *models.Assignment) { a.Title = "Скоро"; a.DueAt = new(now.Add(48 * time.Hour)) })
	w.issue(func(a *models.Assignment) { a.Title = "Не скоро"; a.DueAt = new(now.Add(20 * 24 * time.Hour)) })
	past := w.issue(func(a *models.Assignment) { a.Title = "Минуле"; a.DueAt = new(now.Add(time.Hour)) })
	w.handIn(w.student, soon, "0.75")
	w.handIn(w.other, soon, "0.75")
	w.handIn(w.student, past, "0.75")
	w.client.Travel(2 * time.Hour)

	res := w.todo(w.teacher).
		AssertProp("teaching.pending_review", 3).
		AssertProp("teaching.courses.0.pending_review", 3).
		AssertProp("teaching.courses.0.title", "Алгебра 8 клас").
		AssertProp("teaching.courses.0.subject", "algebra").
		AssertProp("teaching.upcoming.0.title", "Скоро").
		AssertProp("teaching.upcoming.0.recipients_count", 4).
		AssertProp("teaching.upcoming.0.handed_in_count", 2).
		AssertProp("teaching.upcoming.0.course.title", "Алгебра 8 клас").
		AssertPropCount("teaching.upcoming", 1).
		AssertProp("teaching.overdue_count", 3)
	overdue := res.Prop[[]map[string]any]("teaching.overdue")
	students := make([]int64, len(overdue))
	for i, row := range overdue {
		students[i] = int64(row["student"].(map[string]any)["id"].(float64))
	}
	slices.Sort(students)
	assertIDs(t, students, sortedIDs(w.classmate.ID, w.other.ID, w.individual.ID)...)
	res.AssertProp("teaching.overdue.0.assignment.title", "Минуле").
		AssertProp("teaching.overdue.0.assignment.allow_late", false)

	// Обмежений асистент — лише своя група.
	assistant := assistantIn(t, w.client, w.course, w.group)
	w.todo(assistant).
		AssertProp("teaching.pending_review", 2).
		AssertProp("teaching.overdue_count", 1).
		AssertProp("teaching.overdue.0.student.id", w.classmate.ID)

	// Учневі тут нічого не видно.
	w.todo(w.student).
		AssertProp("teaching.pending_review", 0).
		AssertPropCount("teaching.courses", 0).
		AssertPropCount("teaching.upcoming", 0).
		AssertPropCount("teaching.overdue", 0).
		AssertProp("teaching.overdue_count", 0)
}

// ---- допоміжне ---------------------------------------------------------------

func (w *revWorld) archiveCourse() {
	w.t.Helper()
	if _, err := db.Table("courses").WhereEq("id", w.course.ID).Update(w.client.Context(), db.Values{"status": models.CourseArchived}); err != nil {
		w.t.Fatal(err)
	}
}

func sortedIDs(ids ...int64) []int64 {
	slices.Sort(ids)
	return ids
}
