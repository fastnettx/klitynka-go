// Package freelearning — відкриті курси «Шкільної програми» (G17): відкриті курси, у які учень вступає
// сам, і місячний ліміт робіт, які перевіряє людина. Автоперевірка ліміту не має.
// PHP-відповідника немає.
package freelearning

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/input"
	"app/models"
	"app/settings"
)

const (
	enabledKey = "free_learning_enabled"
	limitKey   = "free_reviews_per_month"

	// DefaultLimit — ручних перевірок на учня на календарний місяць, доки адміністратор
	// не задав свого числа.
	DefaultLimit = 4
	// MaxLimit — стеля для поля в адмінці.
	MaxLimit = 30
)

var kyiv = mustLoadLocation("Europe/Kyiv")

func mustLoadLocation(name string) *time.Location {
	location, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}

	return location
}

// Enabled — чи відкритий розділ: сторінка /school і вступ у відкриті курси. Вимкнення
// нікого з курсів не виганяє й черги перевірки не ховає — зупиняє лише нові вступи.
func Enabled(ctx context.Context) (bool, error) {
	return settings.Flag(ctx, enabledKey, true)
}

// SetEnabled вмикає або вимикає розділ.
func SetEnabled(ctx context.Context, enabled bool) error {
	return settings.SaveFlag(ctx, enabledKey, enabled)
}

// Limit — скільки робіт на місяць учневі перевіряє людина. 0 — лише автоперевірка.
func Limit(ctx context.Context) (int, error) {
	value, ok, err := settings.Get(ctx, limitKey)
	if err != nil || !ok {
		return DefaultLimit, err
	}
	limit, err := strconv.Atoi(value)
	if err != nil || limit < 0 {
		return DefaultLimit, nil
	}

	return limit, nil
}

// SetLimit задає місячний ліміт.
func SetLimit(ctx context.Context, limit int) error {
	if limit < 0 || limit > MaxLimit {
		return input.Invalid("limit", "The monthly limit must be between 0 and 30.")
	}

	return settings.Save(ctx, limitKey, strconv.Itoa(limit))
}

// monthStart — перша мить календарного місяця за Києвом.
func monthStart(now time.Time) time.Time {
	local := now.In(kyiv)

	return time.Date(local.Year(), local.Month(), 1, 0, 0, 0, 0, kyiv)
}

// Usage — ліміт учня цього місяця.
type Usage struct {
	Used  int `json:"used"`
	Limit int `json:"limit"`
	// ResetsAt — коли лічильник обнулиться (1 число наступного місяця за Києвом).
	ResetsAt time.Time `json:"resets_at"`
}

// Left — скільки ручних перевірок лишилося.
func (u Usage) Left() int { return max(u.Limit-u.Used, 0) }

// UsageOf — скільки ручних перевірок учень використав цього місяця в усіх відкритих
// курсах разом. Рахуються перші спроби, прийняті на перевірку: робота, повернена на
// доопрацювання, вдруге ліміт не витрачає.
func UsageOf(ctx context.Context, studentID int64) (Usage, error) {
	limit, err := Limit(ctx)
	if err != nil {
		return Usage{}, err
	}
	start := monthStart(date.Now(ctx))
	used, err := db.Table("submissions").
		WhereEq("student_id", studentID).
		WhereEq("free_review", models.FreeReviewCounted).
		// Доопрацювання вже прийнятої роботи теж має позначку counted, але ліміт
		// удруге не витрачає: рахуємо лише першу прийняту спробу завдання.
		WhereRaw(`not exists (select 1 from submissions p
			where p.assignment_id = submissions.assignment_id and p.student_id = submissions.student_id
			and p.attempt < submissions.attempt and p.free_review = 'counted')`).
		// Час у базі — UTC без зони: київську північ передаємо вже в UTC, інакше
		// перші години місяця випали б з обох місяців.
		Where("submitted_at", ">=", start.UTC()).
		Count(ctx)
	if err != nil {
		return Usage{}, err
	}

	return Usage{Used: int(used), Limit: limit, ResetsAt: start.AddDate(0, 1, 0)}, nil
}

// Reserve вирішує під час здачі, чи піде робота відкритого курсу на ручну перевірку:
// models.FreeReviewCounted або FreeReviewSkippedLimit. Викликати в транзакції здачі:
// замок на учня тримається до коміту, тож дві одночасні здачі ліміт не обійдуть.
func Reserve(ctx context.Context, studentID int64) (string, error) {
	// Замок-порадник, а не рядок users: порядок замків рядків (курс → завдання → здача)
	// лишається недоторканим.
	if _, err := db.Exec(ctx, "select pg_advisory_xact_lock(hashtext('free-review'), ?::int)", studentID%2147483647); err != nil {
		return "", err
	}
	usage, err := UsageOf(ctx, studentID)
	if err != nil {
		return "", err
	}
	if usage.Left() == 0 {
		return models.FreeReviewSkippedLimit, nil
	}

	return models.FreeReviewCounted, nil
}

// OpenCourse — відкритий курс на сторінці «Шкільна програма».
type OpenCourse struct {
	ID          int64          `json:"id"`
	Title       string         `json:"title"`
	Description *string        `json:"description"`
	Subject     models.Subject `json:"subject"`
	GradeLevel  *int16         `json:"grade_level"`
	// Joined — той, хто дивиться, уже в цьому курсі.
	Joined bool `json:"joined"`
}

// OpenCourses — активні відкриті курси; userID 0 — гість.
func OpenCourses(ctx context.Context, userID int64) ([]OpenCourse, error) {
	type row struct {
		ID          int64          `db:"id"`
		Title       string         `db:"title"`
		Description *string        `db:"description"`
		Subject     models.Subject `db:"subject"`
		GradeLevel  *int16         `db:"grade_level"`
		Joined      bool           `db:"joined"`
	}
	rows, err := db.Select[row](ctx, `select c.id, c.title, c.description, c.subject, c.grade_level,
			exists (select 1 from enrollments e where e.course_id = c.id and e.user_id = ?) as joined
		from courses c
		where c.is_open and c.status = ?
		order by c.grade_level nulls last, c.title, c.id`, userID, models.CourseActive)
	if err != nil {
		return nil, err
	}

	courses := make([]OpenCourse, len(rows))
	for i, r := range rows {
		courses[i] = OpenCourse(r)
	}

	return courses, nil
}

// ReviewersCount — скільки викладачів погодились перевіряти відкриті курси.
func ReviewersCount(ctx context.Context) (int, error) {
	count, err := db.Table("users").WhereEq("reviews_open_courses", true).WhereEq("is_active", true).Count(ctx)

	return int(count), err
}
