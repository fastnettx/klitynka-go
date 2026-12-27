package models

import (
	"encoding/json"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

// NmtSection — розділ програми НМТ, до якого належить тема.
type NmtSection string

const (
	NmtAlgebra  NmtSection = "algebra"
	NmtGeometry NmtSection = "geometry"
)

// NmtSections — розділи по порядку.
var NmtSections = []NmtSection{NmtAlgebra, NmtGeometry}

// NmtTestKind — повний тест у форматі іспиту або короткий за однією темою.
type NmtTestKind string

const (
	NmtFull    NmtTestKind = "full"
	NmtByTopic NmtTestKind = "topic"
)

// NmtTestKinds — види тестів по порядку.
var NmtTestKinds = []NmtTestKind{NmtFull, NmtByTopic}

// NmtTopic — тема НМТ: за темами розкладається результат тесту.
type NmtTopic struct {
	model.Model

	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	Section   NmtSection `json:"section"`
	Position  int16      `json:"position"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// NmtTest — тест НМТ із задач банку; учні бачать лише опублікований.
type NmtTest struct {
	model.Model

	ID              int64       `json:"id"`
	Title           string      `json:"title"`
	Year            int16       `json:"year"`
	Kind            NmtTestKind `json:"kind"`
	NmtTopicID      *int64      `json:"nmt_topic_id"`
	DurationMinutes int16       `json:"duration_minutes"`
	IsOfficial      bool        `json:"is_official"`
	Source          *string     `json:"source"`
	IsPublished     bool        `json:"is_published"`
	NmtKey          *string     `json:"-"`
	CreatedBy       *int64      `json:"created_by"`
	CreatedAt       time.Time   `json:"created_at"`
	UpdatedAt       time.Time   `json:"updated_at"`
}

// NmtTestProblem — задача в тесті з місцем і балами.
type NmtTestProblem struct {
	model.Model

	ID        int64 `json:"id"`
	NmtTestID int64 `json:"nmt_test_id"`
	ProblemID int64 `json:"problem_id"`
	Position  int16 `json:"position"`
	Points    int16 `json:"points"`
}

// NmtScalePoint — рядок шкали: за Score тестових балів дають Result (100–200).
type NmtScalePoint struct {
	Score  int `json:"score"`
	Result int `json:"result"`
}

// NmtScale — шкала переведення балів року. Дані вносить адміністратор з офіційної
// таблиці; у коді їх немає.
type NmtScale struct {
	model.Model

	ID        int64                    `json:"id"`
	Year      int16                    `json:"year"`
	Source    *string                  `json:"source"`
	IsDemo    bool                     `json:"is_demo"`
	Points    db.JSON[[]NmtScalePoint] `json:"points"`
	CreatedAt time.Time                `json:"created_at"`
	UpdatedAt time.Time                `json:"updated_at"`
}

// NmtAttempt — спроба пройти тест: учня (UserID) або гостя (GuestKey з його куки).
// Відкрита, доки FinishedAt — nil; ScaledScore — бал 100–200, лише для повного тесту.
type NmtAttempt struct {
	model.Model

	ID          int64            `json:"id"`
	NmtTestID   int64            `json:"nmt_test_id"`
	UserID      *int64           `json:"-"`
	GuestKey    *string          `json:"-"`
	WithTimer   bool             `json:"with_timer"`
	StartedAt   time.Time        `json:"started_at"`
	FinishedAt  *time.Time       `json:"finished_at"`
	Score       *numeric.Decimal `json:"score"`
	MaxScore    *numeric.Decimal `json:"max_score"`
	ScaledScore *int16           `json:"scaled_score"`
	// Scale — копія шкали року на момент старту; nil — тест тематичний.
	Scale *db.JSON[[]NmtScalePoint] `json:"-"`
}

// NmtAttemptAnswer — відповідь на задачу спроби; Result і Points — після завершення.
type NmtAttemptAnswer struct {
	model.Model

	ID           int64                     `json:"id"`
	NmtAttemptID int64                     `json:"nmt_attempt_id"`
	ProblemID    int64                     `json:"problem_id"`
	Value        *db.JSON[json.RawMessage] `json:"value"`
	Result       *AnswerResult             `json:"result"`
	Points       *numeric.Decimal          `json:"points"`
}
