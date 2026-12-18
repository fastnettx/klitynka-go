package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/vite"
	"go.laravel.com/webtest"

	"app/models"
)

// Світ ReviewApiTest: світ здач (викладач, «Алгебра 8 клас», група 8-А з учнем і
// однокласником) плюс група 8-Б з ще одним учнем та індивідуальний учень. Завдання
// видаємо напряму в базі всьому курсу; відповідають і здають учні через HTTP.
type revWorld struct {
	*subWorld
	groupB     models.StudyGroup
	other      models.User
	individual models.User
}

func newRevWorld(t *testing.T) *revWorld {
	sub := newSubWorld(t)
	w := &revWorld{subWorld: sub}
	w.groupB = groupIn(t, sub.client, sub.course, "8-Б", "BBBBB1", false)
	w.other = studentIn(t, sub.client, sub.course, &w.groupB)
	w.individual = studentIn(t, sub.client, sub.course, nil)

	return w
}

// students — усі учні курсу в порядку створення.
func (w *revWorld) students() []models.User {
	return []models.User{w.student, w.classmate, w.other, w.individual}
}

// issue — «Системи рівнянь»: число (4 бали, автоперевірка) і розгорнута відповідь
// (6 балів, перевіряє викладач), дві спроби, відповіді після оцінки. Видано всьому
// курсу: кожен учень має здачу `assigned`, спроба 1.
func (w *revWorld) issue(edit func(*models.Assignment)) models.Assignment {
	w.t.Helper()
	assignment := models.Assignment{
		CourseID: w.course.ID, Title: "Системи рівнянь", Kind: models.AssignmentHomework, Status: models.AssignmentPublished,
		PublishedAt: new(w.client.Now()), AttemptsLimit: 2, ShowAnswersAfter: models.ShowAnswersAfterGrade,
		CreatedBy: &w.teacher.ID,
	}
	if edit != nil {
		edit(&assignment)
	}
	create(w.t, w.client, &assignment)
	for i, item := range []subItem{{w.number, 4}, {w.text, 6}} {
		create(w.t, w.client, &models.AssignmentProblem{
			AssignmentID: assignment.ID, ProblemID: item.problem.ID, Position: int16(i), Points: item.points,
		})
	}
	create(w.t, w.client, &models.AssignmentTarget{AssignmentID: assignment.ID, TargetType: models.TargetCourse, TargetID: w.course.ID})
	for _, user := range w.students() {
		create(w.t, w.client, &models.Submission{
			AssignmentID: assignment.ID, StudentID: user.ID, Status: models.SubmissionAssigned, Attempt: 1,
		})
	}

	return assignment
}

// attempt — спроба number учня на завдання.
func (w *revWorld) attempt(user models.User, assignment models.Assignment, number int16) models.Submission {
	w.t.Helper()
	submission, err := db.Table("submissions").
		WhereEq("assignment_id", assignment.ID).
		WhereEq("student_id", user.ID).
		WhereEq("attempt", number).
		Value[int64](w.client.Context(), "id")
	if err != nil {
		w.t.Fatal(err)
	}

	return w.client.Find[models.Submission](submission)
}

// handIn — учень відповідає (число — як передали, текст — розвʼязок) і здає спробу.
func (w *revWorld) handIn(user models.User, assignment models.Assignment, number string, attempt ...int16) models.Submission {
	w.t.Helper()
	n := int16(1)
	if len(attempt) > 0 {
		n = attempt[0]
	}
	submission := w.attempt(user, assignment, n)
	w.answer(user, submission, w.number, number).AssertNoContent()
	w.answer(user, submission, w.text, "x = 2, y = 3").AssertNoContent()
	w.submit(user, submission).AssertOK()

	return w.reload(submission)
}

func reviewPath(submission models.Submission, query ...string) string {
	path := fmt.Sprintf("/review/%d", submission.ID)
	for _, q := range query {
		path += q
	}

	return path
}

// queue — сторінка черги перевірки курсу; query — «?group=…» тощо.
func (w *revWorld) queue(user models.User, query ...string) *webtest.Response {
	path := coursePath(w.course, "/review")
	for _, q := range query {
		path += q
	}

	return w.visit(user).Get(path)
}

func (w *revWorld) review(user models.User, submission models.Submission) *webtest.Response {
	return w.visit(user).Get(reviewPath(submission))
}

// visit — переходи Inertia (X-Inertia): сторінка приходить JSON-ом, без шаблону з
// Vite, тож тестам не потрібна свіжа збірка фронтенду зі сторінками Reviews/*.
func (w *revWorld) visit(user models.User) *laraveltest.Client {
	w.t.Helper()
	version, err := vite.From(w.client.Context()).ManifestHash()
	if err != nil {
		w.t.Fatal(err)
	}

	return as(w.client, user).WithHeader("X-Inertia", "true").WithHeader("X-Inertia-Version", version)
}

// grade — «Оцінити» з екрана перевірки: Inertia-форма, редірект назад на екран.
func (w *revWorld) grade(submission models.Submission, problems []values, user ...models.User) *webtest.Response {
	return put(w.visit(w.actor(user)).From(reviewPath(submission)), subPath(submission, "/grade"), values{"problems": problems})
}

// returnWork — «Повернути на доопрацювання»; body nil — без балів.
func (w *revWorld) returnWork(submission models.Submission, body values, user ...models.User) *webtest.Response {
	return post(w.visit(w.actor(user)).From(reviewPath(submission)), subPath(submission, "/return"), body)
}

// comment — новий коментар, як його шле fetch.
func (w *revWorld) comment(user models.User, submission models.Submission, body values) *webtest.Response {
	return fetch(as(w.client, user)).PostBody(subPath(submission, "/comments"), "application/json", encode(body))
}

func (w *revWorld) actor(user []models.User) models.User {
	if len(user) > 0 {
		return user[0]
	}

	return w.teacher
}

// textMark — бал і нотатка за розгорнуту відповідь.
func (w *revWorld) textMark(points any, note any) values {
	return values{"problem_id": w.text.ID, "teacher_points": points, "teacher_note": note}
}

// cardsOf — [id, статус] кожної картки черги.
func cardsOf(res *webtest.Response, path string) [][2]any {
	cards := res.Prop[[]map[string]any](path)
	out := make([][2]any, len(cards))
	for i, card := range cards {
		out[i] = [2]any{int64(card["id"].(float64)), card["status"]}
	}

	return out
}

// cardIDs — id карток черги за порядком.
func cardIDs(res *webtest.Response, path string) []int64 {
	cards := res.Prop[[]map[string]any](path)
	ids := make([]int64, len(cards))
	for i, card := range cards {
		ids[i] = int64(card["id"].(float64))
	}

	return ids
}
