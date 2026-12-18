package feature_test

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/routing"
	"go.laravel.com/web"
	"go.laravel.com/webtest"

	"app/access"
	"app/accounts"
	"app/actions/gradebook"
	"app/handlers/gradebookexports"
	"app/handlers/gradebooks"
	"app/handlers/gradingscales"
	"app/handlers/progress"
	"app/models"
	"app/tests"
)

// Світ GradebookApiTest: викладач, курс, групи 8-А і 8-Б, учні Андрій Бойко й Віра
// Гнатюк (8-А), Галина Дяк (8-Б), індивідуальний Дмитро Єрмак; задачі — число (4 бали,
// автоперевірка) і розгорнута відповідь (6 балів). Здачі в потрібному стані пишемо
// напряму в базу: журнал читає те, що вже лежить у базі, і не залежить від коду
// перевірки. Справжнє оцінювання (здача з автоперевіркою) — у тестах шкали.
type gbWorld struct {
	t       *testing.T
	client  *laraveltest.Client
	queries *queryCounter

	teacher, student, classmate, other, individual models.User
	course                                         models.Course
	groupA, groupB                                 models.StudyGroup
	number, text, extra                            models.Problem
}

// queryCounter рахує запити до бази, поки ввімкнений (QueryListener застосунку).
type queryCounter struct {
	on atomic.Bool
	n  atomic.Int64
}

func (c *queryCounter) count(run func()) int64 {
	c.n.Store(0)
	c.on.Store(true)
	run()
	c.on.Store(false)

	return c.n.Load()
}

// gradebookClient — тестовий клієнт із лічильником запитів. Маршрути журналу
// додаються самі, лише якщо routes/web.go їх ще не зареєстрував (рядок
// `gradebookRoutes(route)` додає координатор розділу) — з тими самими middleware,
// що в групи кабінету.
func gradebookClient(t *testing.T, queries *queryCounter) *laraveltest.Client {
	return tests.New(t, laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		register := options.Routes.Web
		options.Routes.Web = func(route *routing.Router, cfg *config.Config) {
			register(route, cfg)
			// Lookup знає імена лише після збирання маршрутів, тож шукаємо в зареєстрованих.
			if slices.ContainsFunc(route.Routes(), func(r web.Route) bool { return r.Name == "gradebook.show" }) {
				return
			}
			route.Middleware(auth.Authenticate{}, accounts.EnsureActive{},
				accounts.RequireStage{Stages: []accounts.Stage{accounts.Ready}}).Group(func(route *routing.Router) {
				route.Get("/courses/{course}/gradebook", gradebooks.Show).Name("gradebook.show")
				route.Get("/courses/{course}/gradebook/export", gradebookexports.Show).Name("gradebook.export")
				route.Put("/courses/{course}/grading-scale", gradingscales.Update).Name("courses.grading-scale.update")
				route.Get("/progress", progress.Show).Name("progress")
			})
		}

		listener := options.QueryListener
		options.QueryListener = func(ctx context.Context, q db.ExecutedQuery) {
			if queries.on.Load() {
				queries.n.Add(1)
			}
			if listener != nil {
				listener(ctx, q)
			}
		}
	}))
}

func newGbWorld(t *testing.T) *gbWorld {
	queries := &queryCounter{}
	client := gradebookClient(t, queries)
	w := &gbWorld{t: t, client: client, queries: queries}

	w.teacher = userWithRole(t, client, access.Teacher)
	w.course = courseOf(t, client, w.teacher)
	w.groupA = groupIn(t, client, w.course, "8-А", "AAAAA1", false)
	w.groupB = groupIn(t, client, w.course, "8-Б", "BBBBB1", false)
	w.student = studentIn(t, client, w.course, &w.groupA, w.named("Андрій Бойко"))
	w.classmate = studentIn(t, client, w.course, &w.groupA, w.named("Віра Гнатюк"))
	w.other = studentIn(t, client, w.course, &w.groupB, w.named("Галина Дяк"))
	w.individual = studentIn(t, client, w.course, nil, w.named("Дмитро Єрмак"))

	w.number = w.problem(models.AnswerNumber, `{"value":"3/4","tolerance":0}`)
	w.text = w.problem(models.AnswerText, `{"sample":"x = 2"}`)
	w.extra = w.problem(models.AnswerNumber, `{"value":"2","tolerance":0}`)

	return w
}

func (w *gbWorld) named(name string) models.User {
	return userWithRole(w.t, w.client, access.Student, func(u *models.User) { u.Name = name })
}

func (w *gbWorld) problem(kind models.AnswerType, spec string) models.Problem {
	return problemOf(w.t, w.client, w.teacher, func(p *models.Problem) {
		p.AnswerType = kind
		p.AnswerSpec = db.JSON[json.RawMessage]{V: json.RawMessage(spec)}
	})
}

// gbIssue — що видати: назва, задачі з балами, отримувачі (порожньо — усі учні курсу).
type gbIssue struct {
	title      string
	items      []subItem
	recipients []models.User
	edit       func(*models.Assignment)
}

// issue — видане завдання (як після публікації): кожен отримувач має спробу 1 `assigned`.
// Задачі за замовчуванням — число (4) і розгорнута (6).
func (w *gbWorld) issue(spec gbIssue) models.Assignment {
	w.t.Helper()
	if spec.title == "" {
		spec.title = "Дроби"
	}
	if spec.items == nil {
		spec.items = []subItem{{w.number, 4}, {w.text, 6}}
	}
	recipients := spec.recipients
	if recipients == nil {
		recipients = []models.User{w.student, w.classmate, w.other, w.individual}
	}

	assignment := models.Assignment{
		CourseID: w.course.ID, Title: spec.title, Kind: models.AssignmentHomework, Status: models.AssignmentPublished,
		PublishedAt: new(w.client.Now()), AttemptsLimit: 2, ShowAnswersAfter: models.ShowAnswersAfterGrade,
		CreatedBy: &w.teacher.ID,
	}
	if spec.edit != nil {
		spec.edit(&assignment)
	}
	create(w.t, w.client, &assignment)
	for i, item := range spec.items {
		create(w.t, w.client, &models.AssignmentProblem{
			AssignmentID: assignment.ID, ProblemID: item.problem.ID, Position: int16(i), Points: item.points,
		})
	}
	for _, user := range recipients {
		create(w.t, w.client, &models.AssignmentTarget{AssignmentID: assignment.ID, TargetType: models.TargetStudent, TargetID: user.ID})
		create(w.t, w.client, &models.Submission{
			AssignmentID: assignment.ID, StudentID: user.ID, Status: models.SubmissionAssigned, Attempt: 1,
		})
	}

	return assignment
}

// attempt — спроба учня на завдання (1 — перша).
func (w *gbWorld) attempt(user models.User, assignment models.Assignment, attempt int16) models.Submission {
	w.t.Helper()
	submission, err := model.Query[models.Submission]().
		WhereEq("assignment_id", assignment.ID).
		WhereEq("student_id", user.ID).
		WhereEq("attempt", attempt).
		First(w.client.Context())
	if err != nil {
		w.t.Fatal(err)
	}

	return submission
}

func (w *gbWorld) set(submission models.Submission, values db.Values) models.Submission {
	w.t.Helper()
	if _, err := db.Table("submissions").WhereEq("id", submission.ID).Update(w.client.Context(), values); err != nil {
		w.t.Fatal(err)
	}

	return w.client.Find[models.Submission](submission.ID)
}

// handIn — спроба здана зараз (із запізненням, якщо дедлайн минув).
func (w *gbWorld) handIn(submission models.Submission, late bool) models.Submission {
	return w.set(submission, db.Values{"status": models.SubmissionSubmitted, "submitted_at": w.client.Now(), "is_late": late})
}

// graded — здана й оцінена: бали з максимуму, відсоток і оцінка за системною шкалою.
func (w *gbWorld) graded(submission models.Submission, score, maxScore string, grade int) models.Submission {
	w.t.Helper()
	if submission.SubmittedAt == nil {
		submission = w.handIn(submission, false)
	}
	s, m := numeric.MustParse(score), numeric.MustParse(maxScore)

	return w.set(submission, db.Values{
		"status": models.SubmissionGraded, "score": s, "max_score": m,
		"percent": s.Mul(numeric.FromInt(100)).Div(m, 2), "grade_12": grade,
		"graded_at": w.client.Now(), "graded_by": w.teacher.ID,
	})
}

// returnIt — повернута на доопрацювання; partial — без балів за розгорнуту, тобто без
// відсотка й оцінки. Учень отримує наступну спробу `assigned`.
func (w *gbWorld) returnIt(submission models.Submission, partialScore string) models.Submission {
	w.t.Helper()
	values := db.Values{"status": models.SubmissionReturned}
	if partialScore != "" {
		if submission.SubmittedAt == nil {
			submission = w.handIn(submission, false)
		}
		values = db.Values{
			"status": models.SubmissionReturned, "score": numeric.MustParse(partialScore), "max_score": numeric.FromInt(10),
			"percent": nil, "grade_12": nil, "graded_at": w.client.Now(),
		}
	}
	returned := w.set(submission, values)
	create(w.t, w.client, &models.Submission{
		AssignmentID: submission.AssignmentID, StudentID: submission.StudentID,
		Status: models.SubmissionAssigned, Attempt: submission.Attempt + 1,
	})

	return returned
}

func (w *gbWorld) setAssignment(assignment models.Assignment, values db.Values) {
	w.t.Helper()
	if _, err := db.Table("assignments").WhereEq("id", assignment.ID).Update(w.client.Context(), values); err != nil {
		w.t.Fatal(err)
	}
}

func (w *gbWorld) gradebook(user models.User, query string) *webtest.Response {
	return as(w.client, user).Get(coursePath(w.course, "/gradebook"+query))
}

// book — props журналу, розібрані в ту саму форму, що віддає сервер.
func (w *gbWorld) book(user models.User, query string) gradebook.Props {
	w.t.Helper()
	return w.gradebook(user, query).AssertOK().AssertInertia("Gradebook/Show").Prop[gradebook.Props]("gradebook")
}

func columnIDs(book gradebook.Props) []int64 {
	ids := make([]int64, len(book.Assignments))
	for i, a := range book.Assignments {
		ids[i] = a.ID
	}

	return ids
}

func rowIDs(book gradebook.Props) []int64 {
	ids := make([]int64, len(book.Students))
	for i, s := range book.Students {
		ids[i] = s.ID
	}

	return ids
}

func (w *gbWorld) row(book gradebook.Props, user models.User) gradebook.StudentRow {
	w.t.Helper()
	for _, s := range book.Students {
		if s.ID == user.ID {
			return s
		}
	}
	w.t.Fatalf("no row for %s in %v", user.Name, rowIDs(book))

	return gradebook.StudentRow{}
}

func (w *gbWorld) cell(book gradebook.Props, user models.User, assignment models.Assignment) *gradebook.Cell {
	w.t.Helper()
	column := slices.Index(columnIDs(book), assignment.ID)
	if column < 0 {
		w.t.Fatalf("no column for assignment %d in %v", assignment.ID, columnIDs(book))
	}

	return w.row(book, user).Cells[column]
}

// thresholds — рядки шкали від 12 до 1 з найменшими відсотками mins.
func thresholds(mins ...int) []values {
	rows := make([]values, len(mins))
	for i, min := range mins {
		rows[i] = values{"grade": 12 - i, "min": min}
	}

	return rows
}

var (
	standardMins = []int{96, 90, 84, 76, 68, 60, 52, 44, 36, 26, 16, 0}
	strictMins   = []int{98, 95, 92, 88, 84, 80, 70, 60, 50, 40, 20, 0}
)

func (w *gbWorld) putScale(user models.User, mins ...int) *webtest.Response {
	return put(as(w.client, user).From(coursePath(w.course, "?tab=settings")), coursePath(w.course, "/grading-scale"),
		values{"thresholds": thresholds(mins...)})
}

func (w *gbWorld) grade(submission models.Submission) *int16 {
	return w.client.Find[models.Submission](submission.ID).Grade12
}

func assertGrade(t *testing.T, got *int16, want int) {
	t.Helper()
	if got == nil || int(*got) != want {
		t.Fatalf("grade_12 = %v, want %d", deref16(got), want)
	}
}

func deref16(v *int16) any {
	if v == nil {
		return nil
	}

	return *v
}

func itoa64(n int64) string { return fmt.Sprint(n) }

func hoursLater(w *gbWorld, h int) *time.Time {
	return new(w.client.Now().Add(time.Duration(h) * time.Hour))
}
