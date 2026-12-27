package feature_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/mailtest"
	"go.laravel.com/webtest"

	"app/access"
	"app/actions/notify"
	"app/actions/openreviews"
	"app/mails"
	"app/models"
)

// Світ G17: світ перевірки (викладач, «Алгебра 8 клас», чотири учні), курс позначено
// відкритим; волонтер — сторонній підтверджений викладач, що погодився перевіряти.
type freeWorld struct {
	*revWorld
	admin     models.User
	volunteer models.User
}

func newFreeWorld(t *testing.T) *freeWorld {
	w := &freeWorld{revWorld: newRevWorld(t)}
	w.admin = userWithRole(t, w.client, access.Admin)
	w.volunteer = w.reviewer()
	w.setOpen(w.course, true)

	return w
}

func (w *freeWorld) reviewer() models.User {
	return userWithRole(w.t, w.client, access.Teacher, func(u *models.User) { u.ReviewsOpenCourses = true })
}

func (w *freeWorld) setOpen(course models.Course, open bool) {
	w.t.Helper()
	if _, err := db.Table("courses").WhereEq("id", course.ID).Update(w.client.Context(), db.Values{"is_open": open}); err != nil {
		w.t.Fatal(err)
	}
}

func (w *freeWorld) settings(enabled bool, limit int) *webtest.Response {
	return put(as(w.client, w.admin).From("/admin/free-learning"), "/admin/free-learning", values{"enabled": enabled, "limit": limit})
}

func claimPath(submission models.Submission) string {
	return fmt.Sprintf("/open-reviews/%d/claim", submission.ID)
}

func (w *freeWorld) claim(user models.User, submission models.Submission) *webtest.Response {
	return post(w.visit(user).From("/open-reviews"), claimPath(submission), nil)
}

func (w *freeWorld) release(user models.User, submission models.Submission) *webtest.Response {
	return w.visit(user).From("/open-reviews").Delete(claimPath(submission))
}

func (w *freeWorld) queueOf(user models.User) *webtest.Response {
	return w.visit(user).Get("/open-reviews")
}

func firstError(res *webtest.Response, field string) string {
	if got := fieldErrors(res)[field]; len(got) > 0 {
		return got[0]
	}

	return ""
}

func TestFreePageListsOpenCoursesAndFollowsTheSwitch(t *testing.T) {
	w := newFreeWorld(t)
	closed := courseOf(t, w.client, w.teacher, "Геометрія 7 клас")
	archived := courseOf(t, w.client, w.teacher, "Архівний курс")
	w.setOpen(archived, true)
	if _, err := db.Table("courses").WhereEq("id", archived.ID).Update(w.client.Context(), db.Values{"status": models.CourseArchived}); err != nil {
		t.Fatal(err)
	}

	// Гість бачить сторінку й лише відкриті активні курси.
	res := w.client.NewBrowser().Get("/school").AssertOK().AssertInertia("Free/Show").
		AssertProp("viewer", "guest").
		AssertProp("limit", 4).
		AssertProp("usage", nil).
		AssertPropCount("courses", 1).
		AssertProp("courses.0.id", w.course.ID).
		AssertProp("courses.0.joined", false).
		AssertProp("free_learning", true)
	if strings.Contains(res.Body, closed.Title) || strings.Contains(res.Body, w.teacher.Email) {
		t.Fatal("сторінка показує закритий курс або пошту викладача")
	}
	if sitemap := w.client.NewBrowser().Get("/sitemap.xml").AssertOK().Body; !strings.Contains(sitemap, "/school</loc>") {
		t.Fatalf("у карті сайту немає /school:\n%s", sitemap)
	}

	// Учень курсу бачить лічильник і позначку «в курсі»; викладач — що вступає учень.
	as(w.client, w.student).Get("/school").AssertOK().
		AssertProp("viewer", "student").
		AssertProp("usage.used", 0).
		AssertProp("usage.limit", 4).
		AssertProp("courses.0.joined", true)
	as(w.client, w.teacher).Get("/school").AssertOK().AssertProp("viewer", "other").AssertProp("usage", nil)

	// Стара адреса веде на нову.
	w.client.NewBrowser().WithoutRedirects().Get("/free").AssertRedirect("/school")

	// Розділ вимкнено: сторінки немає, вступити не можна, у карті сайту — теж.
	w.settings(false, 4).AssertOK()
	w.client.NewBrowser().Get("/school").AssertNotFound()
	newcomer := userWithRole(t, w.client, access.Student)
	post(as(w.client, newcomer), fmt.Sprintf("/school/courses/%d/enrollments", w.course.ID), nil).AssertNotFound()
	if sitemap := w.client.NewBrowser().Get("/sitemap.xml").AssertOK().Body; strings.Contains(sitemap, "/school</loc>") {
		t.Fatal("вимкнений розділ лишився в карті сайту")
	}
	as(w.client, w.student).Get("/dashboard").AssertOK().AssertProp("free_learning", false)
}

func TestStudentJoinsOnlyAnOpenCourseAndNeedsAVerifiedEmail(t *testing.T) {
	w := newFreeWorld(t)
	closed := courseOf(t, w.client, w.teacher, "Геометрія 7 клас")
	join := func(user models.User, course models.Course) *webtest.Response {
		return post(as(w.client, user).From("/school"), fmt.Sprintf("/school/courses/%d/enrollments", course.ID), nil)
	}

	// Без коду — лише у відкритий курс.
	newcomer := userWithRole(t, w.client, access.Student)
	join(newcomer, closed).AssertNotFound()
	w.client.AssertDatabaseMissing("enrollments", db.Values{"user_id": newcomer.ID})

	res := join(newcomer, w.course).AssertOK().AssertInertia("Courses/Show").
		AssertProp("course.is_open", true).
		AssertProp("freeUsage.used", 0).
		AssertProp("freeUsage.limit", 4)
	assertFlash(t, w.client, res, "toast", "Ви в курсі «"+w.course.Title+"»")
	w.client.AssertDatabaseHas("enrollments", db.Values{"user_id": newcomer.ID, "course_id": w.course.ID, "role": "student", "study_group_id": nil})

	if got := firstError(join(newcomer, w.course), "course"); got != "You are already in this course." {
		t.Fatalf("повторний вступ: %q", got)
	}

	// Непідтверджена пошта, викладач і гість не вступають.
	unverified := userWithRole(t, w.client, access.Student, func(u *models.User) { u.EmailVerifiedAt = nil })
	if got := firstError(join(unverified, w.course), "course"); got != "Confirm your email to join a free course." {
		t.Fatalf("непідтверджена пошта: %q", got)
	}
	as(w.client, unverified).Get("/school").AssertOK().AssertProp("viewer", "unverified")
	outsider := userWithRole(t, w.client, access.Teacher)
	if got := firstError(join(outsider, w.course), "course"); got != "Only student accounts can join a course." {
		t.Fatalf("викладач: %q", got)
	}
	w.client.NewBrowser().PostBody(fmt.Sprintf("/school/courses/%d/enrollments", w.course.ID), "application/json", []byte("{}")).AssertRedirect("/login")
	w.client.AssertDatabaseMissing("enrollments", db.Values{"user_id": unverified.ID})
	w.client.AssertDatabaseMissing("enrollments", db.Values{"user_id": outsider.ID})

	// Учень звичайного курсу лічильника не бачить.
	regular := studentIn(t, w.client, closed, nil)
	as(w.client, regular).Get(coursePath(closed)).AssertOK().AssertProp("course.is_open", false).AssertProp("freeUsage", nil)
}

func TestManualChecksAreLimitedPerMonthAndTheRestIsAutoGraded(t *testing.T) {
	w := newFreeWorld(t)
	w.settings(true, 1).AssertOK()
	first, second := w.issue(nil), w.issue(nil)

	// Перша робота місяця йде на ручну перевірку.
	one := w.handIn(w.student, first, "3/4")
	if one.Status != models.SubmissionSubmitted || one.FreeReview == nil || *one.FreeReview != models.FreeReviewCounted {
		t.Fatalf("перша: status=%s free_review=%v", one.Status, one.FreeReview)
	}
	w.show(w.student, one).AssertOK().AssertProp("submission.free_review", "counted")
	as(w.client, w.student).Get("/school").AssertProp("usage.used", 1).AssertProp("usage.limit", 1)

	// Друга — понад ліміт: оцінка одразу, лише за задачу з автоперевіркою (4 з 4).
	two := w.handIn(w.student, second, "3/4")
	if two.Status != models.SubmissionGraded || two.FreeReview == nil || *two.FreeReview != models.FreeReviewSkippedLimit {
		t.Fatalf("друга: status=%s free_review=%v", two.Status, two.FreeReview)
	}
	w.show(w.student, two).AssertOK().
		AssertProp("submission.free_review", "skipped_limit").
		AssertProp("submission.score", 4).
		AssertProp("submission.max_score", 4).
		AssertProp("submission.grade_12", 12)
	// Ліміт — на учня: однокласник свою першу роботу здає на перевірку.
	if other := w.handIn(w.classmate, second, "1"); other.Status != models.SubmissionSubmitted {
		t.Fatalf("однокласник: status=%s", other.Status)
	}

	// Робота лише з розгорнутою відповіддю понад ліміт не здається: оцінювати нічого.
	manual := w.subWorld.issue(nil, subItem{w.text, 5})
	only := w.submissionOf(manual, w.student)
	w.answer(w.student, only, w.text, "Розвʼязок").AssertNoContent()
	got := firstError(w.submit(w.student, only), "submission")
	if !strings.HasPrefix(got, "The monthly limit of teacher-checked works is used up.") {
		t.Fatalf("лише ручні задачі: %q", got)
	}
	if status := w.reload(only).Status; status == models.SubmissionSubmitted || status == models.SubmissionGraded {
		t.Fatalf("роботу прийнято: %s", status)
	}

	// Наступного місяця ліміт новий: ту саму роботу тепер приймають на перевірку.
	w.client.TravelTo(w.client.Now().AddDate(0, 1, 3))
	as(w.client, w.student).Get("/school").AssertProp("usage.used", 0)
	w.submit(w.student, w.reload(only)).AssertOK().
		AssertProp("submission.status", "submitted").
		AssertProp("submission.free_review", "counted")
	as(w.client, w.student).Get("/school").AssertProp("usage.used", 1)
}

func TestLateWorkInAnOpenCourseIsNotCheckedByAPerson(t *testing.T) {
	w := newFreeWorld(t)
	late := w.issue(func(a *models.Assignment) {
		a.DueAt = new(w.client.Now().Add(-time.Hour))
		a.AllowLate = true
	})

	submission := w.handIn(w.student, late, "3/4")
	if submission.Status != models.SubmissionGraded || !submission.IsLate || *submission.FreeReview != models.FreeReviewSkippedLate {
		t.Fatalf("status=%s late=%v free_review=%v", submission.Status, submission.IsLate, submission.FreeReview)
	}
	w.show(w.student, submission).AssertProp("submission.max_score", 4).AssertProp("submission.free_review", "skipped_late")
	// Ліміт не витрачено, у черзі роботи немає.
	as(w.client, w.student).Get("/school").AssertProp("usage.used", 0)
	w.queueOf(w.volunteer).AssertOK().AssertPropCount("items", 0)

	// У звичайному курсі пізня робота, як і раніше, чекає викладача.
	w.setOpen(w.course, false)
	regular := w.handIn(w.classmate, late, "3/4")
	if regular.Status != models.SubmissionSubmitted || regular.FreeReview != nil {
		t.Fatalf("звичайний курс: status=%s free_review=%v", regular.Status, regular.FreeReview)
	}
}

func TestQueueIsOnlyForTeachersWhoOptedIn(t *testing.T) {
	w := newFreeWorld(t)
	submission := w.handIn(w.student, w.issue(nil), "3/4")
	silent := userWithRole(t, w.client, access.Teacher)
	blocked := userWithRole(t, w.client, access.Teacher, func(u *models.User) {
		u.ReviewsOpenCourses = true
		u.IsActive = false
	})
	pretender := userWithRole(t, w.client, access.Student, func(u *models.User) { u.ReviewsOpenCourses = true })

	for name, user := range map[string]models.User{"без згоди": silent, "учень": w.classmate, "учень із прапорцем": pretender} {
		w.queueOf(user).AssertForbidden()
		w.claim(user, submission).AssertForbidden()
		w.review(user, submission).AssertForbidden()
		if w.reload(submission).ClaimedBy != nil {
			t.Fatalf("%s узяв роботу", name)
		}
	}
	_ = blocked

	// Згоду вмикає сам викладач у профілі; учень — не може.
	as(w.client, silent).Get("/profile").AssertOK().AssertProp("openReviews", false).AssertProp("open_reviews", false)
	as(w.client, w.student).Get("/profile").AssertOK().AssertProp("openReviews", nil)
	put(as(w.client, w.student), "/profile/open-reviews", values{"enabled": true}).AssertForbidden()
	put(as(w.client, silent).From("/profile"), "/profile/open-reviews", values{}).AssertInvalid("enabled")
	res := put(as(w.client, silent).From("/profile"), "/profile/open-reviews", values{"enabled": true}).AssertOK()
	assertFlash(t, w.client, res, "toast", "Тепер вам доступна черга відкритих курсів")
	silent = w.client.Find[models.User](silent.ID)
	as(w.client, silent).Get("/profile").AssertOK().AssertProp("openReviews", true).AssertProp("open_reviews", true)
	w.queueOf(silent).AssertOK().AssertInertia("OpenReviews/Index").AssertPropCount("items", 1)

	// Вимкнув згоду — узята робота повертається в чергу, доступу до неї немає.
	w.claim(silent, submission).AssertOK().AssertInertia("Reviews/Show")
	put(as(w.client, silent).From("/profile"), "/profile/open-reviews", values{"enabled": false}).AssertOK()
	silent = w.client.Find[models.User](silent.ID)
	if w.reload(submission).ClaimedBy != nil {
		t.Fatal("робота лишилась за тим, хто більше не перевіряє")
	}
	w.review(silent, submission).AssertForbidden()
	w.queueOf(silent).AssertForbidden()
}

func TestReviewerSeesOnlyTheFirstNameAndNothingElseOfTheCourse(t *testing.T) {
	w := newFreeWorld(t)
	student := userWithRole(t, w.client, access.Student, func(u *models.User) {
		u.Name = "Олена Таємниченко"
		u.Email = "olena.secret@example.test"
	})
	studentIn(t, w.client, w.course, &w.group, student)
	assignment := w.issue(nil)
	create(t, w.client, &models.Submission{AssignmentID: assignment.ID, StudentID: student.ID, Status: models.SubmissionAssigned, Attempt: 1})
	submission := w.handIn(student, assignment, "3/4")
	w.comment(student, submission, values{"body": "Перевірте, будь ласка"}).AssertCreated()
	w.handIn(w.other, assignment, "1")

	leaks := func(where, body string) {
		t.Helper()
		for _, secret := range []string{"Таємниченко", student.Email, w.group.Name, w.other.Name, w.other.Email} {
			if strings.Contains(body, secret) {
				t.Fatalf("%s видає %q", where, secret)
			}
		}
	}

	// У черзі — лише імʼя.
	res := w.queueOf(w.volunteer).AssertOK().
		AssertPropCount("items", 2).
		AssertProp("items.0.id", submission.ID).
		AssertProp("items.0.student", "Олена").
		AssertProp("items.0.mine", false).
		AssertProp("items.0.unchecked_count", 1).
		AssertProp("maxClaims", 3)
	leaks("черга", res.Body)

	// Невзяту роботу відкрити не можна; узяту — можна, без прізвища, групи й черги курсу.
	w.review(w.volunteer, submission).AssertForbidden()
	res = w.claim(w.volunteer, submission).AssertOK().AssertInertia("Reviews/Show").
		AssertProp("openReview", true).
		AssertProp("submission.student.name", "Олена").
		AssertProp("submission.student.group", nil).
		AssertProp("comments.0.author.name", "Олена").
		AssertPropCount("queue", 0)
	leaks("екран перевірки", res.Body)
	w.queueOf(w.volunteer).AssertProp("items.0.mine", true).AssertProp("items.0.id", submission.ID)

	// Решта курсу для перевіряльника закрита.
	other := w.attempt(w.other, assignment, 1)
	w.review(w.volunteer, other).AssertForbidden()
	w.grade(other, []values{w.textMark(3, nil)}, w.volunteer).AssertForbidden()
	w.queue(w.volunteer).AssertForbidden()
	w.visit(w.volunteer).Get(coursePath(w.course)).AssertForbidden()
	w.visit(w.volunteer).Get(coursePath(w.course, "/gradebook")).AssertForbidden()
	w.visit(w.volunteer).Get(subPath(submission)).AssertForbidden()

	// Викладач курсу, як і раніше, бачить повне імʼя й чергу курсу.
	w.review(w.teacher, submission).AssertOK().
		AssertProp("openReview", false).
		AssertProp("submission.student.name", "Олена Таємниченко")
}

func TestOneReviewerHoldsAWorkAndAtMostThreeAtOnce(t *testing.T) {
	w := newFreeWorld(t)
	assignment := w.issue(nil)
	works := []models.Submission{}
	for _, student := range w.students() {
		works = append(works, w.handIn(student, assignment, "3/4"))
	}
	rival := w.reviewer()

	// Узяту роботу другий не бере й не бачить у черзі.
	w.claim(w.volunteer, works[0]).AssertOK()
	if got := firstError(w.claim(rival, works[0]), "submission"); got != "Someone has already taken this work." {
		t.Fatalf("друга заявка: %q", got)
	}
	w.review(rival, works[0]).AssertForbidden()
	w.queueOf(rival).AssertPropCount("items", 3)
	w.claim(w.volunteer, works[0]).AssertOK() // повторне «Узяти» своєї — без помилки

	// Не більше трьох одночасно.
	w.claim(w.volunteer, works[1]).AssertOK()
	w.claim(w.volunteer, works[2]).AssertOK()
	if got := firstError(w.claim(w.volunteer, works[3]), "submission"); got != "You already hold 3 works. Check or release one of them first." {
		t.Fatalf("четверта робота: %q", got)
	}

	// Повернути можна лише свою; після цього її бере інший.
	if got := firstError(w.release(rival, works[1]), "submission"); got != "This work is no longer waiting for a check." {
		t.Fatalf("чуже повернення: %q", got)
	}
	res := w.release(w.volunteer, works[1]).AssertOK().AssertInertia("OpenReviews/Index")
	assertFlash(t, w.client, res, "toast", "Роботу повернуто в чергу")
	w.review(w.volunteer, works[1]).AssertForbidden()
	w.claim(rival, works[1]).AssertOK()

	// Оцінена робота звільняє місце й лишається доступною тому, хто її перевірив.
	w.grade(works[0], []values{w.textMark(6, "Чудово")}, w.volunteer).AssertOK().
		AssertProp("submission.status", "graded").
		AssertProp("submission.grade_12", 12)
	if got := w.reload(works[0]).GradedBy; got == nil || *got != w.volunteer.ID {
		t.Fatalf("graded_by = %v", got)
	}
	w.claim(w.volunteer, works[3]).AssertOK()
	w.review(w.volunteer, works[0]).AssertOK()
	w.claim(rival, works[0]).AssertNotFound() // перевірена робота вже не в черзі

	// Чужої або своєї власної роботи, як і роботи звичайного курсу, у черзі немає.
	w.claim(rival, models.Submission{ID: 999999}).AssertNotFound()
	// Курс закрили: прийняті на перевірку роботи з черги не зникають.
	w.setOpen(w.course, false)
	w.queueOf(rival).AssertPropCount("items", 1).AssertProp("items.0.id", works[1].ID)
	w.review(rival, works[1]).AssertOK()
	w.release(rival, works[1]).AssertOK()
	w.queueOf(rival).AssertPropCount("items", 1).AssertProp("items.0.mine", false)
}

func TestClaimExpiresAfterFortyEightHours(t *testing.T) {
	w := newFreeWorld(t)
	submission := w.handIn(w.student, w.issue(nil), "3/4")
	rival := w.reviewer()
	w.claim(w.volunteer, submission).AssertOK()

	w.client.TravelTo(w.client.Now().Add(47 * time.Hour))
	w.review(w.volunteer, submission).AssertOK()
	if released, err := openreviews.ReleaseExpired(w.client.Context()); err != nil || released != 0 {
		t.Fatalf("released = %d, %v", released, err)
	}

	w.client.TravelTo(w.client.Now().Add(2 * time.Hour))
	w.review(w.volunteer, submission).AssertForbidden()
	w.grade(submission, []values{w.textMark(6, nil)}, w.volunteer).AssertForbidden()
	w.queueOf(rival).AssertPropCount("items", 1).AssertProp("items.0.mine", false)
	if released, err := openreviews.ReleaseExpired(w.client.Context()); err != nil || released != 1 {
		t.Fatalf("released = %d, %v", released, err)
	}
	w.claim(rival, submission).AssertOK()
	w.review(w.volunteer, submission).AssertForbidden()
}

func TestReviewerTalksOnlyWithTheStudentWhoseWorkTheyTook(t *testing.T) {
	w := newFreeWorld(t)
	assignment := w.issue(nil)
	submission := w.handIn(w.student, assignment, "3/4")
	w.handIn(w.classmate, assignment, "3/4")
	for _, student := range []models.User{w.student, w.classmate} {
		post(as(w.client, student), "/messages", values{"course_id": w.course.ID}).AssertOK()
	}
	conversationOf := func(student models.User) string {
		id, err := db.Table("conversations").WhereEq("course_id", w.course.ID).WhereEq("student_id", student.ID).Value[int64](w.client.Context(), "id")
		if err != nil {
			t.Fatal(err)
		}

		return fmt.Sprintf("/messages/%d", id)
	}
	for _, student := range []models.User{w.student, w.classmate} {
		path := conversationOf(student)
		post(as(w.client, student).From(path), path+"/messages", values{"body": "Не розумію другу задачу"}).AssertOK()
	}

	// Поки роботи не взято — розмов немає.
	as(w.client, w.volunteer).Get("/messages").AssertOK().AssertPropCount("conversations", 0)
	as(w.client, w.volunteer).Get(conversationOf(w.student)).AssertNotFound()

	// Узяв роботу — бачить розмову цього учня, але учня — лише на імʼя.
	w.claim(w.volunteer, submission).AssertOK()
	first := openreviews.FirstName(w.student.Name)
	list := as(w.client, w.volunteer).Get("/messages").AssertOK().
		AssertPropCount("conversations", 1).
		AssertProp("conversations.0.with", first)
	thread := as(w.client, w.volunteer).Get(conversationOf(w.student)).AssertOK().
		AssertProp("active.conversation.with", first).
		AssertProp("active.messages.0.author.name", first)
	for _, body := range []string{list.Body, thread.Body} {
		if strings.Contains(body, w.student.Name) || strings.Contains(body, w.student.Email) {
			t.Fatal("розмова видає перевіряльнику повне імʼя чи пошту учня")
		}
	}
	as(w.client, w.teacher).Get(conversationOf(w.student)).AssertOK().AssertProp("active.conversation.with", w.student.Name)
	post(as(w.client, w.volunteer).From(conversationOf(w.student)), conversationOf(w.student)+"/messages", values{"body": "Гляньте на третю дію"}).AssertOK()
	as(w.client, w.volunteer).Get(conversationOf(w.classmate)).AssertNotFound()

	// Повернув роботу в чергу — розмова знову закрита.
	w.release(w.volunteer, submission).AssertOK()
	as(w.client, w.volunteer).Get(conversationOf(w.student)).AssertNotFound()
	as(w.client, w.volunteer).Get("/messages").AssertOK().AssertPropCount("conversations", 0)
}

func TestAdminManagesFreeLearning(t *testing.T) {
	w := newFreeWorld(t)
	w.handIn(w.student, w.issue(nil), "3/4")

	as(w.client, w.teacher).Get("/admin/free-learning").AssertForbidden()
	put(as(w.client, w.teacher), "/admin/free-learning", values{"enabled": true, "limit": 2}).AssertForbidden()
	put(as(w.client, w.teacher), fmt.Sprintf("/admin/courses/%d/open", w.course.ID), values{"is_open": false}).AssertForbidden()

	as(w.client, w.admin).Get("/admin/free-learning").AssertOK().AssertInertia("Admin/FreeLearning/Edit").
		AssertProp("settings.enabled", true).
		AssertProp("settings.limit", 4).
		AssertProp("settings.max_limit", 30).
		AssertPropCount("courses", 1).
		AssertProp("waiting", 1).
		AssertProp("reviewers", 1)

	w.settings(true, 31).AssertInvalid("limit")
	w.settings(true, -1).AssertInvalid("limit")
	res := w.settings(true, 0).AssertOK().AssertProp("settings.limit", 0)
	assertFlash(t, w.client, res, "toast", "Збережено")

	// Нуль — лише автоперевірка: робота оцінюється одразу.
	if got := w.handIn(w.classmate, w.issue(nil), "3/4"); got.Status != models.SubmissionGraded || *got.FreeReview != models.FreeReviewSkippedLimit {
		t.Fatalf("ліміт 0: status=%s free_review=%v", got.Status, got.FreeReview)
	}

	// Позначку «Відкритий курс» ставить лише адміністратор.
	edit := fmt.Sprintf("/admin/courses/%d/edit", w.course.ID)
	as(w.client, w.admin).Get(edit).AssertOK().AssertProp("course.is_open", true).AssertProp("admin.can.open", true)
	open := fmt.Sprintf("/admin/courses/%d/open", w.course.ID)
	put(as(w.client, w.admin).From(edit), open, values{}).AssertInvalid("is_open")
	res = put(as(w.client, w.admin).From(edit), open, values{"is_open": false}).AssertOK().AssertProp("course.is_open", false)
	assertFlash(t, w.client, res, "toast", "Курс більше не відкритий")
	w.client.NewBrowser().Get("/school").AssertOK().AssertPropCount("courses", 0)
	put(as(w.client, w.admin), "/admin/courses/999999/open", values{"is_open": true}).AssertNotFound()

	// Звичайна форма курсу позначки не чіпає: викладач курсу сам відкрити його не може.
	put(as(w.client, w.teacher), coursePath(w.course), values{"title": w.course.Title, "subject": "algebra", "is_open": true})
	w.client.AssertDatabaseHas("courses", db.Values{"id": w.course.ID, "is_open": false})
}

func TestReviewersGetADailyDigestOnlyWhenTheQueueIsNotEmpty(t *testing.T) {
	w := newFreeWorld(t)
	emails := mailtest.New(w.client)
	silent := userWithRole(t, w.client, access.Teacher)

	if sent, err := notify.OpenReviewDigest(w.client.Context()); err != nil || sent != 0 {
		t.Fatalf("порожня черга: %d, %v", sent, err)
	}

	submission := w.handIn(w.student, w.issue(nil), "3/4")
	if sent, err := notify.OpenReviewDigest(w.client.Context()); err != nil || sent != 1 {
		t.Fatalf("листів = %d, %v", sent, err)
	}
	letters := mailsTo[mails.OpenReviewQueue](emails, w.volunteer)
	if len(letters) != 1 || letters[0].Count != 1 {
		t.Fatalf("лист перевіряльнику: %+v", letters)
	}
	if got := mailsTo[mails.OpenReviewQueue](emails, silent); len(got) != 0 {
		t.Fatal("лист отримав той, хто не погоджувався перевіряти")
	}

	// Узяту роботу в зведенні не рахуємо.
	w.claim(w.volunteer, submission).AssertOK()
	if sent, err := notify.OpenReviewDigest(w.client.Context()); err != nil || sent != 0 {
		t.Fatalf("узята робота: %d, %v", sent, err)
	}
}

func TestMonthStartsAtKyivMidnight(t *testing.T) {
	w := newFreeWorld(t)
	w.settings(true, 1).AssertOK()
	first, second := w.issue(nil), w.issue(nil)

	// 1 лютого, 00:30 за Києвом — у базі це ще 31 січня, 22:30 UTC.
	w.client.TravelTo(time.Date(2027, time.January, 31, 22, 30, 0, 0, time.UTC))
	if got := w.handIn(w.student, first, "3/4"); got.FreeReview == nil || *got.FreeReview != models.FreeReviewCounted {
		t.Fatalf("перша робота місяця: %v", got.FreeReview)
	}
	as(w.client, w.student).Get("/school").AssertProp("usage.used", 1)
	if got := w.handIn(w.student, second, "3/4"); got.FreeReview == nil || *got.FreeReview != models.FreeReviewSkippedLimit {
		t.Fatalf("друга робота тієї ж ночі: %v", got.FreeReview)
	}
}

func TestReworkSpendsTheLimitOnlyWhenTheFirstAttemptDidNot(t *testing.T) {
	w := newFreeWorld(t)
	w.settings(true, 1).AssertOK()
	paid, skipped := w.issue(nil), w.issue(nil)
	one := w.handIn(w.student, paid, "3/4")
	two := w.handIn(w.student, skipped, "3/4")
	if two.Status != models.SubmissionGraded {
		t.Fatalf("друга робота: %s", two.Status)
	}

	// Доопрацювання прийнятої роботи ліміт удруге не витрачає.
	w.returnWork(one, values{"problems": []values{w.textMark(2, "Допишіть перевірку")}}).AssertOK()
	again := w.handIn(w.student, paid, "3/4", 2)
	if again.Status != models.SubmissionSubmitted || again.FreeReview == nil || *again.FreeReview != models.FreeReviewCounted {
		t.Fatalf("доопрацювання: status=%s free_review=%v", again.Status, again.FreeReview)
	}
	as(w.client, w.student).Get("/school").AssertProp("usage.used", 1)
	w.queueOf(w.volunteer).AssertPropCount("items", 1).AssertProp("items.0.id", again.ID)

	// Повернення роботи, яку людина не перевіряла, ліміт не обходить.
	w.returnWork(two, nil).AssertOK()
	retry := w.handIn(w.student, skipped, "3/4", 2)
	if retry.Status != models.SubmissionGraded || retry.FreeReview == nil || *retry.FreeReview != models.FreeReviewSkippedLimit {
		t.Fatalf("доопрацювання понад ліміт: status=%s free_review=%v", retry.Status, retry.FreeReview)
	}
}

func TestClaimEndsWhenTheCourseTeacherChecksTheWorkOrTheRoleIsGone(t *testing.T) {
	w := newFreeWorld(t)
	emails := mailtest.New(w.client)
	assignment := w.issue(nil)
	taken := w.handIn(w.student, assignment, "3/4")
	kept := w.handIn(w.classmate, assignment, "3/4")
	paths := map[int64]string{}
	for _, student := range []models.User{w.student, w.classmate} {
		post(as(w.client, student), "/messages", values{"course_id": w.course.ID}).AssertOK()
		id, err := db.Table("conversations").WhereEq("student_id", student.ID).Value[int64](w.client.Context(), "id")
		if err != nil {
			t.Fatal(err)
		}
		paths[student.ID] = fmt.Sprintf("/messages/%d", id)
		post(as(w.client, student).From(paths[student.ID]), paths[student.ID]+"/messages", values{"body": "Питання"}).AssertOK()
	}
	w.claim(w.volunteer, taken).AssertOK()
	w.claim(w.volunteer, kept).AssertOK()

	// Відповідь учня в коментарях доходить до перевіряльника — з імʼям без прізвища.
	w.comment(w.student, taken, values{"body": "А чому тут мінус?"}).AssertCreated()
	letters := mailsTo[mails.CommentAdded](emails, w.volunteer)
	if len(letters) != 1 || letters[0].Author != openreviews.FirstName(w.student.Name) {
		t.Fatalf("лист перевіряльнику: %+v", letters)
	}

	// Викладач курсу оцінив узяту роботу сам — закріплення знято разом із доступом.
	w.grade(taken, []values{w.textMark(6, nil)}).AssertOK()
	if w.reload(taken).ClaimedBy != nil {
		t.Fatal("закріплення лишилося після оцінки викладачем курсу")
	}
	w.review(w.volunteer, taken).AssertForbidden()
	w.grade(taken, []values{w.textMark(0, nil)}, w.volunteer).AssertForbidden()
	as(w.client, w.volunteer).Get(paths[w.student.ID]).AssertNotFound()
	as(w.client, w.volunteer).Get("/messages").AssertOK().AssertPropCount("conversations", 1)

	// Право брати роботи забрали — ні роботи, ні розмов, ні лічильника.
	if _, err := db.Exec(w.client.Context(),
		`delete from role_permissions where permission_id in (select id from permissions where name = ?)`,
		access.OpenReviewsTake); err != nil {
		t.Fatal(err)
	}
	w.review(w.volunteer, kept).AssertForbidden()
	as(w.client, w.volunteer).Get(paths[w.classmate.ID]).AssertNotFound()
	list := as(w.client, w.volunteer).Get("/messages").AssertOK().AssertPropCount("conversations", 0)
	if got := unreadOf(list); got != 0 {
		t.Fatalf("непрочитаних = %d", got)
	}
}
