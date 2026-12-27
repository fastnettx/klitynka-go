package nmt

import (
	"context"
	"time"

	"go.laravel.com/db"

	"app/models"
)

// Скільки останніх спроб показуємо: учневі на його сторінці й тим, хто дивиться на нього.
const (
	HistoryLimit = 100
	recentLimit  = 10
)

// HistoryItem — завершена спроба учня. Previous* — попередня спроба того самого тесту:
// бали різних тестів між собою не порівнюємо.
type HistoryItem struct {
	ID             int64              `json:"id"`
	TestID         int64              `json:"test_id"`
	Title          string             `json:"title"`
	Year           int16              `json:"year"`
	Kind           models.NmtTestKind `json:"kind"`
	FinishedAt     time.Time          `json:"finished_at"`
	Score          float64            `json:"score"`
	MaxScore       float64            `json:"max_score"`
	HasScale       bool               `json:"has_scale"`
	ScaledScore    *int16             `json:"scaled_score"`
	PreviousScore  *float64           `json:"previous_score"`
	PreviousScaled *int16             `json:"previous_scaled"`
}

// History — завершені спроби учня, від найновішої.
func History(ctx context.Context, studentID int64, limit int) ([]HistoryItem, error) {
	items, err := db.Select[HistoryItem](ctx, `select a.id, t.id as test_id, t.title, t.year, t.kind, a.finished_at,
		a.score::float8 as score, a.max_score::float8 as max_score, a.scale is not null as has_scale, a.scaled_score,
		(lag(a.score) over same_test)::float8 as previous_score, lag(a.scaled_score) over same_test as previous_scaled
		from nmt_attempts a join nmt_tests t on t.id = a.nmt_test_id
		where a.user_id = ? and a.finished_at is not null
		window same_test as (partition by a.nmt_test_id order by a.finished_at, a.id)
		order by a.finished_at desc, a.id desc limit ?`, studentID, limit)
	if items == nil {
		items = []HistoryItem{}
	}

	return items, err
}

// RecentOf — останні спроби учня для батьків і викладача; порожньо, якщо розділ вимкнено. Право
// бачити прогрес учня перевіряє той, хто викликає.
func RecentOf(ctx context.Context, studentID int64) ([]HistoryItem, error) {
	enabled, err := Enabled(ctx)
	if err != nil || !enabled {
		return nil, err
	}

	return History(ctx, studentID, recentLimit)
}
