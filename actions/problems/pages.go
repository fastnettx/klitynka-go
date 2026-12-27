package problems

import (
	"cmp"
	"context"
	"encoding/json"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"app/attachments"
	"app/models"
)

// Межі фільтрів списку — як IndexProblemRequest.
const (
	maxSearchLength = 100
	maxFilterTags   = 10
	maxTagLength    = 30
)

// Filter — фільтри банку з адреси сторінки. Недійсне значення (чужий предмет,
// складність 9) просто не фільтрує: адресу будує наша ж сторінка.
type Filter struct {
	Search     string            `json:"search"`
	Subject    models.Subject    `json:"subject"`
	AnswerType models.AnswerType `json:"answer_type"`
	Difficulty int16             `json:"difficulty,omitzero"`
	Tags       []string          `json:"tags"`
	Archived   bool              `json:"archived"`
}

// NewFilter прибирає недійсне: обрізає пробіли, порожні теги, задовгі значення.
func NewFilter(search, subject, answerType string, difficulty int, tags []string, archived bool) Filter {
	filter := Filter{Search: strings.TrimSpace(search), Archived: archived, Tags: []string{}}
	if utf8.RuneCountInString(filter.Search) > maxSearchLength {
		filter.Search = string([]rune(filter.Search)[:maxSearchLength])
	}
	if slices.Contains(models.Subjects, models.Subject(subject)) {
		filter.Subject = models.Subject(subject)
	}
	if slices.Contains(models.AnswerTypes, models.AnswerType(answerType)) {
		filter.AnswerType = models.AnswerType(answerType)
	}
	if difficulty >= 1 && difficulty <= 5 {
		filter.Difficulty = int16(difficulty)
	}
	for _, tag := range tags {
		tag = strings.TrimSpace(tag)
		if tag != "" && utf8.RuneCountInString(tag) <= maxTagLength && len(filter.Tags) < maxFilterTags {
			filter.Tags = append(filter.Tags, tag)
		}
	}

	return filter
}

// likePattern — `%`, `_` і сам `!` шукаються як звичайні символи (ESCAPE '!').
func likePattern(search string) string {
	return "%" + strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(search) + "%"
}

// Card — задача в списку банку; answer_locked тут немає (зайвий запит на кожну).
type Card struct {
	ID            int64               `json:"id"`
	Title         *string             `json:"title"`
	Subject       models.Subject      `json:"subject"`
	Statement     string              `json:"statement"`
	Solution      *string             `json:"solution"`
	AnswerType    models.AnswerType   `json:"answer_type"`
	AnswerSpec    json.RawMessage     `json:"answer_spec"`
	DefaultPoints int16               `json:"default_points"`
	Difficulty    *int16              `json:"difficulty"`
	Tags          []string            `json:"tags"`
	IsArchived    bool                `json:"is_archived"`
	ArchivedAt    *time.Time          `json:"archived_at"`
	Figures       []attachments.Props `json:"figures"`
	CreatedAt     time.Time           `json:"created_at"`
	UpdatedAt     time.Time           `json:"updated_at"`
}

// Detail — задача в редакторі: ще й чи заблокована відповідь.
type Detail struct {
	Card
	AnswerLocked bool `json:"answer_locked"`
}

// Правильна відповідь і розвʼязок у props — бо задачу бачать лише власник і
// адміністратор банку. Учням задачі віддає інша структура (G5).
func toCard(ctx context.Context, problem *models.Problem, figures []models.Attachment) Card {
	spec := problem.AnswerSpec.V
	if len(spec) == 0 || string(spec) == "[]" || string(spec) == "null" {
		spec = json.RawMessage("{}")
	}
	tags := problem.Tags.V
	if tags == nil {
		tags = []string{}
	}
	props := make([]attachments.Props, 0, len(figures))
	for _, figure := range figures {
		props = append(props, attachments.ToProps(ctx, figure))
	}

	return Card{
		ID:            problem.ID,
		Title:         problem.Title,
		Subject:       problem.Subject,
		Statement:     problem.Statement,
		Solution:      problem.Solution,
		AnswerType:    problem.AnswerType,
		AnswerSpec:    spec,
		DefaultPoints: problem.DefaultPoints,
		Difficulty:    problem.Difficulty,
		Tags:          tags,
		IsArchived:    problem.ArchivedAt != nil,
		ArchivedAt:    problem.ArchivedAt,
		Figures:       props,
		CreatedAt:     problem.CreatedAt,
		UpdatedAt:     problem.UpdatedAt,
	}
}

// Index — свої задачі (навіть адміністратор бачить лише свій банк), нові першими.
// Сторінка за останньою — порожній список зі справжнім last_page: сторінка сама
// перейде на останню.
func Index(ctx context.Context, ownerID int64, filter Filter, page pagination.Page) (*pagination.Paginator[Card], error) {
	query := model.Query[models.Problem]().WhereEq("owner_id", ownerID)
	if filter.Archived {
		query = query.WhereNotNull("archived_at")
	} else {
		query = query.WhereNull("archived_at")
	}
	if filter.Subject != "" {
		query = query.WhereEq("subject", filter.Subject)
	}
	if filter.Difficulty != 0 {
		query = query.WhereEq("difficulty", filter.Difficulty)
	}
	if filter.AnswerType != "" {
		query = query.WhereEq("answer_type", filter.AnswerType)
	}
	if filter.Search != "" {
		pattern := likePattern(filter.Search)
		query = query.WhereRaw("(title ilike ? escape '!' or statement ilike ? escape '!')", pattern, pattern)
	}
	// Тег — точний збіг, з урахуванням регістру; кілька тегів — потрібні всі.
	for _, tag := range filter.Tags {
		query = query.WhereJSONContains("tags", tag)
	}

	problems, err := query.OrderByDesc("created_at").OrderByDesc("id").Paginate(ctx, page)
	if err != nil {
		return nil, err
	}

	figures, err := figuresOf(ctx, model.Keys(problems.Items()))
	if err != nil {
		return nil, err
	}

	return problems.Map[Card](func(problem models.Problem) Card {
		return toCard(ctx, &problem, figures[problem.ID])
	}), nil
}

func figuresOf(ctx context.Context, problemIDs []any) (map[int64][]models.Attachment, error) {
	byProblem := map[int64][]models.Attachment{}
	if len(problemIDs) == 0 {
		return byProblem, nil
	}

	figures, err := model.Query[models.Attachment]().
		WhereEq("attachable_type", model.MorphName[models.Problem]()).
		WhereIn("attachable_id", problemIDs).
		WhereEq("collection", models.CollectionFigures).
		OrderBy("position").OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, figure := range figures {
		byProblem[figure.AttachableID] = append(byProblem[figure.AttachableID], figure)
	}

	return byProblem, nil
}

// Show — задача для редактора з прапорцем answer_locked.
func Show(ctx context.Context, problem *models.Problem) (Detail, error) {
	figures, err := figuresOf(ctx, []any{problem.ID})
	if err != nil {
		return Detail{}, err
	}
	locked, err := IsInIssuedAssignment(ctx, problem.ID)
	if err != nil {
		return Detail{}, err
	}

	if !locked {
		if locked, err = IsLockedByNmtTest(ctx, problem.ID); err != nil {
			return Detail{}, err
		}
	}

	return Detail{Card: toCard(ctx, problem, figures[problem.ID]), AnswerLocked: locked}, nil
}

// Tags — усі теги свого банку (активні й архівні задачі) для фільтра й підказок.
// Різні написання лишаються окремо; порядок — за алфавітом без урахування регістру.
func Tags(ctx context.Context, ownerID int64) ([]string, error) {
	rows, err := model.Query[models.Problem]().WhereEq("owner_id", ownerID).Pluck[string](ctx, "tags")
	if err != nil {
		return nil, err
	}

	tags := []string{}
	seen := map[string]bool{}
	for _, row := range rows {
		var list []string
		if err := json.Unmarshal([]byte(row), &list); err != nil {
			return nil, err
		}
		for _, tag := range list {
			if !seen[tag] {
				seen[tag] = true
				tags = append(tags, tag)
			}
		}
	}
	slices.SortStableFunc(tags, func(a, b string) int {
		return cmp.Or(strings.Compare(strings.ToLower(a), strings.ToLower(b)), strings.Compare(a, b))
	})

	return tags, nil
}
