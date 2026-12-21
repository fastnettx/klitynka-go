// Package puzzles — розділ «Цікаві задачі» (G10): головоломки платформи, відповіді
// учнів, зірки, відзнаки, рейтинг курсу й бонусні заняття. PHP-еталона немає: правила —
// у docs/TUTORING_PLAN.md, «Цікаві задачі й головоломки».
package puzzles

import (
	"context"
	"encoding/json"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/problems"
	"app/attachments"
	"app/input"
	"app/models"
)

const (
	// MaxFigures — рисунків у головоломці не більше трьох, як у задачі банку.
	MaxFigures = 3
	// MinDifficulty, MaxDifficulty — складність і водночас кількість зірок.
	MinDifficulty = 1
	MaxDifficulty = 3
)

// Fields — поля головоломки з форми адмінки; AnswerSpec ще не перевірений.
type Fields struct {
	Title      string
	Statement  string
	Hint       *string
	Solution   *string
	AnswerType models.AnswerType
	AnswerSpec any
	Difficulty int16
}

func blankToNil(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}

	return &trimmed
}

// spec — answer_spec тими самими правилами, що й у банку задач; типи без
// автоперевірки (текст, фото) головоломці не підходять.
func (f Fields) spec() (json.RawMessage, error) {
	if !slices.Contains(models.PuzzleAnswerTypes, f.AnswerType) {
		return nil, input.Invalid("answer_type", "A puzzle must be checked automatically.")
	}

	return problems.ValidateAnswerSpec(f.AnswerType, f.AnswerSpec)
}

// Create — нова головоломка, завжди чернетка: учні побачать її після публікації.
func Create(ctx context.Context, authorID int64, fields Fields) (models.Puzzle, error) {
	spec, err := fields.spec()
	if err != nil {
		return models.Puzzle{}, err
	}

	puzzle := models.Puzzle{
		Title:      strings.TrimSpace(fields.Title),
		Statement:  strings.TrimSpace(fields.Statement),
		Hint:       blankToNil(fields.Hint),
		Solution:   blankToNil(fields.Solution),
		AnswerType: fields.AnswerType,
		AnswerSpec: db.JSON[json.RawMessage]{V: spec},
		Difficulty: fields.Difficulty,
		Status:     models.PuzzleDraft,
		CreatedBy:  &authorID,
	}

	return puzzle, model.Create(ctx, &puzzle)
}

// Update замінює всі поля. Відповідь опублікованої головоломки змінити можна (виправити
// помилку): уже зараховані розвʼязання й зірки не перераховуються.
func Update(ctx context.Context, puzzle *models.Puzzle, fields Fields) error {
	spec, err := fields.spec()
	if err != nil {
		return err
	}

	return model.Update(ctx, puzzle, db.Values{
		"title":       strings.TrimSpace(fields.Title),
		"statement":   strings.TrimSpace(fields.Statement),
		"hint":        blankToNil(fields.Hint),
		"solution":    blankToNil(fields.Solution),
		"answer_type": fields.AnswerType,
		"answer_spec": db.JSON[json.RawMessage]{V: spec},
		"difficulty":  fields.Difficulty,
	})
}

func lock(ctx context.Context, id int64) (models.Puzzle, error) {
	return model.Query[models.Puzzle]().WhereEq("id", id).LockForUpdate().First(ctx)
}

// SetStatus — опублікувати, сховати в архів або повернути з архіву. Назад у чернетку
// не можна: чернетку дозволено видаляти, а за опубліковану вже могли дати зірки.
// Дата публікації ставиться один раз — повернення з архіву не робить головоломку «новою».
func SetStatus(ctx context.Context, puzzle *models.Puzzle, status models.PuzzleStatus) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		locked, err := lock(ctx, puzzle.ID)
		if err != nil {
			return err
		}
		if locked.Status == status {
			return nil
		}
		if status == models.PuzzleDraft {
			return input.Invalid("status", "A published puzzle cannot become a draft again.")
		}
		if status == models.PuzzleArchived && locked.Status == models.PuzzleDraft {
			return input.Invalid("status", "Publish the puzzle first or delete the draft.")
		}

		values := db.Values{"status": status}
		if status == models.PuzzlePublished && locked.PublishedAt == nil {
			values["published_at"] = date.Now(ctx)
		}

		// Оновлюємо заблокований рядок: Update пише лише те, що відрізняється від
		// структури, а `puzzle` міг застаріти, поки чекали на замок.
		if err := model.Update(ctx, &locked, values); err != nil {
			return err
		}
		*puzzle = locked

		return nil
	})
}

// Delete — лише чернетку. Рисунки йдуть разом із нею, файли — після коміту.
func Delete(ctx context.Context, puzzle *models.Puzzle) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		locked, err := lock(ctx, puzzle.ID)
		if err != nil {
			return err
		}
		if locked.Status != models.PuzzleDraft {
			return input.Invalid("puzzle", "Only a draft can be deleted. Archive the puzzle instead.")
		}
		if err := attachments.DeleteOf(ctx, model.MorphName[models.Puzzle](),
			db.Table("puzzles").Select("id").WhereEq("id", puzzle.ID)); err != nil {
			return err
		}

		return model.Delete(ctx, &locked)
	})
}

// AddFigure додає рисунок у кінець — як problems.AddFigure: файл у сховище до
// транзакції, рядок — під замком головоломки, щоб не вийшло четвертого рисунка.
func AddFigure(ctx context.Context, puzzle *models.Puzzle, upload *web.Upload) (models.Attachment, error) {
	owner := attachments.Of[models.Puzzle](puzzle.ID)
	stored, err := attachments.Put(ctx, owner, models.CollectionFigures, upload)
	if err != nil {
		return models.Attachment{}, err
	}

	var figure models.Attachment
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := lock(ctx, puzzle.ID); err != nil {
			return err
		}
		count, err := attachments.Count(ctx, owner, models.CollectionFigures)
		if err != nil {
			return err
		}
		if count >= MaxFigures {
			return input.Invalid("file", "A puzzle can have at most 3 images.")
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

// DeleteFigure — лише рисунок саме цієї головоломки.
func DeleteFigure(ctx context.Context, puzzle *models.Puzzle, figure *models.Attachment) error {
	owner := attachments.Of[models.Puzzle](puzzle.ID)
	if figure.AttachableType != owner.Type || figure.AttachableID != owner.ID || figure.Collection != models.CollectionFigures {
		return input.Invalid("figure", "This image does not belong to the puzzle.")
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		return attachments.Delete(ctx, figure)
	})
}

func figuresOf(ctx context.Context, puzzleID int64) ([]attachments.Props, error) {
	files, err := attachments.List(ctx, attachments.Of[models.Puzzle](puzzleID), models.CollectionFigures)
	if err != nil {
		return nil, err
	}

	props := make([]attachments.Props, len(files))
	for i, file := range files {
		props[i] = attachments.ToProps(ctx, file)
	}

	return props, nil
}
