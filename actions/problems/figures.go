package problems

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/attachments"
	"app/input"
	"app/models"
)

// AddFigure додає рисунок у кінець. Файл іде в сховище до транзакції (повільний
// бакет не тримає замок), а рядок — під замком задачі, щоб два одночасні
// завантаження не дали четвертий рисунок. Не вдалося — файл прибираємо.
// Архівній задачі й задачі з виданого завдання рисунки додавати можна: учні
// побачать виправлену умову.
func AddFigure(ctx context.Context, problem *models.Problem, upload *web.Upload) (models.Attachment, error) {
	owner := attachments.Of[models.Problem](problem.ID)
	stored, err := attachments.Put(ctx, owner, models.CollectionFigures, upload)
	if err != nil {
		return models.Attachment{}, err
	}

	var figure models.Attachment
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := lock(ctx, problem.ID); err != nil {
			return err
		}

		count, err := attachments.Count(ctx, owner, models.CollectionFigures)
		if err != nil {
			return err
		}
		if count >= MaxFigures {
			return input.Invalid("file", "A problem can have at most 3 images.")
		}

		figure, err = stored.Record(ctx)
		return err
	})
	if err != nil {
		stored.Discard(ctx)
		return models.Attachment{}, err
	}

	return figure, nil
}

// DeleteFigure — лише рисунок саме цієї задачі: через свою задачу чужий файл не видалиш.
func DeleteFigure(ctx context.Context, problem *models.Problem, figure *models.Attachment) error {
	owner := attachments.Of[models.Problem](problem.ID)
	if figure.AttachableType != owner.Type || figure.AttachableID != owner.ID || figure.Collection != models.CollectionFigures {
		return input.Invalid("figure", "This image does not belong to the problem.")
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		return attachments.Delete(ctx, figure)
	})
}
