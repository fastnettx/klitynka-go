package puzzles

import (
	"context"
	"encoding/json"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/notify"
	"app/answercheck"
	"app/input"
	"app/models"
)

// Cooldown — пауза після неправильної відповіді на ту саму головоломку. Спроб без
// ліку, тож без паузи головоломку з вибором можна було б вгадати перебором.
const Cooldown = 30 * time.Second

// Outcome — що сталося після відповіді; сторінка показує це одразу.
type Outcome struct {
	Correct bool `json:"correct"`
	// Stars — скільки зірок дано саме зараз (0 — помилка або вже розвʼязано раніше).
	Stars int16 `json:"stars"`
	// Badges — щойно отримані відзнаки.
	Badges []Badge `json:"badges"`
	// BonusLesson — щойно зароблено безкоштовне заняття.
	BonusLesson bool `json:"bonus_lesson"`
	// Guest — відповів гість: зірки поки лише в його сесії.
	Guest bool `json:"guest"`
}

// lockSolver — замок рядка учня на час відповіді: дві одночасні правильні відповіді
// не дадуть зірки двічі, а дві головоломки, розвʼязані водночас, — одну відзнаку чи
// один бонус двічі. FOR NO KEY UPDATE не заважає вставкам, що посилаються на учня.
func lockSolver(ctx context.Context, userID int64) error {
	_, err := db.Select[int64](ctx, `select id from users where id = ? for no key update`, userID)

	return err
}

// Submit — відповідь учня на головоломку. Перша правильна дає зірки (за складністю),
// далі перевіряються відзнаки й бонусне заняття. Неправильна — запис спроби й пауза.
// Уже розвʼязану головоломку можна перевіряти скільки завгодно: нічого не записується.
func Submit(ctx context.Context, userID int64, puzzle *models.Puzzle, raw json.RawMessage) (Outcome, error) {
	outcome := Outcome{Badges: []Badge{}}

	value, err := answercheck.NormalizeAnswerValue(puzzle.AnswerType, puzzle.AnswerSpec.V, raw)
	if err != nil {
		return outcome, err
	}
	if value == nil {
		return outcome, input.Invalid("value", "Enter an answer.")
	}
	correct := answercheck.Check(puzzle.AnswerType, puzzle.AnswerSpec.V, value, false) == answercheck.Correct

	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := lockSolver(ctx, userID); err != nil {
			return err
		}
		now := date.Now(ctx)

		solved, err := db.Table("puzzle_solves").WhereEq("puzzle_id", puzzle.ID).WhereEq("user_id", userID).Exists(ctx)
		if err != nil {
			return err
		}
		if solved {
			outcome.Correct = correct
			return nil
		}

		// Архівну можна лише переглядати: нових зірок за неї вже не дають.
		status, err := db.Table("puzzles").WhereEq("id", puzzle.ID).Value[models.PuzzleStatus](ctx, "status")
		if err != nil {
			return err
		}
		if status != models.PuzzlePublished {
			return input.Invalid("value", "This puzzle is no longer available.")
		}

		retryAt, err := RetryAt(ctx, puzzle.ID, userID)
		if err != nil {
			return err
		}
		if retryAt != nil && now.Before(*retryAt) {
			return input.Invalid("value", "Wait a little before the next attempt.")
		}

		if err := db.Table("puzzle_attempts").Insert(ctx, db.Values{
			"puzzle_id":  puzzle.ID,
			"user_id":    userID,
			"value":      db.JSON[json.RawMessage]{V: value},
			"is_correct": correct,
			"created_at": now,
		}); err != nil {
			return err
		}
		outcome.Correct = correct
		if !correct {
			return nil
		}

		attempts, err := db.Table("puzzle_attempts").WhereEq("puzzle_id", puzzle.ID).WhereEq("user_id", userID).Count(ctx)
		if err != nil {
			return err
		}
		if err := db.Table("puzzle_solves").Insert(ctx, db.Values{
			"puzzle_id":      puzzle.ID,
			"user_id":        userID,
			"stars":          puzzle.Difficulty,
			"attempts_count": attempts,
			"solved_at":      now,
		}); err != nil {
			return err
		}
		outcome.Stars = puzzle.Difficulty

		outcome.Badges, err = awardBadges(ctx, userID, now)
		if err != nil {
			return err
		}

		bonusID, err := awardBonusLesson(ctx, userID, now)
		if err != nil {
			return err
		}
		if bonusID == 0 {
			return nil
		}
		outcome.BonusLesson = true

		return db.AfterCommit(ctx, func(ctx context.Context) error {
			notify.BonusLessonEarned(ctx, bonusID)
			return nil
		})
	})

	return outcome, err
}

// RetryAt — коли можна відповідати знову: остання відповідь неправильна — через
// Cooldown після неї; інакше nil.
func RetryAt(ctx context.Context, puzzleID, userID int64) (*time.Time, error) {
	last, err := model.Query[models.PuzzleAttempt]().
		WhereEq("puzzle_id", puzzleID).
		WhereEq("user_id", userID).
		OrderByDesc("created_at").OrderByDesc("id").
		First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if last.IsCorrect {
		return nil, nil
	}

	retryAt := last.CreatedAt.Add(Cooldown)

	return &retryAt, nil
}
