package nmt

import (
	"context"
	"encoding/json"
	"math"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/problems"
	"app/attachments"
	"app/models"
)

// Card — опублікований тест у списку й на своїй сторінці. Best* — найкращий завершений
// результат того, хто дивиться; OpenAttemptID — спроба, яку можна продовжити.
type Card struct {
	ID              int64              `json:"id"`
	Title           string             `json:"title"`
	Year            int16              `json:"year"`
	Kind            models.NmtTestKind `json:"kind"`
	TopicName       *string            `json:"topic_name"`
	DurationMinutes int16              `json:"duration_minutes"`
	IsOfficial      bool               `json:"is_official"`
	Source          *string            `json:"source"`
	Problems        int                `json:"problems"`
	Points          int                `json:"points"`
	BestScore       *float64           `json:"best_score"`
	BestScaled      *int16             `json:"best_scaled"`
	OpenAttemptID   *int64             `json:"open_attempt_id"`
}

func cards(ctx context.Context, owner Owner, where string, args ...any) ([]Card, error) {
	now := date.Now(ctx).UTC()
	bindings := append([]any{owner.UserID, owner.GuestKey, now, owner.UserID, owner.GuestKey}, args...)
	rows, err := db.Select[Card](ctx, `select t.id, t.title, t.year, t.kind, topic.name as topic_name,
		t.duration_minutes, t.is_official, t.source,
		(select count(*) from nmt_test_problems tp where tp.nmt_test_id = t.id)::int as problems,
		(select coalesce(sum(tp.points), 0) from nmt_test_problems tp where tp.nmt_test_id = t.id)::int as points,
		best.score::float8 as best_score, best.scaled_score as best_scaled,
		(select a.id from nmt_attempts a where a.nmt_test_id = t.id and a.finished_at is null and `+ownedBy+`
			and (not a.with_timer or a.started_at + make_interval(mins => t.duration_minutes::int) > ?)
			order by a.id desc limit 1) as open_attempt_id
		from nmt_tests t left join nmt_topics topic on topic.id = t.nmt_topic_id
		left join lateral (select a.score, a.scaled_score from nmt_attempts a
			where a.nmt_test_id = t.id and a.finished_at is not null and `+ownedBy+`
			order by a.score desc, a.id desc limit 1) best on true
		where t.is_published `+where+`
		order by t.year desc, t.kind, topic.section, topic.position, t.id`, bindings...)
	if rows == nil {
		rows = []Card{}
	}

	return rows, err
}

// Index — опубліковані тести: новіші роки першими, у році — спершу повні.
func Index(ctx context.Context, owner Owner) ([]Card, error) {
	return cards(ctx, owner, "")
}

// Show — один опублікований тест; nil — такого немає.
func Show(ctx context.Context, owner Owner, testID int64) (*Card, error) {
	rows, err := cards(ctx, owner, "and t.id = ?", testID)
	if err != nil || len(rows) == 0 {
		return nil, err
	}

	return &rows[0], nil
}

// attemptItem — задача спроби з умовою, балами й збереженою відповіддю.
type attemptItem struct {
	ProblemID  int64
	Points     int16
	Statement  string
	AnswerType models.AnswerType
	AnswerSpec db.JSON[json.RawMessage]
	Value      *db.JSON[json.RawMessage]
}

func (i *attemptItem) value() json.RawMessage {
	if i.Value == nil {
		return nil
	}

	return i.Value.V
}

func itemsOf(ctx context.Context, attempt *models.NmtAttempt) ([]attemptItem, error) {
	return db.Select[attemptItem](ctx, `select tp.problem_id, tp.points, p.statement, p.answer_type, p.answer_spec, answer.value
		from nmt_test_problems tp join problems p on p.id = tp.problem_id
		left join nmt_attempt_answers answer on answer.problem_id = tp.problem_id and answer.nmt_attempt_id = ?
		where tp.nmt_test_id = ? order by tp.position`, attempt.ID, attempt.NmtTestID)
}

// TestRef — тест у шапці спроби й результату.
type TestRef struct {
	ID              int64              `json:"id"`
	Title           string             `json:"title"`
	Year            int16              `json:"year"`
	Kind            models.NmtTestKind `json:"kind"`
	DurationMinutes int16              `json:"duration_minutes"`
}

func refOf(test *models.NmtTest) TestRef {
	return TestRef{ID: test.ID, Title: test.Title, Year: test.Year, Kind: test.Kind, DurationMinutes: test.DurationMinutes}
}

// OpenAttempt — відкрита спроба. Правильних відповідей, розвʼязків, назв і тем задач тут
// немає: назва й тема можуть підказати.
type OpenAttempt struct {
	ID   int64   `json:"id"`
	Test TestRef `json:"test"`
	// SecondsLeft — скільки лишилось за годинником сервера; nil — без таймера.
	SecondsLeft *int `json:"seconds_left"`
	// LoadedAt — коли сторінку склав сервер (мс). За ним браузер упізнає копію, яку вже
	// показував: її дістала з історії кнопка «Назад».
	LoadedAt int64            `json:"loaded_at"`
	Problems []AttemptProblem `json:"problems"`
}

// AttemptProblem — задача відкритої спроби.
type AttemptProblem struct {
	ProblemID  int64              `json:"problem_id"`
	Points     int16              `json:"points"`
	Statement  string             `json:"statement"`
	AnswerType models.AnswerType  `json:"answer_type"`
	Options    *[]json.RawMessage `json:"options"`
	Rows       *[]json.RawMessage `json:"rows"`
	Value      json.RawMessage    `json:"value"`
}

// Figures — малюнки за id задачі: посилання живуть 15 хвилин, тож сторінка перечитує
// їх окремо від решти.
type Figures map[int64][]Figure

// Figure — малюнок без назви файла: вона буває підказкою.
type Figure struct {
	ID  int64   `json:"id"`
	URL *string `json:"url"`
}

// Current — спроба, як її бачить власник. Якщо час вийшов, спершу закриває її.
func Current(ctx context.Context, attempt models.NmtAttempt) (models.NmtAttempt, models.NmtTest, error) {
	test, err := model.Find[models.NmtTest](ctx, attempt.NmtTestID)
	if err != nil || attempt.FinishedAt != nil || !expired(&attempt, &test, date.Now(ctx)) {
		return attempt, test, err
	}
	attempt, err = Finish(ctx, attempt.ID)

	return attempt, test, err
}

// ShowOpen — сторінка відкритої спроби.
func ShowOpen(ctx context.Context, attempt *models.NmtAttempt, test *models.NmtTest) (OpenAttempt, Figures, error) {
	page := OpenAttempt{ID: attempt.ID, Test: refOf(test), LoadedAt: date.Now(ctx).UnixMilli(), Problems: []AttemptProblem{}}
	if deadline := Deadline(attempt, test); deadline != nil {
		page.SecondsLeft = new(max(0, int(math.Ceil(deadline.Sub(date.Now(ctx)).Seconds()))))
	}

	items, err := itemsOf(ctx, attempt)
	if err != nil {
		return page, nil, err
	}
	ids := make([]int64, len(items))
	for i, item := range items {
		ids[i] = item.ProblemID
		problem := AttemptProblem{
			ProblemID: item.ProblemID, Points: item.Points, Statement: item.Statement, AnswerType: item.AnswerType, Value: item.value(),
		}
		problem.Options, problem.Rows = problems.PublicSpec(item.AnswerType, item.AnswerSpec.V)
		page.Problems = append(page.Problems, problem)
	}

	figures, err := figuresOf(ctx, ids)

	return page, figures, err
}

func figuresOf(ctx context.Context, problemIDs []int64) (Figures, error) {
	figures := Figures{}
	if len(problemIDs) == 0 {
		return figures, nil
	}
	found, err := attachments.ListOf(ctx, model.MorphName[models.Problem](), problemIDs, models.CollectionFigures)
	if err != nil {
		return nil, err
	}
	for id, list := range found {
		for _, figure := range list {
			figures[id] = append(figures[id], Figure{ID: figure.ID, URL: attachments.URL(ctx, figure)})
		}
	}

	return figures, nil
}

// Result — підсумок завершеної спроби. Розбір за темами й задачами — етап В.
type Result struct {
	ID          int64     `json:"id"`
	Test        TestRef   `json:"test"`
	IsAvailable bool      `json:"is_available"`
	FinishedAt  time.Time `json:"finished_at"`
	Score       float64   `json:"score"`
	MaxScore    float64   `json:"max_score"`
	ScaledScore *int16    `json:"scaled_score"`
	// PassScore — з якого тестового бала починається шкала; nil — шкали немає.
	PassScore *int `json:"pass_score"`
}

// ShowResult — сторінка завершеної спроби.
func ShowResult(attempt *models.NmtAttempt, test *models.NmtTest) Result {
	result := Result{
		ID: attempt.ID, Test: refOf(test), IsAvailable: test.IsPublished, FinishedAt: *attempt.FinishedAt, ScaledScore: attempt.ScaledScore,
	}
	if attempt.Score != nil && attempt.MaxScore != nil {
		result.Score, result.MaxScore = attempt.Score.Float64(), attempt.MaxScore.Float64()
	}
	if attempt.Scale != nil && len(attempt.Scale.V) > 0 {
		result.PassScore = &attempt.Scale.V[0].Score
	}

	return result
}
