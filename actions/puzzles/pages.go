package puzzles

import (
	"context"
	"encoding/json"
	"math"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/attachments"
	"app/models"
)

// Filter — фільтри списку з адреси; недійсне значення просто не фільтрує.
type Filter struct {
	// Show — all | unsolved | solved.
	Show       string `json:"show"`
	Difficulty int16  `json:"difficulty,omitzero"`
}

const (
	ShowAll      = "all"
	ShowUnsolved = "unsolved"
	ShowSolved   = "solved"
)

// NewFilter прибирає недійсне.
func NewFilter(show string, difficulty int) Filter {
	filter := Filter{Show: ShowAll}
	if show == ShowUnsolved || show == ShowSolved {
		filter.Show = show
	}
	if difficulty >= MinDifficulty && difficulty <= MaxDifficulty {
		filter.Difficulty = int16(difficulty)
	}

	return filter
}

// Card — головоломка в списку: лише назва, складність і чи розвʼязана.
type Card struct {
	ID          int64      `json:"id"`
	Title       string     `json:"title"`
	Difficulty  int16      `json:"difficulty"`
	IsSolved    bool       `json:"is_solved"`
	IsArchived  bool       `json:"is_archived"`
	PublishedAt *time.Time `json:"published_at"`
	// Path — адреса з назвою (`/puzzles/15-nazva`); заповнюється після запиту.
	Path string `json:"path"`
}

// withPaths дописує адреси карток.
func withPaths(cards []Card) []Card {
	for i := range cards {
		cards[i].Path = Path(cards[i].ID, cards[i].Title)
	}

	return cards
}

// Index — опубліковані головоломки, нові першими. Учень бачить ще й архівні, які
// встиг розвʼязати: зірки за них лишились, тож і головоломка лишається в «Розвʼязаних».
func Index(ctx context.Context, userID int64, filter Filter) ([]Card, error) {
	query := `select p.id, p.title, p.difficulty, p.published_at,
		(s.id is not null) as is_solved, (p.status = ?) as is_archived
		from puzzles p
		left join puzzle_solves s on s.puzzle_id = p.id and s.user_id = ?
		where (p.status = ? or (p.status = ? and s.id is not null))`
	args := []any{models.PuzzleArchived, userID, models.PuzzlePublished, models.PuzzleArchived}

	switch filter.Show {
	case ShowUnsolved:
		query += ` and s.id is null`
	case ShowSolved:
		query += ` and s.id is not null`
	}
	if filter.Difficulty != 0 {
		query += ` and p.difficulty = ?`
		args = append(args, filter.Difficulty)
	}

	cards, err := db.Select[Card](ctx, query+` order by p.published_at desc nulls last, p.id desc`, args...)
	if err != nil {
		return nil, err
	}
	if cards == nil {
		cards = []Card{}
	}

	return withPaths(cards), nil
}

// OwnedBadge — відзнака в полиці учня: отримана чи ще ні.
type OwnedBadge struct {
	Badge
	AwardedAt *time.Time `json:"awarded_at"`
}

// Summary — зірки, розвʼязані головоломки й відзнаки учня.
type Summary struct {
	Stars  int          `json:"stars"`
	Solved int          `json:"solved"`
	Badges []OwnedBadge `json:"badges"`
}

// SummaryOf — підсумок учня для списку головоломок, профілю й кабінету батьків.
func SummaryOf(ctx context.Context, userID int64) (Summary, error) {
	summary := Summary{}

	var err error
	if summary.Stars, err = starsOf(ctx, userID); err != nil {
		return summary, err
	}
	if summary.Solved, err = db.Table("puzzle_solves").WhereEq("user_id", userID).Count(ctx); err != nil {
		return summary, err
	}

	owned, err := model.Query[models.UserBadge]().WhereEq("user_id", userID).Get(ctx)
	if err != nil {
		return summary, err
	}
	awardedAt := map[string]time.Time{}
	for _, badge := range owned {
		awardedAt[badge.Badge] = badge.AwardedAt
	}
	for _, badge := range Badges() {
		row := OwnedBadge{Badge: badge}
		if at, ok := awardedAt[badge.Key]; ok {
			row.AwardedAt = &at
		}
		summary.Badges = append(summary.Badges, row)
	}

	return summary, nil
}

// View — головоломка на сторінці розвʼязання. Правильної відповіді тут немає ніколи;
// підказка й розвʼязок зʼявляються лише тоді, коли це дозволено (див. Show).
type View struct {
	ID         int64               `json:"id"`
	Path       string              `json:"path"`
	Title      string              `json:"title"`
	Statement  string              `json:"statement"`
	AnswerType models.AnswerType   `json:"answer_type"`
	Options    *[]json.RawMessage  `json:"options"`
	Difficulty int16               `json:"difficulty"`
	IsArchived bool                `json:"is_archived"`
	Figures    []attachments.Props `json:"figures"`
	Hint       *string             `json:"hint"`
	Solution   *string             `json:"solution"`
}

// State — що учень уже зробив із головоломкою.
type State struct {
	IsSolved bool       `json:"is_solved"`
	Stars    int16      `json:"stars"`
	Attempts int        `json:"attempts"`
	SolvedAt *time.Time `json:"solved_at"`
	// RetryAt — коли можна відповідати знову після помилки; nil — можна вже.
	RetryAt *time.Time `json:"retry_at"`
	// RetryIn — те саме в секундах від моменту відповіді сервера: відлік у браузері
	// не має залежати від годинника пристрою.
	RetryIn int `json:"retry_in"`
}

// optionsOf — лише тексти варіантів, без позначки правильного.
func optionsOf(spec json.RawMessage) []json.RawMessage {
	var fields struct {
		Options []json.RawMessage `json:"options"`
	}
	_ = json.Unmarshal(spec, &fields)
	if fields.Options == nil {
		return []json.RawMessage{}
	}

	return fields.Options
}

// StateOf — стан учня щодо головоломки.
func StateOf(ctx context.Context, puzzleID, userID int64) (State, error) {
	state := State{}

	solve, err := model.Query[models.PuzzleSolve]().WhereEq("puzzle_id", puzzleID).WhereEq("user_id", userID).First(ctx)
	switch {
	case db.IsNotFound(err):
	case err != nil:
		return state, err
	default:
		state.IsSolved, state.Stars, state.SolvedAt = true, solve.Stars, &solve.SolvedAt
	}

	state.Attempts, err = db.Table("puzzle_attempts").WhereEq("puzzle_id", puzzleID).WhereEq("user_id", userID).Count(ctx)
	if err != nil {
		return state, err
	}
	if !state.IsSolved {
		if state.RetryAt, err = RetryAt(ctx, puzzleID, userID); err != nil {
			return state, err
		}
		if state.RetryAt != nil {
			state.RetryIn = max(int(math.Ceil(state.RetryAt.Sub(date.Now(ctx)).Seconds())), 0)
		}
	}

	return state, nil
}

// Show — головоломка для сторінки. Розвʼязок — учневі лише після правильної відповіді,
// підказка — після першої спроби; персонал (staff) бачить обидва одразу.
func Show(ctx context.Context, puzzle *models.Puzzle, state State, staff bool) (View, error) {
	figures, err := figuresOf(ctx, puzzle.ID)
	if err != nil {
		return View{}, err
	}

	view := View{
		ID:         puzzle.ID,
		Path:       Path(puzzle.ID, puzzle.Title),
		Title:      puzzle.Title,
		Statement:  puzzle.Statement,
		AnswerType: puzzle.AnswerType,
		Difficulty: puzzle.Difficulty,
		IsArchived: puzzle.Status == models.PuzzleArchived,
		Figures:    figures,
	}
	if puzzle.AnswerType == models.AnswerChoice || puzzle.AnswerType == models.AnswerMultiChoice {
		options := optionsOf(puzzle.AnswerSpec.V)
		view.Options = &options
	}
	if staff || state.IsSolved || state.Attempts > 0 {
		view.Hint = puzzle.Hint
	}
	if staff || state.IsSolved {
		view.Solution = puzzle.Solution
	}

	return view, nil
}

// NextUnsolved — найновіша опублікована головоломка, якої учень ще не розвʼязав
// (крім exceptID): кнопка «Наступна» й «Головоломка дня» на головній.
func NextUnsolved(ctx context.Context, userID, exceptID int64) (*Card, error) {
	cards, err := db.Select[Card](ctx,
		`select p.id, p.title, p.difficulty, p.published_at, false as is_solved, false as is_archived
		 from puzzles p
		 where p.status = ? and p.id <> ?
		 and not exists (select 1 from puzzle_solves s where s.puzzle_id = p.id and s.user_id = ?)
		 order by p.published_at desc nulls last, p.id desc limit 1`,
		models.PuzzlePublished, exceptID, userID)
	if err != nil || len(cards) == 0 {
		return nil, err
	}

	return &withPaths(cards)[0], nil
}

// LeaderboardRow — учень у рейтингу курсу.
type LeaderboardRow struct {
	Rank      int     `json:"rank"`
	UserID    int64   `json:"user_id"`
	Name      string  `json:"name"`
	AvatarURL *string `json:"avatar_url"`
	Stars     int     `json:"stars"`
	Solved    int     `json:"solved"`
}

// Leaderboard — учні курсу (групові й індивідуальні разом) за зірками. Зірки спільні на
// всю платформу, рейтинг — серед учнів одного курсу. Однакова кількість зірок — те саме
// місце; серед рівних вище той, хто набрав їх раніше.
func Leaderboard(ctx context.Context, courseID int64) ([]LeaderboardRow, error) {
	rows, err := db.Select[LeaderboardRow](ctx,
		`select u.id as user_id, u.name, u.avatar_url,
			coalesce(sum(s.stars), 0)::int as stars, count(s.id)::int as solved,
			(rank() over (order by coalesce(sum(s.stars), 0) desc))::int as rank
		 from enrollments e
		 join users u on u.id = e.user_id
		 left join puzzle_solves s on s.user_id = u.id
		 where e.course_id = ? and e.role = ?
		 group by u.id, u.name, u.avatar_url
		 order by stars desc, max(s.solved_at) asc nulls last, u.name, u.id`,
		courseID, models.EnrollmentStudent)
	if err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []LeaderboardRow{}
	}

	return rows, nil
}

// CourseRef — курс у перемикачі рейтингу.
type CourseRef struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

// CoursesOf — активні курси, де людина учень, викладач чи асистент: чий рейтинг вона
// може відкрити.
func CoursesOf(ctx context.Context, userID int64) ([]CourseRef, error) {
	rows, err := db.Select[CourseRef](ctx,
		`select c.id, c.title from courses c
		 join enrollments e on e.course_id = c.id
		 where e.user_id = ? and c.status = ?
		 order by c.title, c.id`, userID, models.CourseActive)
	if err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []CourseRef{}
	}

	return rows, nil
}
