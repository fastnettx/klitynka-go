package feature_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	"app/access"
	"app/models"
	"app/tests"
)

// Світ SubmissionApiTest: викладач, курс «Алгебра 8 клас», група 8-А з учнем і
// однокласником, задачі чотирьох типів. Завдання й здачі пишемо напряму в базу —
// так тести здач не залежать від коду видачі завдань.
type subWorld struct {
	t         *testing.T
	client    *laraveltest.Client
	teacher   models.User
	student   models.User
	classmate models.User
	course    models.Course
	group     models.StudyGroup

	number, choice, expression, text models.Problem
}

// subItem — задача в завданні з балами.
type subItem struct {
	problem models.Problem
	points  int16
}

func newSubWorld(t *testing.T) *subWorld {
	client := tests.New(t, laraveltest.FakeDisk("media"))
	w := &subWorld{t: t, client: client}
	w.teacher = userWithRole(t, client, access.Teacher)
	w.course = courseOf(t, client, w.teacher)
	w.group = groupIn(t, client, w.course, "8-А", "AAAAA1", false)
	w.student = studentIn(t, client, w.course, &w.group)
	w.classmate = studentIn(t, client, w.course, &w.group)

	w.number = w.problem(models.AnswerNumber, `{"value":"3/4","tolerance":0}`)
	w.choice = w.problem(models.AnswerChoice, `{"options":["$\\frac12$","$\\frac13$"],"correct":0}`)
	w.expression = w.problem(models.AnswerExpression, `{"value":"2x+2"}`)
	w.text = w.problem(models.AnswerText, `{"sample":"Кути при основі рівні."}`)

	return w
}

func (w *subWorld) problem(kind models.AnswerType, spec string) models.Problem {
	return problemOf(w.t, w.client, w.teacher, func(p *models.Problem) {
		p.AnswerType = kind
		p.AnswerSpec = db.JSON[json.RawMessage]{V: json.RawMessage(spec)}
		p.Statement = "Умова задачі типу " + string(kind)
		p.Solution = new("Розвʼязок: 3/4 і 2x+2.")
	})
}

// defaultItems — number:4, choice:3, expression:2, як `issue()` у PHP.
func (w *subWorld) defaultItems() []subItem {
	return []subItem{{w.number, 4}, {w.choice, 3}, {w.expression, 2}}
}

// issue — опубліковане завдання для групи 8-А: кожен учень групи має здачу
// `assigned`, спроба 1 (як після PublishAssignmentService).
func (w *subWorld) issue(edit func(*models.Assignment), items ...subItem) models.Assignment {
	w.t.Helper()
	if len(items) == 0 {
		items = w.defaultItems()
	}
	assignment := models.Assignment{
		CourseID: w.course.ID, Title: "Дроби", Kind: models.AssignmentHomework, Status: models.AssignmentPublished,
		PublishedAt: new(w.client.Now()), AttemptsLimit: 1, ShowAnswersAfter: models.ShowAnswersAfterGrade,
		CreatedBy: &w.teacher.ID,
	}
	if edit != nil {
		edit(&assignment)
	}
	create(w.t, w.client, &assignment)
	for i, item := range items {
		create(w.t, w.client, &models.AssignmentProblem{
			AssignmentID: assignment.ID, ProblemID: item.problem.ID, Position: int16(i), Points: item.points,
		})
	}
	create(w.t, w.client, &models.AssignmentTarget{AssignmentID: assignment.ID, TargetType: models.TargetGroup, TargetID: w.group.ID})
	for _, user := range []models.User{w.student, w.classmate} {
		create(w.t, w.client, &models.Submission{
			AssignmentID: assignment.ID, StudentID: user.ID, Status: models.SubmissionAssigned, Attempt: 1,
		})
	}

	return assignment
}

// submissionOf — остання спроба учня на завдання.
func (w *subWorld) submissionOf(assignment models.Assignment, user models.User) models.Submission {
	w.t.Helper()
	submission, err := model.Query[models.Submission]().
		WhereEq("assignment_id", assignment.ID).
		WhereEq("student_id", user.ID).
		OrderByDesc("attempt").
		First(w.client.Context())
	if err != nil {
		w.t.Fatal(err)
	}

	return submission
}

func (w *subWorld) reload(submission models.Submission) models.Submission {
	w.t.Helper()
	return w.client.Find[models.Submission](submission.ID)
}

func subPath(submission models.Submission, suffix ...string) string {
	path := fmt.Sprintf("/submissions/%d", submission.ID)
	for _, s := range suffix {
		path += s
	}

	return path
}

func subAnswerPath(submission models.Submission, problem models.Problem) string {
	return subPath(submission, fmt.Sprintf("/answers/%d", problem.ID))
}

// fetch — запит, як його шле fetch зі сторінки здачі.
func fetch(client *laraveltest.Client) *laraveltest.Client {
	return client.WithHeader("Accept", "application/json").WithHeader("X-Requested-With", "XMLHttpRequest")
}

// answer — автозбереження: PUT {value} (value — будь-яке значення JSON).
func (w *subWorld) answer(user models.User, submission models.Submission, problem models.Problem, value any) *webtest.Response {
	return w.answerRaw(user, submission, problem, string(encode(map[string]any{"value": value})))
}

// answerRaw — тіло як є: `{"value":1.0}` чи `{}`.
func (w *subWorld) answerRaw(user models.User, submission models.Submission, problem models.Problem, body string) *webtest.Response {
	return fetch(as(w.client, user)).PutBody(subAnswerPath(submission, problem), "application/json", []byte(body))
}

// submit — «Здати роботу» через Inertia; клієнт іде за редіректом на екран здачі.
func (w *subWorld) submit(user models.User, submission models.Submission) *webtest.Response {
	return post(as(w.client, user).From(subPath(submission)), subPath(submission, "/submit"), nil)
}

func (w *subWorld) show(user models.User, submission models.Submission) *webtest.Response {
	return as(w.client, user).Get(subPath(submission))
}

func (w *subWorld) todo(user models.User) *webtest.Response {
	return as(w.client, user).Get("/dashboard").AssertOK().AssertInertia("Dashboard")
}

func (w *subWorld) upload(user models.User, submission models.Submission, problem models.Problem, file webtest.File) *webtest.Response {
	return fetch(as(w.client, user)).Upload(subAnswerPath(submission, problem)+"/photos", nil, file)
}

func (w *subWorld) setDue(assignment models.Assignment, due *time.Time) {
	w.t.Helper()
	if _, err := db.Table("assignments").WhereEq("id", assignment.ID).Update(w.client.Context(), db.Values{"due_at": due}); err != nil {
		w.t.Fatal(err)
	}
}

func (w *subWorld) setAssignmentStatus(assignment models.Assignment, status models.AssignmentStatus) {
	w.t.Helper()
	if _, err := db.Table("assignments").WhereEq("id", assignment.ID).Update(w.client.Context(), db.Values{"status": status}); err != nil {
		w.t.Fatal(err)
	}
}

// photoRows — фото відповіді в базі.
func (w *subWorld) photoRows(submission models.Submission, problem models.Problem) []models.Attachment {
	w.t.Helper()
	photos, err := model.Query[models.Attachment]().
		WhereEq("attachable_type", model.MorphName[models.Answer]()).
		WhereEq("collection", models.CollectionPhotos).
		WhereIn("attachable_id", db.Table("answers").Select("id").
			WhereEq("submission_id", submission.ID).WhereEq("problem_id", problem.ID)).
		OrderBy("id").
		Get(w.client.Context())
	if err != nil {
		w.t.Fatal(err)
	}

	return photos
}

// photoFiles — файли фото в сховищі media.
func (w *subWorld) photoFiles() []string {
	w.t.Helper()
	var files []string
	for file, err := range storage.Use("media").AllFiles(w.client.Context(), models.CollectionPhotos) {
		if err != nil {
			w.t.Fatal(err)
		}
		files = append(files, file)
	}

	return files
}

// propIDs — id з props за шляхом до списку обʼєктів з полем path.
func assignmentIDsOf(t *testing.T, items []map[string]any) []int64 {
	t.Helper()
	ids := make([]int64, 0, len(items))
	for _, item := range items {
		assignment, _ := item["assignment"].(map[string]any)
		id, _ := assignment["id"].(float64)
		ids = append(ids, int64(id))
	}

	return ids
}

func assertIDs(t *testing.T, got []int64, want ...int64) {
	t.Helper()
	if want == nil {
		want = []int64{}
	}
	if !slices.Equal(got, want) {
		t.Fatalf("ids = %v, want %v", got, want)
	}
}
