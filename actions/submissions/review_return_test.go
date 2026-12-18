package submissions_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	"app/actions/submissions"
	"app/models"
)

// test_failed_return_leaves_no_copied_photo_files: фото першої відповіді вже
// скопійоване, а на другій відповіді повернення падає — уся транзакція
// відкочується, і скопійованих файлів у сховищі не лишається.
func TestFailedReturnLeavesNoCopiedPhotoFiles(t *testing.T) {
	p := newPhotoRace(t)
	ctx := p.client.Context()
	second := models.Problem{
		OwnerID: p.problem.OwnerID, Subject: models.SubjectAlgebra, Statement: "Ще один розвʼязок.",
		AnswerType: models.AnswerFile, AnswerSpec: db.JSON[json.RawMessage]{V: json.RawMessage(`{}`)},
		DefaultPoints: 5, Tags: db.JSON[[]string]{V: []string{}},
	}
	mustCreate(t, ctx, &second)
	mustCreate(t, ctx, &models.AssignmentProblem{AssignmentID: p.submission.AssignmentID, ProblemID: second.ID, Position: 1, Points: 5})
	if _, err := db.Table("assignments").WhereEq("id", p.submission.AssignmentID).Update(ctx, db.Values{"attempts_limit": 2}); err != nil {
		t.Fatal(err)
	}

	p.upload("хід.png").AssertCreated()
	path := fmt.Sprintf("/submissions/%d/answers/%d/photos", p.submission.ID, second.ID)
	p.client.NewBrowser().ActingAs(&p.student).WithHeader("Accept", "application/json").
		Upload(path, nil, webtest.FakeImage("file", "хід.png", 2, 2)).AssertCreated()
	if _, err := submissions.Submit(ctx, p.submission.ID); err != nil {
		t.Fatal(err)
	}
	before := allPhotoFiles(t, ctx)
	if len(before) != 2 {
		t.Fatalf("photo files before = %d, want 2", len(before))
	}

	failure := errors.New("Сховище недоступне.")
	defer submissions.SetBeforeAnswerCopy(func(_ context.Context, n int) error {
		if n == 2 {
			return failure
		}
		return nil
	})()

	if _, err := submissions.Return(ctx, p.submission.ID, p.student.ID, nil); !errors.Is(err, failure) {
		t.Fatalf("return error = %v, want %v", err, failure)
	}

	if got := p.client.Find[models.Submission](p.submission.ID).Status; got == models.SubmissionReturned {
		t.Fatalf("status = %s, want unchanged", got)
	}
	attempts, err := db.Table("submissions").WhereEq("assignment_id", p.submission.AssignmentID).
		WhereEq("student_id", p.student.ID).Count(ctx)
	if err != nil || attempts != 1 {
		t.Fatalf("attempts = %d (%v), want 1", attempts, err)
	}
	if after := allPhotoFiles(t, ctx); !slices.Equal(after, before) {
		t.Fatalf("photo files after = %v, want %v", after, before)
	}
}

// Паніка посеред повернення (фото першої відповіді вже скопійоване): транзакція
// відкочується, паніка йде далі, а скопійованих файлів у сховищі не лишається.
func TestPanickingReturnLeavesNoCopiedPhotoFiles(t *testing.T) {
	p := newPhotoRace(t)
	ctx := p.client.Context()
	second := models.Problem{
		OwnerID: p.problem.OwnerID, Subject: models.SubjectAlgebra, Statement: "Ще один розвʼязок.",
		AnswerType: models.AnswerFile, AnswerSpec: db.JSON[json.RawMessage]{V: json.RawMessage(`{}`)},
		DefaultPoints: 5, Tags: db.JSON[[]string]{V: []string{}},
	}
	mustCreate(t, ctx, &second)
	mustCreate(t, ctx, &models.AssignmentProblem{AssignmentID: p.submission.AssignmentID, ProblemID: second.ID, Position: 1, Points: 5})
	if _, err := db.Table("assignments").WhereEq("id", p.submission.AssignmentID).Update(ctx, db.Values{"attempts_limit": 2}); err != nil {
		t.Fatal(err)
	}

	p.upload("хід.png").AssertCreated()
	path := fmt.Sprintf("/submissions/%d/answers/%d/photos", p.submission.ID, second.ID)
	p.client.NewBrowser().ActingAs(&p.student).WithHeader("Accept", "application/json").
		Upload(path, nil, webtest.FakeImage("file", "хід.png", 2, 2)).AssertCreated()
	if _, err := submissions.Submit(ctx, p.submission.ID); err != nil {
		t.Fatal(err)
	}
	before := allPhotoFiles(t, ctx)
	if len(before) != 2 {
		t.Fatalf("photo files before = %d, want 2", len(before))
	}

	defer submissions.SetBeforeAnswerCopy(func(_ context.Context, n int) error {
		if n == 2 {
			panic("збій посеред повернення")
		}
		return nil
	})()

	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("return did not panic")
			}
		}()
		_, _ = submissions.Return(ctx, p.submission.ID, p.student.ID, nil)
	}()

	if got := p.client.Find[models.Submission](p.submission.ID).Status; got == models.SubmissionReturned {
		t.Fatalf("status = %s, want unchanged", got)
	}
	attempts, err := db.Table("submissions").WhereEq("assignment_id", p.submission.AssignmentID).
		WhereEq("student_id", p.student.ID).Count(ctx)
	if err != nil || attempts != 1 {
		t.Fatalf("attempts = %d (%v), want 1", attempts, err)
	}
	if after := allPhotoFiles(t, ctx); !slices.Equal(after, before) {
		t.Fatalf("photo files after = %v, want %v", after, before)
	}
}

func allPhotoFiles(t *testing.T, ctx context.Context) []string {
	t.Helper()
	var files []string
	for file, err := range storage.Use("media").AllFiles(ctx, models.CollectionPhotos) {
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, file)
	}
	slices.Sort(files)

	return files
}
