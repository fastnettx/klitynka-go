package submissions_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	"app/access"
	"app/actions/submissions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

// Гонки фото й здачі (розділ 11). Справжньої паралельності в go test немає: тест —
// одна незакомічена транзакція на одному зʼєднанні, транзакції дій стають
// savepoint-ами, тож другий запит не може чекати на замок першого. Тому «паралельну»
// дію виконуємо рівно в тому місці, де вона може вклинитися насправді: файл уже в
// сховищі, а рядка фото ще немає (між першою й другою транзакцією AddPhoto).

type photoRace struct {
	t          *testing.T
	client     *laraveltest.Client
	student    models.User
	problem    models.Problem
	submission models.Submission
}

func newPhotoRace(t *testing.T) *photoRace {
	client := tests.New(t, laraveltest.FakeDisk("media"))
	ctx := client.Context()
	if err := access.Seed(ctx); err != nil {
		t.Fatal(err)
	}
	teacher := client.Create(factories.User)
	student := client.Create(factories.User)
	for user, role := range map[int64]access.Role{teacher.ID: access.Teacher, student.ID: access.Student} {
		if err := access.Assign(ctx, user, role); err != nil {
			t.Fatal(err)
		}
	}

	course := models.Course{Title: "Алгебра 8 клас", Subject: models.SubjectAlgebra, TeacherID: teacher.ID, Status: models.CourseActive}
	mustCreate(t, ctx, &course)
	mustCreate(t, ctx, &models.Enrollment{CourseID: course.ID, UserID: student.ID, Role: models.EnrollmentStudent, JoinedAt: client.Now()})
	problem := models.Problem{
		OwnerID: teacher.ID, Subject: models.SubjectAlgebra, Statement: "Сфотографуйте розвʼязок.",
		AnswerType: models.AnswerFile, AnswerSpec: db.JSON[json.RawMessage]{V: json.RawMessage(`{}`)},
		DefaultPoints: 5, Tags: db.JSON[[]string]{V: []string{}},
	}
	mustCreate(t, ctx, &problem)
	assignment := models.Assignment{
		CourseID: course.ID, Title: "Фото", Kind: models.AssignmentHomework, Status: models.AssignmentPublished,
		PublishedAt: new(client.Now()), AttemptsLimit: 1, ShowAnswersAfter: models.ShowAnswersAfterGrade,
	}
	mustCreate(t, ctx, &assignment)
	mustCreate(t, ctx, &models.AssignmentProblem{AssignmentID: assignment.ID, ProblemID: problem.ID, Position: 0, Points: 5})
	submission := models.Submission{AssignmentID: assignment.ID, StudentID: student.ID, Status: models.SubmissionAssigned, Attempt: 1}
	mustCreate(t, ctx, &submission)

	return &photoRace{t: t, client: client, student: student, problem: problem, submission: submission}
}

func mustCreate[M any](t *testing.T, ctx context.Context, m *M) {
	t.Helper()
	if err := model.Create(ctx, m); err != nil {
		t.Fatal(err)
	}
}

func (p *photoRace) upload(name string) *webtest.Response {
	path := fmt.Sprintf("/submissions/%d/answers/%d/photos", p.submission.ID, p.problem.ID)
	return p.client.NewBrowser().ActingAs(&p.student).WithHeader("Accept", "application/json").
		Upload(path, nil, webtest.FakeImage("file", name, 2, 2))
}

func (p *photoRace) photos() []models.Attachment {
	p.t.Helper()
	photos, err := model.Query[models.Attachment]().
		WhereEq("attachable_type", model.MorphName[models.Answer]()).
		WhereEq("collection", models.CollectionPhotos).
		OrderBy("id").
		Get(p.client.Context())
	if err != nil {
		p.t.Fatal(err)
	}

	return photos
}

func (p *photoRace) files() int {
	p.t.Helper()
	n := 0
	for _, err := range storage.Use("media").AllFiles(p.client.Context(), models.CollectionPhotos) {
		if err != nil {
			p.t.Fatal(err)
		}
		n++
	}

	return n
}

// test_photo_is_removed_when_the_work_is_submitted_during_the_upload: поки файл
// летів у сховище, учень здав роботу в іншій вкладці. Фото не лишається ні рядком,
// ні файлом, а запит отримує справжню причину.
func TestPhotoIsRemovedWhenTheWorkIsSubmittedDuringTheUpload(t *testing.T) {
	p := newPhotoRace(t)
	defer submissions.SetAfterPhotoStored(func(ctx context.Context, _ models.Answer) {
		if _, err := submissions.Submit(ctx, p.submission.ID); err != nil {
			t.Fatalf("parallel submit: %v", err)
		}
	})()

	p.upload("late.png").AssertUnprocessable().AssertJSONPath("errors.submission.0", "The work is already submitted.")

	if n := len(p.photos()); n != 0 {
		t.Fatalf("photo rows = %d, want 0", n)
	}
	if n := p.files(); n != 0 {
		t.Fatalf("photo files = %d, want 0", n)
	}
	// Фото так і не додалось, тож файлова задача без фото — нуль, і робота оцінена.
	if got := p.client.Find[models.Submission](p.submission.ID).Status; got != models.SubmissionGraded {
		t.Fatalf("status = %s", got)
	}
}

// test_of_two_uploads_racing_for_the_last_slot_the_earlier_one_stays: чотири фото
// вже є; поки п'яте летить у сховище, інше завантаження займає останнє місце.
// Лишається те, що першим записало рядок, повільне — 422, і його файл прибрано.
func TestOfTwoUploadsRacingForTheLastSlotTheEarlierOneStays(t *testing.T) {
	p := newPhotoRace(t)
	for i := range 4 {
		p.upload(fmt.Sprintf("p%d.png", i)).AssertCreated()
	}

	parallelDone := false
	defer submissions.SetAfterPhotoStored(func(ctx context.Context, _ models.Answer) {
		if parallelDone {
			return
		}
		parallelDone = true
		p.upload("parallel.png").AssertCreated()
	})()

	p.upload("slow.png").AssertUnprocessable().AssertJSONPath("errors.file.0", "A problem can have at most 5 photos.")

	photos := p.photos()
	if len(photos) != 5 || photos[4].OriginalName != "parallel.png" {
		t.Fatalf("photos = %d, last = %q", len(photos), photos[len(photos)-1].OriginalName)
	}
	if n := p.files(); n != 5 {
		t.Fatalf("photo files = %d, want 5", n)
	}
}
