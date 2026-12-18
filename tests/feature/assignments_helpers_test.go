package feature_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/access"
	"app/models"
	"app/tests"
)

// asgWorld — курс із AssignmentApiTest PHP-версії: викладач, групи 8-А (a1, a2) і
// 8-Б (b1), індивідуальний учень, задачі викладача p1 (число) і p2 (вибір).
type asgWorld struct {
	t          *testing.T
	client     *laraveltest.Client
	teacher    models.User
	course     models.Course
	groupA     models.StudyGroup
	groupB     models.StudyGroup
	a1, a2, b1 models.User
	individual models.User
	p1, p2     models.Problem
}

func newAsgWorld(t *testing.T) *asgWorld {
	t.Helper()
	client := tests.New(t)
	w := &asgWorld{t: t, client: client}
	w.teacher = userWithRole(t, client, access.Teacher)
	w.course = courseOf(t, client, w.teacher)
	w.groupA = groupIn(t, client, w.course, "8-А", "AAAAA1", false)
	w.groupB = groupIn(t, client, w.course, "8-Б", "BBBBB1", false)
	w.a1 = studentIn(t, client, w.course, &w.groupA)
	w.a2 = studentIn(t, client, w.course, &w.groupA)
	w.b1 = studentIn(t, client, w.course, &w.groupB)
	w.individual = studentIn(t, client, w.course, nil)
	w.p1 = problemOf(t, client, w.teacher)
	w.p2 = problemOf(t, client, w.teacher, func(p *models.Problem) {
		p.AnswerType = models.AnswerChoice
		p.AnswerSpec = db.JSON[json.RawMessage]{V: json.RawMessage(`{"options":["1","2"],"correct":0}`)}
	})

	return w
}

// targets — отримувачі, як їх шле редактор.
func asgTargets(course bool, groupIDs []int64, studentIDs []int64) values {
	if groupIDs == nil {
		groupIDs = []int64{}
	}
	if studentIDs == nil {
		studentIDs = []int64{}
	}

	return values{"course": course, "group_ids": groupIDs, "student_ids": studentIDs}
}

func asgItem(problem models.Problem, points int) values {
	return values{"problem_id": problem.ID, "points": points}
}

// payload — формa редактора за замовчуванням; overrides замінюють поля.
func (w *asgWorld) payload(overrides values) values {
	payload := values{
		"title":              "Дроби: домашня робота",
		"instructions":       "Розвʼяжіть у зошиті, сюди — відповіді.",
		"topic_id":           nil,
		"kind":               "homework",
		"due_at":             nil,
		"allow_late":         false,
		"attempts_limit":     1,
		"show_answers_after": "after_grade",
		"problems":           []values{asgItem(w.p1, 2), asgItem(w.p2, 3)},
		"targets":            asgTargets(false, nil, nil),
	}
	maps.Copy(payload, overrides)

	return payload
}

// draft — чернетка через POST від імені user.
func (w *asgWorld) draft(user models.User, overrides values) models.Assignment {
	w.t.Helper()
	post(as(w.client, user), coursePath(w.course, "/assignments"), w.payload(overrides)).AssertValid()

	return latest[models.Assignment](w.t, w.client)
}

// published — чернетка й одразу публікація.
func (w *asgWorld) published(user models.User, overrides values) models.Assignment {
	w.t.Helper()
	assignment := w.draft(user, overrides)
	w.publish(user, assignment).AssertValid()

	return w.reload(assignment)
}

func (w *asgWorld) publish(user models.User, assignment models.Assignment) *webtest.Response {
	return post(as(w.client, user).From(asgEditorPath(assignment)), asgPath(assignment, "/publish"), nil)
}

func (w *asgWorld) close(user models.User, assignment models.Assignment) *webtest.Response {
	return post(as(w.client, user).From(asgEditorPath(assignment)), asgPath(assignment, "/close"), nil)
}

func (w *asgWorld) update(user models.User, assignment models.Assignment, overrides values) *webtest.Response {
	return put(as(w.client, user).From(asgEditorPath(assignment)), asgPath(assignment), w.payload(overrides))
}

func (w *asgWorld) destroy(user models.User, assignment models.Assignment) *webtest.Response {
	return as(w.client, user).From(asgEditorPath(assignment)).Delete(asgPath(assignment))
}

func (w *asgWorld) show(user models.User, assignment models.Assignment) *webtest.Response {
	return as(w.client, user).Get(asgEditorPath(assignment))
}

// list — завдання курсу, як їх бачить user на сторінці курсу.
func (w *asgWorld) list(user models.User) *webtest.Response {
	return as(w.client, user).Get(coursePath(w.course)).AssertOK().AssertInertia("Courses/Show")
}

func (w *asgWorld) reload(assignment models.Assignment) models.Assignment {
	w.t.Helper()
	fresh, err := model.Find[models.Assignment](w.client.Context(), assignment.ID)
	if err != nil {
		w.t.Fatal(err)
	}

	return fresh
}

// recipientsOf — id учнів, що мають здачу на завдання, за зростанням.
func (w *asgWorld) recipientsOf(assignment models.Assignment) []int64 {
	w.t.Helper()
	ids, err := db.Table("submissions").WhereEq("assignment_id", assignment.ID).OrderBy("student_id").Pluck[int64](w.client.Context(), "student_id")
	if err != nil {
		w.t.Fatal(err)
	}
	if ids == nil {
		ids = []int64{}
	}

	return ids
}

func (w *asgWorld) assertRecipients(assignment models.Assignment, users ...models.User) {
	w.t.Helper()
	want := []int64{}
	for _, u := range users {
		want = append(want, u.ID)
	}
	slices.Sort(want)
	if got := w.recipientsOf(assignment); !slices.Equal(got, want) {
		w.t.Fatalf("recipients of %q = %v, want %v", assignment.Title, got, want)
	}
}

// setDue пише дедлайн напряму в базу (як $assignment->update у PHP-тестах).
func (w *asgWorld) setDue(assignment models.Assignment, due any) {
	w.t.Helper()
	if _, err := db.Table("assignments").WhereEq("id", assignment.ID).Update(w.client.Context(), db.Values{"due_at": due}); err != nil {
		w.t.Fatal(err)
	}
}

func asgPath(assignment models.Assignment, suffix ...string) string {
	path := fmt.Sprintf("/assignments/%d", assignment.ID)
	for _, s := range suffix {
		path += s
	}

	return path
}

func asgEditorPath(assignment models.Assignment) string {
	return fmt.Sprintf("/courses/%d/assignments/%d", assignment.CourseID, assignment.ID)
}

// listIDs — id завдань у prop assignments сторінки курсу.
func listIDs(res *webtest.Response) []int64 {
	type summary struct {
		ID int64 `json:"id"`
	}
	ids := []int64{}
	for _, s := range res.Prop[[]summary]("assignments") {
		ids = append(ids, s.ID)
	}

	return ids
}
