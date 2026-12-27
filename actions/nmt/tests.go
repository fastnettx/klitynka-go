package nmt

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/input"
	"app/models"
)

const (
	// MaxProblems — задач у тесті; у повному НМТ їх 22.
	MaxProblems = 50
	// MaxPoints — балів за одне завдання.
	MaxPoints = 20
	// MaxDuration — хвилин на тест.
	MaxDuration = 300
	bankLimit   = 30
)

// TestRow — тест у списку адмінки.
type TestRow struct {
	ID              int64              `json:"id"`
	Title           string             `json:"title"`
	Year            int16              `json:"year"`
	Kind            models.NmtTestKind `json:"kind"`
	TopicName       *string            `json:"topic_name"`
	DurationMinutes int16              `json:"duration_minutes"`
	IsOfficial      bool               `json:"is_official"`
	IsPublished     bool               `json:"is_published"`
	Problems        int                `json:"problems"`
	Points          int                `json:"points"`
	Attempts        int                `json:"attempts"`
}

// AdminIndex — усі тести: новіші роки першими, у році — спершу повні.
func AdminIndex(ctx context.Context) ([]TestRow, error) {
	rows, err := db.Select[TestRow](ctx, `select t.id, t.title, t.year, t.kind, topic.name as topic_name,
		t.duration_minutes, t.is_official, t.is_published,
		(select count(*) from nmt_test_problems tp where tp.nmt_test_id = t.id)::int as problems,
		(select coalesce(sum(tp.points), 0) from nmt_test_problems tp where tp.nmt_test_id = t.id)::int as points,
		(select count(*) from nmt_attempts a where a.nmt_test_id = t.id)::int as attempts
		from nmt_tests t left join nmt_topics topic on topic.id = t.nmt_topic_id
		order by t.year desc, t.kind, t.id desc`)
	if rows == nil {
		rows = []TestRow{}
	}

	return rows, err
}

// Fields — поля тесту з форми.
type Fields struct {
	Title           string
	Year            int16
	Kind            models.NmtTestKind
	TopicID         *int64
	DurationMinutes int16
	IsOfficial      bool
	Source          *string
}

// check: тематичному тесту потрібна тема, офіційному — джерело; у повного теми немає.
func (f *Fields) check(ctx context.Context) error {
	f.Title, f.Source = strings.TrimSpace(f.Title), blankToNil(f.Source)
	if f.IsOfficial && f.Source == nil {
		return input.Invalid("source", "Name the source of the official problems.")
	}
	if f.Kind == models.NmtFull {
		f.TopicID = nil
		return nil
	}
	if f.TopicID != nil {
		exists, err := db.Table("nmt_topics").WhereEq("id", *f.TopicID).Exists(ctx)
		if err != nil || exists {
			return err
		}
	}

	return input.Invalid("nmt_topic_id", "Choose the topic of the test.")
}

// Create — новий тест, завжди неопублікований і ще без задач.
func Create(ctx context.Context, authorID int64, fields Fields) (models.NmtTest, error) {
	if err := fields.check(ctx); err != nil {
		return models.NmtTest{}, err
	}
	test := models.NmtTest{
		Title: fields.Title, Year: fields.Year, Kind: fields.Kind, NmtTopicID: fields.TopicID,
		DurationMinutes: fields.DurationMinutes, IsOfficial: fields.IsOfficial, Source: fields.Source, CreatedBy: &authorID,
	}

	return test, model.Create(ctx, &test)
}

// lockEditable — тест під замком, якщо його ще можна міняти. Опублікований проходять
// учні, а за тестом зі спробами вже пораховано бали.
func lockEditable(ctx context.Context, id int64) (models.NmtTest, error) {
	test, err := model.Query[models.NmtTest]().WhereEq("id", id).LockForUpdate().First(ctx)
	if err != nil {
		return test, err
	}
	if test.IsPublished {
		return test, input.Invalid("test", "The test is published. Unpublish it to make changes.")
	}
	attempted, err := db.Table("nmt_attempts").WhereEq("nmt_test_id", id).Exists(ctx)
	if err != nil {
		return test, err
	}
	if attempted {
		return test, input.Invalid("test", "Students have already taken this test, so it cannot be changed or deleted.")
	}

	return test, nil
}

// Update міняє опис тесту.
func Update(ctx context.Context, test *models.NmtTest, fields Fields) error {
	if err := fields.check(ctx); err != nil {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		locked, err := lockEditable(ctx, test.ID)
		if err != nil {
			return err
		}

		return model.Update(ctx, &locked, db.Values{
			"title": fields.Title, "year": fields.Year, "kind": fields.Kind, "nmt_topic_id": fields.TopicID,
			"duration_minutes": fields.DurationMinutes, "is_official": fields.IsOfficial, "source": fields.Source,
		})
	})
}

// Delete прибирає тест; задачі лишаються в банку.
func Delete(ctx context.Context, test *models.NmtTest) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		locked, err := lockEditable(ctx, test.ID)
		if err != nil {
			return err
		}

		return model.Delete(ctx, &locked)
	})
}

// Item — задача в складі тесту; порядок — порядок у списку.
type Item struct {
	ProblemID int64
	Points    int16
	TopicID   *int64
}

// SetProblems замінює склад тесту. Додавати можна активні задачі свого банку з
// автоперевіркою; ті, що вже в тесті, лишаються, чиї б вони не були. Тема записується
// в саму задачу: вона одна для всіх тестів.
func SetProblems(ctx context.Context, test *models.NmtTest, userID int64, items []Item) error {
	ids := make([]int64, len(items))
	for i, item := range items {
		if slices.Contains(ids[:i], item.ProblemID) {
			return input.Invalid("problems", "Each problem can be added only once.")
		}
		ids[i] = item.ProblemID
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := lockEditable(ctx, test.ID); err != nil {
			return err
		}
		if len(ids) > 0 {
			allowed, err := db.Select[int64](ctx, `select p.id from problems p where p.id in (?) and p.answer_type in (?)
				and ((p.owner_id = ? and p.archived_at is null)
					or exists (select 1 from nmt_test_problems tp where tp.problem_id = p.id and tp.nmt_test_id = ?))`,
				db.In(ids), db.In(models.NmtAnswerTypes), userID, test.ID)
			if err != nil {
				return err
			}
			if err := lockProblems(ctx, ids); err != nil {
				return err
			}
			if len(allowed) != len(ids) {
				return input.Invalid("problems", "Add active problems with automatic checking from your own bank.")
			}
		}
		if err := checkTopics(ctx, items); err != nil {
			return err
		}

		return writeProblems(ctx, test.ID, items)
	})
}

// lockProblems блокує задачі за зростанням id: спільний порядок для всіх дій, інакше
// два тести з тими самими задачами чекали б одне на одного.
func lockProblems(ctx context.Context, ids []int64) error {
	_, err := db.Select[int64](ctx, `select id from problems where id in (?) order by id for update`, db.In(ids))

	return err
}

func checkTopics(ctx context.Context, items []Item) error {
	known, err := db.Table("nmt_topics").Pluck[int64](ctx, "id")
	if err != nil {
		return err
	}
	for _, item := range items {
		if item.TopicID != nil && !slices.Contains(known, *item.TopicID) {
			return input.Invalid("problems", "One of the topics no longer exists. Reload the page.")
		}
	}

	return nil
}

func writeProblems(ctx context.Context, testID int64, items []Item) error {
	if _, err := db.Table("nmt_test_problems").WhereEq("nmt_test_id", testID).Delete(ctx); err != nil {
		return err
	}
	for i, item := range items {
		row := models.NmtTestProblem{NmtTestID: testID, ProblemID: item.ProblemID, Position: int16(i + 1), Points: item.Points}
		if err := model.Create(ctx, &row); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, `update problems set nmt_topic_id = ? where id = ? and nmt_topic_id is distinct from ?`,
			item.TopicID, item.ProblemID, item.TopicID); err != nil {
			return err
		}
	}

	return nil
}

// SetPublished відкриває тест учням або ховає його. Опублікувати можна тест із задачами,
// які перевіряє система; повний — ще й зі шкалою його року, найбільший бал якої збігається
// з сумою балів. Тематичний переводити в шкалу 100–200 нічого: у нього лише відсоток.
func SetPublished(ctx context.Context, test *models.NmtTest, published bool) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := lockYear(ctx, test.Year); err != nil {
			return err
		}
		locked, err := model.Query[models.NmtTest]().WhereEq("id", test.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if published && !locked.IsPublished {
			if locked.Year != test.Year {
				return input.Invalid("test", "The test has just been changed. Reload the page.")
			}
			if err := checkReady(ctx, &locked); err != nil {
				return err
			}
		}

		return model.Update(ctx, &locked, db.Values{"is_published": published})
	})
}

func checkReady(ctx context.Context, test *models.NmtTest) error {
	// Замок на задачах: відповідь не зміниться між перевіркою й публікацією.
	items, err := db.Select[struct {
		Points     int
		AnswerType models.AnswerType
		Rows       int
	}](ctx, `select tp.points, p.answer_type, coalesce(jsonb_array_length(p.answer_spec::jsonb -> 'rows'), 1) as rows from nmt_test_problems tp join problems p on p.id = tp.problem_id
		where tp.nmt_test_id = ? order by p.id for update of p`, test.ID)
	if err != nil {
		return err
	}
	if len(items) == 0 {
		return input.Invalid("test", "Add at least one problem.")
	}
	total := 0
	for _, item := range items {
		if !slices.Contains(models.NmtAnswerTypes, item.AnswerType) {
			return input.Invalid("test", "Every problem of the test must be checked automatically.")
		}
		// Шкала знає лише цілі бали, а частковий бал ділиться порівну між рядками.
		if test.Kind == models.NmtFull && item.Points%item.Rows != 0 {
			return input.Invalid("test", "The points of a matching problem must be divisible by the number of its rows.")
		}
		total += item.Points
	}
	if test.Kind != models.NmtFull {
		return nil
	}

	scale, err := scaleOf(ctx, test.Year)
	if err != nil {
		return err
	}
	if scale == nil {
		return input.Invalid("test", "Add the score scale for the year of the test first.")
	}
	if MaxScore(scale.Points.V) != total {
		return input.Invalid("test", "The total score of the test must equal the maximum score of the scale.")
	}

	return nil
}

// ProblemRow — задача в складачі тесту. Умова потрібна, щоб упізнати задачу.
type ProblemRow struct {
	ID         int64             `json:"id"`
	Title      *string           `json:"title"`
	Statement  string            `json:"statement"`
	AnswerType models.AnswerType `json:"answer_type"`
	Points     int16             `json:"points"`
	TopicID    *int64            `json:"nmt_topic_id"`
}

// Detail — тест у формі адмінки.
type Detail struct {
	ID              int64              `json:"id"`
	Title           string             `json:"title"`
	Year            int16              `json:"year"`
	Kind            models.NmtTestKind `json:"kind"`
	TopicID         *int64             `json:"nmt_topic_id"`
	DurationMinutes int16              `json:"duration_minutes"`
	IsOfficial      bool               `json:"is_official"`
	Source          *string            `json:"source"`
	IsPublished     bool               `json:"is_published"`
	HasAttempts     bool               `json:"has_attempts"`
	// ScaleMax — найбільший бал шкали року; nil — шкали ще немає.
	ScaleMax  *int         `json:"scale_max"`
	Problems  []ProblemRow `json:"problems"`
	UpdatedAt time.Time    `json:"updated_at"`
}

// AdminShow — тест зі складом для редагування.
func AdminShow(ctx context.Context, test *models.NmtTest) (Detail, error) {
	detail := Detail{
		ID: test.ID, Title: test.Title, Year: test.Year, Kind: test.Kind, TopicID: test.NmtTopicID,
		DurationMinutes: test.DurationMinutes, IsOfficial: test.IsOfficial, Source: test.Source,
		IsPublished: test.IsPublished, UpdatedAt: test.UpdatedAt,
	}
	scale, err := scaleOf(ctx, test.Year)
	if err != nil {
		return detail, err
	}
	if scale != nil {
		detail.ScaleMax = new(MaxScore(scale.Points.V))
	}
	if detail.HasAttempts, err = db.Table("nmt_attempts").WhereEq("nmt_test_id", test.ID).Exists(ctx); err != nil {
		return detail, err
	}

	detail.Problems, err = db.Select[ProblemRow](ctx, `select p.id, p.title, p.statement, p.answer_type, tp.points,
		p.nmt_topic_id as topic_id from nmt_test_problems tp join problems p on p.id = tp.problem_id
		where tp.nmt_test_id = ? order by tp.position`, test.ID)
	if detail.Problems == nil {
		detail.Problems = []ProblemRow{}
	}

	return detail, err
}

// Bank — задачі, які можна додати: свої активні з автоперевіркою, новіші першими.
func Bank(ctx context.Context, userID int64, search string) ([]ProblemRow, error) {
	query := `select p.id, p.title, p.statement, p.answer_type, p.default_points as points, p.nmt_topic_id as topic_id
		from problems p where p.owner_id = ? and p.archived_at is null and p.answer_type in (?)`
	args := []any{userID, db.In(models.NmtAnswerTypes)}
	if search != "" {
		pattern := "%" + strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(search) + "%"
		tag, _ := json.Marshal([]string{search})
		query += ` and (p.title ilike ? escape '!' or p.statement ilike ? escape '!' or p.tags::jsonb @> ?::jsonb)`
		args = append(args, pattern, pattern, string(tag))
	}

	rows, err := db.Select[ProblemRow](ctx, query+` order by p.created_at desc, p.id desc limit ?`, append(args, bankLimit)...)
	if rows == nil {
		rows = []ProblemRow{}
	}

	return rows, err
}
