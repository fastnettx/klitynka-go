package feature_test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"maps"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/models"
	"app/tests"
)

// Банк задач і рисунки — як ProblemApiTest PHP-версії. Задачі для тестів, де
// перевіряється не створення, а що з задачею роблять далі, пишемо напряму в базу,
// як Problem::factory().

// webp1x1 — найменший справжній WebP 1×1 (той самий, що в PHP-тесті).
const webp1x1 = "UklGRhoAAABXRUJQVlA4TA0AAAAvAAAAEAcQERGIiP4HAA=="

// newProblemClient підміняє лише диск запису media: посилання підписує справжній
// диск media_public (підпис S3 рахується локально, мережі не треба).
func newProblemClient(t *testing.T) *laraveltest.Client {
	return tests.New(t, laraveltest.FakeDisk("media"))
}

// problemPayload — форма задачі, як її шле редактор; overrides замінюють поля,
// without прибирає поля зовсім.
func problemPayload(overrides values, without ...string) values {
	payload := values{
		"title":          "Рівняння з дробом",
		"subject":        "algebra",
		"statement":      `Розвʼяжіть рівняння $\frac{x}{2} = 1$.`,
		"solution":       "Множимо обидві частини на 2.",
		"answer_type":    "number",
		"answer_spec":    values{"value": "2", "tolerance": 0},
		"default_points": 3,
		"difficulty":     2,
		"tags":           []string{"рівняння", "дроби"},
	}
	maps.Copy(payload, overrides)
	for _, key := range without {
		delete(payload, key)
	}

	return payload
}

// problemOf — задача в банку owner: активна задача алгебри з числовою відповіддю 2.
func problemOf(t *testing.T, client *laraveltest.Client, owner models.User, edit ...func(*models.Problem)) models.Problem {
	t.Helper()
	problem := models.Problem{
		OwnerID:       owner.ID,
		Title:         new("Задача"),
		Subject:       models.SubjectAlgebra,
		Statement:     "Розвʼяжіть рівняння $x + 1 = 3$.",
		AnswerType:    models.AnswerNumber,
		AnswerSpec:    db.JSON[json.RawMessage]{V: json.RawMessage(`{"value":"2","tolerance":0}`)},
		DefaultPoints: 1,
		Tags:          db.JSON[[]string]{V: []string{}},
	}
	for _, e := range edit {
		e(&problem)
	}
	create(t, client, &problem)

	return problem
}

func problemPath(problem models.Problem, suffix ...string) string {
	path := fmt.Sprintf("/problems/%d", problem.ID)
	for _, s := range suffix {
		path += s
	}

	return path
}

// setCreatedAt зсуває дату створення задачі (для порядку «нові першими»).
func setCreatedAt(t *testing.T, client *laraveltest.Client, problem models.Problem, at time.Time) {
	t.Helper()
	if _, err := db.Table("problems").WhereEq("id", problem.ID).Update(client.Context(), db.Values{"created_at": at}); err != nil {
		t.Fatal(err)
	}
}

// addFigure завантажує рисунок від імені власника й повертає його рядок.
func addFigure(t *testing.T, client *laraveltest.Client, owner models.User, problem models.Problem, name string) models.Attachment {
	t.Helper()
	as(client, owner).From(problemPath(problem)).
		Upload(problemPath(problem, "/figures"), nil, webtest.FakeImage("file", name, 20, 10)).
		AssertValid()

	return latest[models.Attachment](t, client)
}

// figureCount — скільки рисунків у задачі в базі.
func figureCount(t *testing.T, client *laraveltest.Client, problem models.Problem) int {
	t.Helper()
	n, err := db.Table("attachments").
		WhereEq("attachable_type", model.MorphName[models.Problem]()).
		WhereEq("attachable_id", problem.ID).
		WhereEq("collection", models.CollectionFigures).
		Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return n
}

// assignmentWith — завдання курсу зі статусом status, у якому є задача problem.
func assignmentWith(t *testing.T, client *laraveltest.Client, course models.Course, status models.AssignmentStatus, problem models.Problem) models.Assignment {
	t.Helper()
	assignment := models.Assignment{
		CourseID: course.ID, Title: "Домашня", Kind: models.AssignmentHomework, Status: status,
		AttemptsLimit: 1, ShowAnswersAfter: models.ShowAnswersAfterGrade,
	}
	if status != models.AssignmentDraft {
		assignment.PublishedAt = new(client.Now())
	}
	create(t, client, &assignment)
	create(t, client, &models.AssignmentProblem{AssignmentID: assignment.ID, ProblemID: problem.ID, Position: 1, Points: 1})

	return assignment
}

// fieldErrors — помилки полів, які форма отримає після редіректу назад.
func fieldErrors(res *webtest.Response) map[string][]string {
	sent := res
	if len(res.Redirects) > 0 {
		sent = res.Redirects[0]
	}
	all := map[string][]string{}
	if sent.Request == nil || !sent.Request.HasSession() {
		return all
	}
	for _, e := range sent.Request.Session().Errors("") {
		all[e.Field] = e.Messages
	}

	return all
}

// jpegOf — справжній JPEG, доповнений нулями до kilobytes КБ (вміст лишається JPEG).
func jpegOf(t *testing.T, kilobytes int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 10, 10)), nil); err != nil {
		t.Fatal(err)
	}
	content := buf.Bytes()
	if size := kilobytes * 1024; len(content) < size {
		content = append(content, make([]byte, size-len(content))...)
	}

	return content
}

func webpBytes(t *testing.T) []byte {
	t.Helper()
	content, err := base64.StdEncoding.DecodeString(webp1x1)
	if err != nil {
		t.Fatal(err)
	}

	return content
}
