package puzzles

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"go.laravel.com/db"

	"app/attachments"
	"app/models"
)

// AdminRow — головоломка в списку адмінки зі статистикою відповідей.
type AdminRow struct {
	ID          int64               `json:"id"`
	Title       string              `json:"title"`
	Difficulty  int16               `json:"difficulty"`
	AnswerType  models.AnswerType   `json:"answer_type"`
	Status      models.PuzzleStatus `json:"status"`
	StatusLabel string              `json:"status_label"`
	PublishedAt *time.Time          `json:"published_at"`
	CreatedAt   time.Time           `json:"created_at"`
	// Attempts — усі відповіді; Solvers — скільки учнів розвʼязали; Tried — скільки пробували.
	Attempts int `json:"attempts"`
	Solvers  int `json:"solvers"`
	Tried    int `json:"tried"`
}

// AdminIndex — усі головоломки, нові першими; пошук за назвою й умовою, фільтр статусу.
func AdminIndex(ctx context.Context, search string, status models.PuzzleStatus) ([]AdminRow, error) {
	query := `select p.id, p.title, p.difficulty, p.answer_type, p.status, p.published_at, p.created_at,
		(select count(*) from puzzle_attempts a where a.puzzle_id = p.id)::int as attempts,
		(select count(*) from puzzle_solves s where s.puzzle_id = p.id)::int as solvers,
		(select count(distinct a.user_id) from puzzle_attempts a where a.puzzle_id = p.id)::int as tried
		from puzzles p where true`
	args := []any{}
	if search != "" {
		pattern := "%" + strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(search) + "%"
		query += ` and (p.title ilike ? escape '!' or p.statement ilike ? escape '!')`
		args = append(args, pattern, pattern)
	}
	if status != "" {
		query += ` and p.status = ?`
		args = append(args, status)
	}

	rows, err := db.Select[AdminRow](ctx, query+` order by p.created_at desc, p.id desc`, args...)
	if err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []AdminRow{}
	}
	for i := range rows {
		rows[i].StatusLabel = rows[i].Status.Label()
	}

	return rows, nil
}

// Detail — головоломка у формі адмінки: з правильною відповіддю, підказкою й розвʼязком.
type Detail struct {
	ID          int64               `json:"id"`
	Title       string              `json:"title"`
	Statement   string              `json:"statement"`
	Hint        *string             `json:"hint"`
	Solution    *string             `json:"solution"`
	AnswerType  models.AnswerType   `json:"answer_type"`
	AnswerSpec  json.RawMessage     `json:"answer_spec"`
	Difficulty  int16               `json:"difficulty"`
	Status      models.PuzzleStatus `json:"status"`
	StatusLabel string              `json:"status_label"`
	Figures     []attachments.Props `json:"figures"`
}

// AdminShow — головоломка для редагування.
func AdminShow(ctx context.Context, puzzle *models.Puzzle) (Detail, error) {
	figures, err := figuresOf(ctx, puzzle.ID)
	if err != nil {
		return Detail{}, err
	}
	spec := puzzle.AnswerSpec.V
	if len(spec) == 0 || string(spec) == "null" {
		spec = json.RawMessage("{}")
	}

	return Detail{
		ID: puzzle.ID, Title: puzzle.Title, Statement: puzzle.Statement, Hint: puzzle.Hint, Solution: puzzle.Solution,
		AnswerType: puzzle.AnswerType, AnswerSpec: spec, Difficulty: puzzle.Difficulty,
		Status: puzzle.Status, StatusLabel: puzzle.Status.Label(), Figures: figures,
	}, nil
}
