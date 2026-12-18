package submissions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/attachments"
	"app/input"
	"app/models"
)

// MaxPhotos — Answer::MAX_PHOTOS.
const MaxPhotos = 5

const tooManyPhotos = "A problem can have at most 5 photos."

// afterPhotoStored — лише для тестів (export_test.go): викликається, коли файл уже
// в сховищі, а рядка ще немає, — так тест відтворює «паралельну» здачу чи інше фото.
var afterPhotoStored func(ctx context.Context, answer models.Answer)

// AddPhoto — AddAnswerPhotoService: фото розвʼязку до задачі, до пʼяти.
//
// Файл до 10 МБ іде в сховище мережею, тож під замком здачі його не
// завантажуємо: інакше на весь цей час стояли б автозбереження учня й закриття
// завдання. Порядок такий: перевірка під замком → завантаження без замків →
// повторна перевірка й запис рядка під замком. Якщо за цей час здачу здали чи
// інше фото зайняло останнє місце, щойно завантажений файл прибирається.
//
// Рядок пишемо під замком здачі (у PHP — окремою транзакцією без замків і з
// підрахунком «за id не більше мого»): усі вставки й видалення фото однієї здачі
// йдуть по черзі, тож простого підрахунку досить — з двох завантажень на останнє
// місце лишається те, що першим дійшло до замка.
func AddPhoto(ctx context.Context, submissionID int64, problem *models.Problem, upload *web.Upload) (models.Attachment, error) {
	var answer models.Answer
	err := db.Transaction(ctx, func(ctx context.Context) error {
		submission, err := lock(ctx, submissionID)
		if err != nil {
			return err
		}
		if err := assertOpen(ctx, &submission); err != nil {
			return err
		}
		if err := assertProblemInAssignment(ctx, &submission, problem.ID); err != nil {
			return err
		}

		answer, _, err = model.FirstOrCreate[models.Answer](ctx,
			db.Values{"submission_id": submission.ID, "problem_id": problem.ID}, nil)
		if err != nil {
			return err
		}

		return assertRoom(ctx, answer)
	})
	if err != nil {
		return models.Attachment{}, err
	}

	stored, err := attachments.Put(ctx, attachments.Of[models.Answer](answer.ID), models.CollectionPhotos, upload)
	if err != nil {
		return models.Attachment{}, err
	}
	if afterPhotoStored != nil {
		afterPhotoStored(ctx, answer)
	}

	var photo models.Attachment
	err = db.Transaction(ctx, func(ctx context.Context) error {
		submission, err := lock(ctx, submissionID)
		if err != nil {
			return err
		}
		if err := assertOpen(ctx, &submission); err != nil {
			return err
		}
		if err := assertRoom(ctx, answer); err != nil {
			return err
		}

		if photo, err = stored.Record(ctx); err != nil {
			return err
		}

		// «У роботі» — лише коли фото справді додалось.
		return startWork(ctx, &submission)
	})
	if err != nil {
		// Учень має побачити справжню причину («вже здано», «не більше 5»); файл
		// прибирається, а помилка його видалення лише йде в лог.
		stored.Discard(ctx)
		return models.Attachment{}, err
	}

	return photo, nil
}

// assertRoom — є місце ще для одного фото. Викликати під замком здачі.
func assertRoom(ctx context.Context, answer models.Answer) error {
	count, err := attachments.Count(ctx, attachments.Of[models.Answer](answer.ID), models.CollectionPhotos)
	if err != nil {
		return err
	}
	if count >= MaxPhotos {
		return input.Invalid("file", tooManyPhotos)
	}

	return nil
}

// DeletePhoto — DeleteAnswerPhotoService. Права перевіряються на здачі, тож фото
// має належати відповіді саме цієї здачі й задачі — інакше підстановкою чужого id
// можна було б видалити чуже (404). Статус здачі назад не змінюється.
func DeletePhoto(ctx context.Context, submissionID, problemID int64, photo *models.Attachment) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		submission, err := lock(ctx, submissionID)
		if err != nil {
			return err
		}
		if err := assertOpen(ctx, &submission); err != nil {
			return err
		}

		answer, err := findAnswer(ctx, submission.ID, problemID)
		if err != nil {
			return err
		}
		owner := attachments.Of[models.Answer](0)
		belongs := answer != nil &&
			photo.AttachableType == owner.Type &&
			photo.AttachableID == answer.ID &&
			photo.Collection == models.CollectionPhotos
		if !belongs {
			return notFound()
		}

		return attachments.Delete(ctx, photo)
	})
}
