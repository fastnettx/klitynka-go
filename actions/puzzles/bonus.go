package puzzles

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/input"
	"app/models"
	"app/settings"
)

// Бонусне заняття: учень, що набрав задану кількість зірок, отримує безкоштовне
// заняття. Поріг задає адміністратор, один на платформу; 0 — бонус вимкнено. Розкладу й
// оплат система не веде, тож бонус — це запис «зароблено → проведено».

const (
	thresholdKey = "bonus_lesson_threshold"
	// DefaultThreshold — поріг, доки адміністратор не задав свій.
	DefaultThreshold = 50
	// MinThreshold — найменший увімкнений поріг: за одну головоломку дають щонайбільше
	// три зірки, тож менший поріг роздавав би заняття майже за кожну.
	MinThreshold = 5
	MaxThreshold = 10000
)

// Threshold — поточний поріг зірок; 0 — бонус вимкнено.
func Threshold(ctx context.Context) (int, error) {
	value, ok, err := settings.Get(ctx, thresholdKey)
	if err != nil {
		return 0, err
	}
	if !ok {
		return DefaultThreshold, nil
	}
	threshold, err := strconv.Atoi(value)
	if err != nil || threshold < 0 {
		return DefaultThreshold, nil
	}

	return threshold, nil
}

// SetThreshold — новий поріг. Зароблених бонусів зміна не забирає й нових заднім
// числом не додає: наступне заняття рахується від останнього заробленого.
func SetThreshold(ctx context.Context, threshold int) error {
	if threshold != 0 && (threshold < MinThreshold || threshold > MaxThreshold) {
		return input.Invalid("threshold", "Enter 0 to turn the bonus off, or a number from 5 to 10000.")
	}

	return settings.Save(ctx, thresholdKey, strconv.Itoa(threshold))
}

func starsOf(ctx context.Context, userID int64) (int, error) {
	totals, err := db.Select[int](ctx, `select coalesce(sum(stars), 0)::int from puzzle_solves where user_id = ?`, userID)
	if err != nil || len(totals) == 0 {
		return 0, err
	}

	return totals[0], nil
}

// lastMark — позначка зірок останнього заробленого заняття; від неї рахується наступне.
func lastMark(ctx context.Context, userID int64) (int, error) {
	marks, err := db.Select[int](ctx, `select coalesce(max(stars_threshold), 0)::int from bonus_lessons where user_id = ?`, userID)
	if err != nil || len(marks) == 0 {
		return 0, err
	}

	return marks[0], nil
}

// awardBonusLesson дає заняття, якщо зірок стало досить, і повертає його id (0 — ні).
// За раз — щонайбільше одне: після зменшення порога учень не отримає кілька занять
// одразу. Позначка стає найбільшою досягнутою, тож наступне — ще за поріг зірок.
// Викликати під замком учня, у транзакції розвʼязання.
func awardBonusLesson(ctx context.Context, userID int64, now time.Time) (int64, error) {
	threshold, err := Threshold(ctx)
	if err != nil || threshold == 0 {
		return 0, err
	}
	stars, err := starsOf(ctx, userID)
	if err != nil {
		return 0, err
	}
	last, err := lastMark(ctx, userID)
	if err != nil {
		return 0, err
	}
	if stars < last+threshold {
		return 0, nil
	}

	mark := last + threshold*((stars-last)/threshold)
	ids, err := db.Select[int64](ctx,
		`insert into bonus_lessons (user_id, stars_threshold, earned_at) values (?, ?, ?) returning id`,
		userID, mark, now)
	if err != nil || len(ids) == 0 {
		return 0, err
	}

	return ids[0], nil
}

// Redeem — «Проведено»: хто й коли відмітив. Повторна відмітка нічого не змінює.
func Redeem(ctx context.Context, bonus *models.BonusLesson, byUserID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		locked, err := model.Query[models.BonusLesson]().WhereEq("id", bonus.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if locked.RedeemedAt != nil {
			return nil
		}

		return model.Update(ctx, &locked, db.Values{"redeemed_at": date.Now(ctx), "redeemed_by": byUserID})
	})
}

// BonusProgress — шлях учня до наступного заняття.
type BonusProgress struct {
	// Threshold — поріг платформи; 0 — бонус вимкнено.
	Threshold int `json:"threshold"`
	// NextAt — на скількох зірках буде наступне заняття; Remaining — скільки лишилось.
	NextAt    int `json:"next_at"`
	Remaining int `json:"remaining"`
	// Lessons — зароблені заняття, нові першими.
	Lessons []BonusLessonRow `json:"lessons"`
}

// BonusLessonRow — заняття в списку: учня показуємо лише персоналу.
type BonusLessonRow struct {
	ID             int64      `json:"id"`
	StarsThreshold int        `json:"stars_threshold"`
	EarnedAt       time.Time  `json:"earned_at"`
	RedeemedAt     *time.Time `json:"redeemed_at"`
	StudentID      int64      `json:"student_id,omitzero"`
	StudentName    string     `json:"student_name,omitzero"`
	StudentEmail   string     `json:"student_email,omitzero"`
}

// BonusOf — прогрес учня до заняття й зароблені ним заняття.
func BonusOf(ctx context.Context, userID int64, stars int) (BonusProgress, error) {
	progress := BonusProgress{Lessons: []BonusLessonRow{}}

	threshold, err := Threshold(ctx)
	if err != nil {
		return progress, err
	}
	progress.Threshold = threshold

	rows, err := db.Select[BonusLessonRow](ctx,
		`select id, stars_threshold, earned_at, redeemed_at from bonus_lessons
		 where user_id = ? order by earned_at desc, id desc`, userID)
	if err != nil {
		return progress, err
	}
	if rows != nil {
		progress.Lessons = rows
	}

	if threshold > 0 {
		last := 0
		for _, row := range rows {
			last = max(last, row.StarsThreshold)
		}
		progress.NextAt = last + threshold
		progress.Remaining = max(progress.NextAt-stars, 0)
	}

	return progress, nil
}

const bonusSelect = `select b.id, b.stars_threshold, b.earned_at, b.redeemed_at,
	u.id as student_id, u.name as student_name, u.email as student_email
	from bonus_lessons b join users u on u.id = b.user_id`

// CourseBonusLessons — заняття, зароблені учнями курсу: спершу ті, що чекають.
func CourseBonusLessons(ctx context.Context, courseID int64) ([]BonusLessonRow, error) {
	rows, err := db.Select[BonusLessonRow](ctx, bonusSelect+`
		where b.user_id in (select user_id from enrollments where course_id = ? and role = ?)
		order by (b.redeemed_at is not null), b.earned_at desc, b.id desc`,
		courseID, models.EnrollmentStudent)
	if err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []BonusLessonRow{}
	}

	return rows, nil
}

// AllBonusLessons — усі заняття платформи для адмінки: спершу ті, що чекають.
// pendingOnly — лише не проведені.
func AllBonusLessons(ctx context.Context, pendingOnly bool) ([]BonusLessonRow, error) {
	query := bonusSelect
	if pendingOnly {
		query += ` where b.redeemed_at is null`
	}
	rows, err := db.Select[BonusLessonRow](ctx, query+` order by (b.redeemed_at is not null), b.earned_at desc, b.id desc limit 500`)
	if err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []BonusLessonRow{}
	}

	return rows, nil
}

// PendingBonusLessonsCount — лічильник меню адмінки: зароблені й ще не проведені.
func PendingBonusLessonsCount(ctx context.Context) (int, error) {
	return db.Table("bonus_lessons").WhereNull("redeemed_at").Count(ctx)
}
