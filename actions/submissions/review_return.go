package submissions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/attachments"
	"app/models"
)

// beforeAnswerCopy — лише для тестів (export_test.go): викликається перед копією
// кожної відповіді в нову спробу (n — номер копії від 1), щоб тест відтворив збій
// сховища посеред повернення.
var beforeAnswerCopy func(ctx context.Context, n int) error

// Return — ReturnSubmissionService, «Повернути на доопрацювання» (рішення замовника,
// розділ 8): ця спроба отримує статус `returned` і лишається з балами й нотатками
// як історія, а учень отримує нову спробу — чернетку з копією відповідей і фото,
// щоб виправити лише потрібне. Повертає повернену спробу; нова видна в її списку
// спроб.
//
// Порядок замків той самий, що в GradeByTeacher: курс (FOR SHARE, бо оцінка
// поверненої спроби читає шкалу) → завдання → здача → відповіді.
//
// Відкат прибирає рядки копій, але не самі файли у сховищі — їх прибираємо тут,
// зокрема й після паніки.
func Return(ctx context.Context, submissionID, reviewerID int64, marks []Mark) (returned models.Submission, err error) {
	var submission models.Submission
	var copied []string
	// Файли копій прибираємо і при помилці, і при паніці: db.Transaction відкочує
	// рядки й передає паніку далі, а файли в сховищі лишилися б без рядків.
	defer func() {
		if failure := recover(); failure != nil {
			attachments.RemoveFiles(ctx, copied...)
			panic(failure)
		}
		if err != nil {
			attachments.RemoveFiles(ctx, copied...)
		}
	}()

	err = db.Transaction(ctx, func(ctx context.Context) error {
		copied = nil
		if err := lockCourseShared(ctx, submissionID); err != nil {
			return err
		}
		var err error
		if submission, err = lock(ctx, submissionID); err != nil {
			return err
		}
		if err := assertReviewAllowed(ReturnBlockReason(ctx, &submission)); err != nil {
			return err
		}
		if err := applyMarks(ctx, &submission, marks); err != nil {
			return err
		}
		if err := Grade(ctx, &submission, &reviewerID, models.SubmissionReturned); err != nil {
			return err
		}

		next := models.Submission{
			AssignmentID: submission.AssignmentID,
			StudentID:    submission.StudentID,
			Status:       models.SubmissionInProgress,
			Attempt:      submission.Attempt + 1,
		}
		if err := model.Create(ctx, &next); err != nil {
			return err
		}

		answers, err := model.Query[models.Answer]().WhereEq("submission_id", submission.ID).OrderBy("id").Get(ctx)
		if err != nil {
			return err
		}
		for i, answer := range answers {
			if beforeAnswerCopy != nil {
				if err := beforeAnswerCopy(ctx, i+1); err != nil {
					return err
				}
			}
			duplicate := models.Answer{SubmissionID: next.ID, ProblemID: answer.ProblemID, Value: answer.Value}
			if err := model.Create(ctx, &duplicate); err != nil {
				return err
			}
			// Копія фото — окремий файл: видалення в новій спробі не чіпає історію.
			paths, err := attachments.CopyAll(ctx,
				attachments.Of[models.Answer](answer.ID), attachments.Of[models.Answer](duplicate.ID), models.CollectionPhotos)
			// Шляхи — одразу після копіювання, без повторного читання рядків: збій між
			// копіюванням і читанням лишив би файли поза списком на прибирання.
			copied = append(copied, paths...)
			if err != nil {
				return err
			}
		}

		returnedID, nextID := submission.ID, next.ID
		return db.AfterCommit(ctx, func(ctx context.Context) error {
			notifyReturned(ctx, returnedID, nextID)
			return nil
		})
	})

	return submission, err
}

// notifyReturned — місце сповіщення «Роботу повернуто» (SubmissionReturnedNotification):
// учневі, після коміту, з посиланням на нову спробу.
//
// TODO(G7): дзвіночок і лист — разом із рештою сповіщень класу.
var notifyReturned = func(ctx context.Context, returnedID, nextID int64) {}
