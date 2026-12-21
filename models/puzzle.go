package models

import (
	"encoding/json"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// Puzzle — головоломка розділу «Цікаві задачі»: одна на всю платформу, додає
// адміністратор. AnswerSpec, Hint і Solution у props учня потрапляють лише тоді, коли
// це дозволяють правила (підказка — після помилки, розвʼязок — після правильної
// відповіді), тому модель напряму в props не віддаємо.
type Puzzle struct {
	model.Model

	ID          int64                    `json:"id"`
	Title       string                   `json:"title"`
	Statement   string                   `json:"statement"`
	Hint        *string                  `json:"-"`
	Solution    *string                  `json:"-"`
	AnswerType  AnswerType               `json:"answer_type"`
	AnswerSpec  db.JSON[json.RawMessage] `json:"-"`
	Difficulty  int16                    `json:"difficulty"`
	Status      PuzzleStatus             `json:"status" db:",default"`
	PublishedAt *time.Time               `json:"published_at"`
	CreatedBy   *int64                   `json:"created_by"`
	CreatedAt   time.Time                `json:"created_at"`
	UpdatedAt   time.Time                `json:"updated_at"`
}

// PuzzleAttempt — одна відповідь учня на головоломку.
type PuzzleAttempt struct {
	model.Model

	ID        int64                    `json:"id"`
	PuzzleID  int64                    `json:"puzzle_id"`
	UserID    int64                    `json:"user_id"`
	Value     db.JSON[json.RawMessage] `json:"value"`
	IsCorrect bool                     `json:"is_correct"`
	CreatedAt time.Time                `json:"created_at"`
}

// PuzzleSolve — перша правильна відповідь учня: за неї дано зірки.
type PuzzleSolve struct {
	model.Model

	ID            int64     `json:"id"`
	PuzzleID      int64     `json:"puzzle_id"`
	UserID        int64     `json:"user_id"`
	Stars         int16     `json:"stars"`
	AttemptsCount int32     `json:"attempts_count"`
	SolvedAt      time.Time `json:"solved_at"`
}

// UserBadge — відзнака учня; перелік відзнак — у коді (actions/puzzles).
type UserBadge struct {
	model.Model

	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Badge     string    `json:"badge"`
	AwardedAt time.Time `json:"awarded_at"`
}

// BonusLesson — безкоштовне заняття за зірки: зароблено → проведено.
type BonusLesson struct {
	model.Model

	ID             int64      `json:"id"`
	UserID         int64      `json:"user_id"`
	StarsThreshold int32      `json:"stars_threshold"`
	EarnedAt       time.Time  `json:"earned_at"`
	RedeemedAt     *time.Time `json:"redeemed_at"`
	RedeemedBy     *int64     `json:"redeemed_by"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}
