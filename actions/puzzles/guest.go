package puzzles

import (
	"context"
	"encoding/json"
	"math"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/notify"
	"app/answercheck"
	"app/input"
	"app/models"
)

// Гість розвʼязує головоломки без акаунта: спроби й розвʼязані головоломки живуть у
// його сесії, у базу нічого не пишеться. Коли гість реєструється чи входить учнем,
// розвʼязане переноситься в акаунт (Claim) — один раз, за звичайними правилами зірок,
// відзнак і бонусного заняття.

// GuestKey — ключ сесії з прогресом гостя.
const GuestKey = "guest_puzzles"

// maxGuestPuzzles — стеля записів у сесії: вона не має рости без меж.
const maxGuestPuzzles = 300

// maxGuestValue — довша відповідь у сесії не зберігається (у спробу піде null).
const maxGuestValue = 500

// GuestEntry — що гість зробив з однією головоломкою.
type GuestEntry struct {
	Attempts    int             `json:"a"`
	SolvedAt    *time.Time      `json:"s,omitempty"`
	LastWrongAt *time.Time      `json:"w,omitempty"`
	Value       json.RawMessage `json:"v,omitempty"`
}

// GuestProgress — прогрес гостя за id головоломки.
type GuestProgress map[int64]GuestEntry

// DecodeGuest читає прогрес із сесії; зіпсоване значення — порожній прогрес.
func DecodeGuest(raw string) GuestProgress {
	progress := GuestProgress{}
	if raw != "" {
		if err := json.Unmarshal([]byte(raw), &progress); err != nil {
			return GuestProgress{}
		}
	}

	return progress
}

// Encode — значення для сесії.
func (g GuestProgress) Encode() string {
	encoded, _ := json.Marshal(g)

	return string(encoded)
}

// Solved — id розвʼязаних головоломок.
func (g GuestProgress) Solved() []int64 {
	ids := []int64{}
	for id, entry := range g {
		if entry.SolvedAt != nil {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)

	return ids
}

// State — стан гостя щодо головоломки, у тій самій формі, що й в учня.
func (g GuestProgress) State(ctx context.Context, puzzle *models.Puzzle) State {
	entry := g[puzzle.ID]
	state := State{Attempts: entry.Attempts}
	if entry.SolvedAt != nil {
		state.IsSolved, state.Stars, state.SolvedAt = true, puzzle.Difficulty, entry.SolvedAt
		return state
	}
	if entry.LastWrongAt != nil {
		retryAt := entry.LastWrongAt.Add(Cooldown)
		if in := int(math.Ceil(retryAt.Sub(date.Now(ctx)).Seconds())); in > 0 {
			state.RetryAt, state.RetryIn = &retryAt, in
		}
	}

	return state
}

// Mark переносить «розвʼязано» гостя на картки списку.
func (g GuestProgress) Mark(cards []Card) {
	for i := range cards {
		cards[i].IsSolved = g[cards[i].ID].SolvedAt != nil
	}
}

// GuestSummary — зірки гостя: лише за головоломки, що й досі опубліковані. Відзнак
// у гостя немає — вони зʼявляться після реєстрації.
func GuestSummary(ctx context.Context, progress GuestProgress) (Summary, error) {
	summary := Summary{Badges: []OwnedBadge{}}
	solved := progress.Solved()
	if len(solved) == 0 {
		return summary, nil
	}

	difficulties, err := db.Table("puzzles").
		WhereIn("id", solved).
		WhereEq("status", models.PuzzlePublished).
		Pluck[int16](ctx, "difficulty")
	if err != nil {
		return summary, err
	}
	for _, difficulty := range difficulties {
		summary.Stars += int(difficulty)
	}
	summary.Solved = len(difficulties)

	return summary, nil
}

// SubmitGuest — відповідь гостя: та сама перевірка й та сама пауза після помилки, що
// й в учня, але запис — лише в прогрес, який обробник кладе в сесію.
func SubmitGuest(ctx context.Context, progress GuestProgress, puzzle *models.Puzzle, raw json.RawMessage) (Outcome, error) {
	outcome := Outcome{Badges: []Badge{}, Guest: true}

	value, err := answercheck.NormalizeAnswerValue(puzzle.AnswerType, puzzle.AnswerSpec.V, raw)
	if err != nil {
		return outcome, err
	}
	if value == nil {
		return outcome, input.Invalid("value", "Enter an answer.")
	}
	correct := answercheck.Check(puzzle.AnswerType, puzzle.AnswerSpec.V, value, false) == answercheck.Correct

	entry, known := progress[puzzle.ID]
	if entry.SolvedAt != nil {
		outcome.Correct = correct
		return outcome, nil
	}
	if puzzle.Status != models.PuzzlePublished {
		return outcome, input.Invalid("value", "This puzzle is no longer available.")
	}

	now := date.Now(ctx)
	if entry.LastWrongAt != nil && now.Before(entry.LastWrongAt.Add(Cooldown)) {
		return outcome, input.Invalid("value", "Wait a little before the next attempt.")
	}
	if !known && len(progress) >= maxGuestPuzzles {
		return outcome, input.Invalid("value", "Sign up to keep solving puzzles.")
	}

	entry.Attempts++
	outcome.Correct = correct
	if correct {
		entry.SolvedAt, entry.LastWrongAt = &now, nil
		if len(value) <= maxGuestValue {
			entry.Value = value
		}
		outcome.Stars = puzzle.Difficulty
	} else {
		entry.LastWrongAt = &now
	}
	progress[puzzle.ID] = entry

	return outcome, nil
}

// Claimed — що перенесено з сесії гостя в акаунт учня.
type Claimed struct {
	Stars       int
	Badges      []Badge
	BonusLesson bool
}

// Claim переносить розвʼязане гостем в акаунт учня: кожна ще опублікована й не
// розвʼязана в акаунті головоломка стає спробою й розвʼязанням із тими самими зірками,
// далі — відзнаки й бонусне заняття, як після звичайної відповіді. Повторний виклик
// нічого не додає: розвʼязане вже є в акаунті.
func Claim(ctx context.Context, userID int64, progress GuestProgress) (Claimed, error) {
	claimed := Claimed{Badges: []Badge{}}
	solved := progress.Solved()
	if len(solved) == 0 {
		return claimed, nil
	}
	// У порядку розвʼязання: серія днів і «останнє розвʼязання» в рейтингу — як було.
	slices.SortFunc(solved, func(a, b int64) int {
		return progress[a].SolvedAt.Compare(*progress[b].SolvedAt)
	})

	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := lockSolver(ctx, userID); err != nil {
			return err
		}
		now := date.Now(ctx)

		published, err := model.Query[models.Puzzle]().
			WhereIn("id", solved).
			WhereEq("status", models.PuzzlePublished).
			Get(ctx)
		if err != nil {
			return err
		}
		puzzleByID := map[int64]models.Puzzle{}
		for _, puzzle := range published {
			puzzleByID[puzzle.ID] = puzzle
		}
		already, err := db.Table("puzzle_solves").
			WhereEq("user_id", userID).
			WhereIn("puzzle_id", solved).
			Pluck[int64](ctx, "puzzle_id")
		if err != nil {
			return err
		}

		for _, id := range solved {
			puzzle, ok := puzzleByID[id]
			if !ok || slices.Contains(already, id) {
				continue
			}
			entry := progress[id]
			solvedAt := *entry.SolvedAt
			if solvedAt.After(now) {
				solvedAt = now
			}
			value := entry.Value
			if len(value) == 0 {
				value = json.RawMessage("null")
			}
			// Невдалі спроби гостя й спроби учня в акаунті до входу — разом.
			earlier, err := db.Table("puzzle_attempts").WhereEq("puzzle_id", id).WhereEq("user_id", userID).Count(ctx)
			if err != nil {
				return err
			}

			if err := db.Table("puzzle_attempts").Insert(ctx, db.Values{
				"puzzle_id":  id,
				"user_id":    userID,
				"value":      db.JSON[json.RawMessage]{V: value},
				"is_correct": true,
				"created_at": now,
			}); err != nil {
				return err
			}
			if err := db.Table("puzzle_solves").Insert(ctx, db.Values{
				"puzzle_id":      id,
				"user_id":        userID,
				"stars":          puzzle.Difficulty,
				"attempts_count": max(entry.Attempts, 1) + earlier,
				"solved_at":      solvedAt,
			}); err != nil {
				return err
			}
			claimed.Stars += int(puzzle.Difficulty)
		}
		if claimed.Stars == 0 {
			return nil
		}

		if claimed.Badges, err = awardBadges(ctx, userID, now); err != nil {
			return err
		}
		bonusID, err := awardBonusLesson(ctx, userID, now)
		if err != nil || bonusID == 0 {
			return err
		}
		claimed.BonusLesson = true

		return db.AfterCommit(ctx, func(ctx context.Context) error {
			notify.BonusLessonEarned(ctx, bonusID)
			return nil
		})
	})

	return claimed, err
}

// Latest — найновіші опубліковані головоломки для лендінгу.
func Latest(ctx context.Context, limit int) ([]Card, error) {
	cards, err := Index(ctx, 0, Filter{Show: ShowAll})
	if err != nil {
		return nil, err
	}

	return cards[:min(len(cards), limit)], nil
}

// SitemapEntry — опублікована головоломка в карті сайту.
type SitemapEntry struct {
	ID        int64
	Title     string
	UpdatedAt time.Time
}

// Sitemap — усі опубліковані головоломки з датою останньої зміни.
func Sitemap(ctx context.Context) ([]SitemapEntry, error) {
	return db.Select[SitemapEntry](ctx,
		`select id, title, coalesce(updated_at, created_at, now()) as updated_at from puzzles where status = ? order by id`, models.PuzzlePublished)
}
