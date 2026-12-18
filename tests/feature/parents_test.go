package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/access"
	"app/actions/parents"
	"app/models"
)

// Сценарії — з ParentLinkApiTest PHP-версії (розділ 11): батьки привʼязуються до
// дитини кодом і бачать її роботи й прогрес лише для читання — поки привʼязка жива й
// дитина вчиться в курсі. Код — у props `parents` профілю учня, діти — у props
// `children` головної батьків. Сповіщення про привʼязку й тижневий лист — у тестах
// сповіщень: db.AfterCommit у транзакції тестового клієнта не спрацьовує.

// parWorld — світ тестів здач (викладач, курс, група 8-А з учнем-дитиною й
// однокласником) плюс акаунт батьків.
type parWorld struct {
	*subWorld
	parent models.User
}

func newParWorld(t *testing.T) *parWorld {
	w := &parWorld{subWorld: newSubWorld(t)}
	w.parent = userWithRole(t, w.client, access.Parent)

	return w
}

// profile — профіль учня з розділом «Батьки».
func (w *parWorld) profile(user models.User) *webtest.Response {
	return as(w.client, user).Get("/profile").AssertOK().AssertInertia("Profile/Show")
}

// issueCode — «Отримати код» у профілі; редірект назад на профіль.
func (w *parWorld) issueCode(user models.User) *webtest.Response {
	return post(as(w.client, user).From("/profile"), "/profile/parent-code", nil)
}

// codeOf — новий код учня з props профілю.
func (w *parWorld) codeOf(student models.User) string {
	w.t.Helper()
	res := w.issueCode(student).AssertValid().AssertInertia("Profile/Show")

	return res.Prop[string]("parents.code.code")
}

// redeem — батьки вводять код у своєму кабінеті.
func (w *parWorld) redeem(parent models.User, code string) *webtest.Response {
	return post(as(w.client, parent).From("/dashboard"), "/children", values{"code": code})
}

func (w *parWorld) link(parent, student models.User) {
	w.t.Helper()
	w.redeem(parent, w.codeOf(student)).AssertValid().AssertInertia("Dashboard")
}

func (w *parWorld) home(parent models.User, query ...string) *webtest.Response {
	path := "/dashboard"
	for _, q := range query {
		path += q
	}

	return as(w.client, parent).Get(path)
}

func (w *parWorld) unlinkParent(student, parent models.User) *webtest.Response {
	return as(w.client, student).From("/profile").Delete(fmt.Sprintf("/profile/parents/%d", parent.ID))
}

func (w *parWorld) unlinkChild(parent, child models.User) *webtest.Response {
	return as(w.client, parent).From("/dashboard").Delete(fmt.Sprintf("/children/%d", child.ID))
}

func (w *parWorld) confirmedLinks(column string, user models.User) int {
	w.t.Helper()
	n, err := db.Table("parent_links").WhereEq(column, user.ID).WhereNotNull("confirmed_at").Count(w.client.Context())
	if err != nil {
		w.t.Fatal(err)
	}

	return n
}

func (w *parWorld) allLinks(column string, user models.User) int {
	w.t.Helper()
	n, err := db.Table("parent_links").WhereEq(column, user.ID).Count(w.client.Context())
	if err != nil {
		w.t.Fatal(err)
	}

	return n
}

// ---- код і привʼязка ----------------------------------------------------------

func TestStudentIssuesAOneTimeCodeAndANewOneReplacesIt(t *testing.T) {
	w := newParWorld(t)

	first := w.codeOf(w.student)
	if len(first) != parents.CodeLength {
		t.Fatalf("code %q, want %d symbols", first, parents.CodeLength)
	}
	w.profile(w.student).
		AssertProp("parents.code.code", first).
		AssertPropCount("parents.parents", 0).
		AssertProp("parents.max_parents", 4)

	second := w.codeOf(w.student)
	if second == first {
		t.Fatalf("new code %q repeats the old one", second)
	}

	w.redeem(w.parent, first).AssertInvalid("code")

	// Регістр, пробіли й дефіси не важать.
	typed := fmt.Sprintf(" %s-%s ", second[:4], second[4:])
	w.redeem(w.parent, typed).
		AssertValid().
		AssertRedirect(fmt.Sprintf("/dashboard?child=%d", w.student.ID)).
		AssertInertia("Dashboard").
		AssertFlash("toast", w.student.Name+" — привʼязано. Тепер тут видно оцінки й роботи.").
		AssertProp("children.0.id", w.student.ID).
		AssertProp("children.0.name", w.student.Name).
		AssertProp("children.0.courses.0.id", w.course.ID).
		AssertProp("children.0.courses.0.teacher.name", w.teacher.Name).
		AssertPropMissing("children.0.courses.0.teacher.email").
		AssertProp("parent.child", w.student.ID)

	// Код одноразовий.
	other := userWithRole(t, w.client, access.Parent)
	w.redeem(other, second).AssertInvalid("code")

	w.profile(w.student).
		AssertProp("parents.code", nil).
		AssertProp("parents.parents.0.id", w.parent.ID).
		AssertProp("parents.parents.0.email", w.parent.Email)
}

func TestOnlyStudentsIssueCodesAndOnlyParentsRedeemThem(t *testing.T) {
	w := newParWorld(t)
	admin := userWithRole(t, w.client, access.Admin)

	for _, user := range []models.User{w.parent, w.teacher, admin} {
		w.issueCode(user).AssertForbidden()
		w.profile(user).AssertProp("parents", nil)
	}

	code := w.codeOf(w.student)

	for _, user := range []models.User{w.classmate, w.teacher, admin} {
		w.redeem(user, code).AssertForbidden()
		w.home(user).AssertOK().AssertPropCount("children", 0).AssertProp("parent", nil)
	}

	link, err := model.Query[models.ParentLink]().WhereEq("code", code).First(w.client.Context())
	if err != nil || link.ParentID != nil {
		t.Fatalf("code link = %+v, %v; want unused", link, err)
	}
}

func TestExpiredCodeDoesNotWork(t *testing.T) {
	w := newParWorld(t)
	code := w.codeOf(w.student)

	w.client.Travel(parents.CodeLifetime + time.Minute)

	w.redeem(w.parent, code).
		AssertInvalidMessage("code", "This code has expired. Ask your child for a new one.")
	w.profile(w.student).AssertProp("parents.code", nil)
}

func TestRefusedCodeIsNotUsedUpAndFourParentsIsTheLimit(t *testing.T) {
	w := newParWorld(t)
	w.link(w.parent, w.student)

	// Уже привʼязані: відмова, а код лишається для інших.
	code := w.codeOf(w.student)
	w.redeem(w.parent, code).
		AssertInvalidMessage("code", "This child is already linked to your account.")

	others := []models.User{
		userWithRole(t, w.client, access.Parent),
		userWithRole(t, w.client, access.Parent),
		userWithRole(t, w.client, access.Parent),
	}
	w.redeem(others[0], code).AssertValid()
	w.link(others[1], w.student)

	// Код, виданий до четвертого батька, пʼятому не допоможе.
	late := w.codeOf(w.student)
	w.link(others[2], w.student)
	w.redeem(userWithRole(t, w.client, access.Parent), late).
		AssertInvalidMessage("code", "This code does not work. Ask your child for a new one.")

	w.issueCode(w.student).
		AssertInvalidMessage("code", "You already have the maximum number of linked parents. Unlink someone first.")
	if n := w.confirmedLinks("student_id", w.student); n != 4 {
		t.Fatalf("confirmed links = %d, want 4", n)
	}

	// Відвʼязав одного — можна видати код знову.
	w.unlinkParent(w.student, others[0]).
		AssertValid().
		AssertInertia("Profile/Show").
		AssertFlash("toast", others[0].Name+" більше не бачить ваших оцінок і робіт.").
		AssertPropCount("parents.parents", 3)
	w.codeOf(w.student)
}

// Пʼятий батько на дитині з чотирма — відмова про ліміт дитини, навіть із чинним кодом.
func TestChildWithFourParentsRefusesAFifth(t *testing.T) {
	w := newParWorld(t)
	for range 3 {
		w.link(userWithRole(t, w.client, access.Parent), w.student)
	}
	w.redeem(w.parent, w.codeOf(w.student)).AssertValid()

	// Чинний код в обхід «Отримати код» (той уже відмовляє) — ліміт тримає і Link.
	create(t, w.client, &models.ParentLink{
		StudentID: w.student.ID, Code: new("ZZZZ2222"), ExpiresAt: new(w.client.Now().Add(time.Hour)),
	})
	w.redeem(userWithRole(t, w.client, access.Parent), "ZZZZ2222").
		AssertInvalidMessage("code", "This child already has the maximum number of linked parents.")
}

func TestParentLinkAttemptsAreLimited(t *testing.T) {
	w := newParWorld(t)
	for range 10 {
		w.redeem(w.parent, "WRONG234").
			AssertInvalidMessage("code", "This code does not work. Ask your child for a new one.")
	}
	code := w.codeOf(w.student)
	w.redeem(w.parent, code).AssertInvalidMessage("code", "Too Many Attempts.")
	if n := w.confirmedLinks("student_id", w.student); n != 0 {
		t.Fatalf("confirmed links = %d, want 0", n)
	}
}

func TestOneParentSeesTwoChildren(t *testing.T) {
	w := newParWorld(t)
	w.link(w.parent, w.student)
	w.link(w.parent, w.classmate)

	res := w.home(w.parent).AssertOK().AssertInertia("Dashboard").
		AssertPropCount("children", 2).
		AssertProp("children.0.id", w.student.ID).
		AssertProp("children.1.id", w.classmate.ID).
		AssertProp("parent.child", w.student.ID).
		AssertProp("parent.course", w.course.ID).
		AssertProp("parent.progress.student.id", w.student.ID)
	if at := res.Prop[string]("children.0.linked_at"); at == "" {
		t.Fatal("linked_at is empty")
	}

	w.home(w.parent, fmt.Sprintf("?child=%d&course=%d", w.classmate.ID, w.course.ID)).
		AssertProp("parent.child", w.classmate.ID).
		AssertProp("parent.progress.student.id", w.classmate.ID)
}

// ---- що бачать батьки ---------------------------------------------------------

func TestParentReadsTheChildsWorkAndProgressButCannotAct(t *testing.T) {
	w := newParWorld(t)
	assignment := w.issue(nil)
	work := w.submissionOf(assignment, w.student)
	create(t, w.client, &models.Comment{SubmissionID: work.ID, AuthorID: &w.teacher.ID, Body: "Почніть з умови"})
	w.link(w.parent, w.student)

	w.show(w.parent, work).AssertOK().AssertInertia("Submissions/Show").
		AssertProp("submission.id", work.ID).
		AssertProp("submission.is_own", false).
		AssertProp("submission.accepts_work", false).
		AssertProp("comments.0.body", "Почніть з умови")
	// Сама дитина над тією самою здачею працювати може.
	w.show(w.student, work).
		AssertProp("submission.is_own", true).
		AssertProp("submission.accepts_work", true)

	w.home(w.parent, fmt.Sprintf("?child=%d", w.student.ID)).
		AssertProp("parent.progress.student.id", w.student.ID).
		AssertProp("parent.progress.assignments.0.assignment.id", assignment.ID)

	// Нічого не змінює.
	w.answer(w.parent, work, w.number, "3/4").AssertForbidden()
	w.submit(w.parent, work).AssertForbidden()
	fetch(as(w.client, w.parent)).PostBody(subPath(work, "/comments"), "application/json",
		encode(values{"body": "Я батьки"})).AssertForbidden()
	as(w.client, w.parent).Get(reviewPath(work)).AssertForbidden()

	// Курсу, журналу й однокласників не бачить.
	as(w.client, w.parent).Get(coursePath(w.course)).AssertForbidden()
	as(w.client, w.parent).Get(coursePath(w.course, "/gradebook")).AssertForbidden()
	as(w.client, w.parent).Get(coursePath(w.course, fmt.Sprintf("/students/%d", w.student.ID))).AssertForbidden()
	as(w.client, w.parent).Get("/courses").AssertOK().AssertPropCount("courses.data", 0)
}

func TestParentDoesNotSeeOtherChildren(t *testing.T) {
	w := newParWorld(t)
	assignment := w.issue(nil)
	w.link(w.parent, w.student)
	others := w.submissionOf(assignment, w.classmate)

	w.show(w.parent, others).AssertForbidden()
	w.home(w.parent, fmt.Sprintf("?child=%d", w.classmate.ID)).AssertForbidden()
	w.home(w.parent, "?child=abc").AssertForbidden()

	// Код, який дитина не підтвердила, доступу не дає.
	stranger := userWithRole(t, w.client, access.Parent)
	w.codeOf(w.classmate)
	w.show(stranger, others).AssertForbidden()
	w.home(stranger).AssertOK().AssertPropCount("children", 0).AssertProp("parent.child", nil)
}

func TestAccessEndsWhenUnlinkedByEitherSideOrWhenTheChildLeavesTheCourse(t *testing.T) {
	w := newParWorld(t)
	work := w.submissionOf(w.issue(nil), w.student)

	// Учень відвʼязує.
	w.link(w.parent, w.student)
	w.unlinkParent(w.student, w.parent).AssertValid()
	w.show(w.parent, work).AssertForbidden()
	w.home(w.parent, fmt.Sprintf("?child=%d", w.student.ID)).AssertForbidden()
	w.home(w.parent).AssertOK().AssertPropCount("children", 0)
	w.unlinkParent(w.student, w.parent).AssertNotFound()

	// Батьки прибирають дитину самі.
	w.link(w.parent, w.student)
	w.unlinkChild(w.parent, w.student).
		AssertValid().
		AssertRedirect("/dashboard").
		AssertFlash("toast", w.student.Name+" більше не у вашому кабінеті.").
		AssertPropCount("children", 0)
	w.show(w.parent, work).AssertForbidden()
	w.unlinkChild(w.parent, w.classmate).AssertNotFound()

	// Дитина вибула з курсу — як і вона сама, батьки її здач там більше не бачать.
	w.link(w.parent, w.student)
	if _, err := db.Table("enrollments").WhereEq("user_id", w.student.ID).Delete(w.client.Context()); err != nil {
		t.Fatal(err)
	}
	w.show(w.parent, work).AssertForbidden()
	w.home(w.parent).AssertOK().
		AssertPropCount("children.0.courses", 0).
		AssertProp("parent.course", nil).
		AssertProp("parent.progress", nil)
}

func TestAccountWithoutTheParentRoleLosesAccessAndTheDigest(t *testing.T) {
	w := newParWorld(t)
	work := w.submissionOf(w.issue(nil), w.student)
	w.link(w.parent, w.student)

	// Роль змінили повз Sync (як Filament у PHP): привʼязка лишилась, але батьками
	// акаунт уже не є. Тижневий лист — у тестах сповіщень.
	if _, err := db.Table("user_roles").WhereEq("user_id", w.parent.ID).Delete(w.client.Context()); err != nil {
		t.Fatal(err)
	}
	if err := access.Assign(w.client.Context(), w.parent.ID, access.Teacher); err != nil {
		t.Fatal(err)
	}

	w.show(w.parent, work).AssertForbidden()
	w.home(w.parent).AssertOK().AssertPropCount("children", 0).AssertProp("parent", nil)
	w.unlinkChild(w.parent, w.student).AssertForbidden()
}

func TestStudentWhoBecomesATeacherIsNoLongerAnyonesChild(t *testing.T) {
	w := newParWorld(t)
	work := w.submissionOf(w.issue(nil), w.student)
	w.link(w.parent, w.student)

	// Схвалення заявки викладача (G8) замінює ролі через access.Sync.
	if err := access.Sync(w.client.Context(), w.student.ID, []access.Role{access.Teacher}); err != nil {
		t.Fatal(err)
	}

	if n := w.allLinks("student_id", w.student); n != 0 {
		t.Fatalf("links of the former student = %d, want 0", n)
	}
	w.home(w.parent).AssertOK().AssertPropCount("children", 0)
	w.show(w.parent, work).AssertForbidden()
}

func TestAdminRoleChangeDropsTheLinksOfTheLostRole(t *testing.T) {
	w := newParWorld(t)
	w.link(w.parent, w.student)

	if err := access.Sync(w.client.Context(), w.parent.ID, []access.Role{access.Teacher}); err != nil {
		t.Fatal(err)
	}

	if n := w.allLinks("parent_id", w.parent); n != 0 {
		t.Fatalf("links of the former parent = %d, want 0", n)
	}
}

func TestDeletingEitherAccountRemovesTheLink(t *testing.T) {
	w := newParWorld(t)
	w.link(w.parent, w.student)
	w.codeOf(w.classmate)

	ctx := w.client.Context()
	for _, user := range []models.User{w.student, w.classmate} {
		if _, err := db.Table("users").WhereEq("id", user.ID).Delete(ctx); err != nil {
			t.Fatal(err)
		}
	}

	if n, err := db.Table("parent_links").Count(ctx); err != nil || n != 0 {
		t.Fatalf("parent_links = %d, %v; want 0", n, err)
	}
}
