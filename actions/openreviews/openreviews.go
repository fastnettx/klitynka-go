// Package openreviews — спільна черга перевірки відкритих курсів (G17). Роботу бере
// будь-який підтверджений викладач, що погодився перевіряти; узята робота закріплена
// за ним на ClaimTTL, потім повертається в чергу. PHP-відповідника немає.
package openreviews

import (
	"context"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/input"
	"app/models"
	"app/policies"
)

const (
	// MaxClaims — скільки робіт одна людина тримає одночасно: щоб ніхто не «забрав»
	// усю чергу й не лишив учнів чекати.
	MaxClaims = 3

	alreadyTaken  = "Someone has already taken this work."
	tooManyClaims = "You already hold 3 works. Check or release one of them first."
	notInQueue    = "This work is no longer waiting for a check."
)

// Item — картка черги. Учня видно лише на імʼя: без прізвища, пошти й групи.
type Item struct {
	ID             int64          `json:"id"`
	Assignment     string         `json:"assignment"`
	Course         string         `json:"course"`
	Subject        models.Subject `json:"subject"`
	GradeLevel     *int16         `json:"grade_level"`
	Student        string         `json:"student"`
	Attempt        int16          `json:"attempt"`
	SubmittedAt    *time.Time     `json:"submitted_at"`
	UncheckedCount int            `json:"unchecked_count"`
	// Mine — роботу взяв той, хто дивиться; ClaimedUntil — доки вона за ним.
	Mine         bool       `json:"mine"`
	ClaimedUntil *time.Time `json:"claimed_until"`
}

// FirstName — імʼя без прізвища: перше слово того, як учень себе назвав.
func FirstName(name string) string {
	if parts := strings.Fields(name); len(parts) > 0 {
		return parts[0]
	}

	return "Учень"
}

// waiting — здана робота відкритого активного курсу, яка чекає балів людини.
// Здачі, не прийняті на ручну перевірку, оцінені одразу й сюди не потрапляють.
// Роботу, прийняту на перевірку (free_review), перевіряють і після того, як курс
// перестав бути відкритим: ліміт учень за неї вже віддав.
const waiting = ` from submissions s
	join assignments a on a.id = s.assignment_id
	join courses c on c.id = a.course_id
	join users u on u.id = s.student_id
	where (c.is_open or s.free_review is not null) and c.status = 'active' and s.status = 'submitted'`

// Queue — роботи, які можна взяти (вільні й ті, чиє закріплення сплило), і ті, що
// вже взяв цей користувач; свої — першими, далі — хто чекає найдовше.
func Queue(ctx context.Context, userID int64) ([]Item, error) {
	type row struct {
		ID          int64          `db:"id"`
		Assignment  string         `db:"assignment"`
		Course      string         `db:"course"`
		Subject     models.Subject `db:"subject"`
		GradeLevel  *int16         `db:"grade_level"`
		Student     string         `db:"student"`
		Attempt     int16          `db:"attempt"`
		SubmittedAt *time.Time     `db:"submitted_at"`
		Unchecked   int            `db:"unchecked"`
		ClaimedBy   *int64         `db:"claimed_by"`
		ClaimedAt   *time.Time     `db:"claimed_at"`
	}
	expired := date.Now(ctx).Add(-policies.OpenClaimTTL)
	rows, err := db.Select[row](ctx, `select s.id, a.title as assignment, c.title as course, c.subject, c.grade_level,
			u.name as student, s.attempt, s.submitted_at, s.claimed_by, s.claimed_at,
			(select count(*) from answers an where an.submission_id = s.id
				and an.auto_result = 'needs_review' and an.teacher_points is null) as unchecked`+waiting+`
			and (s.claimed_by is null or s.claimed_at < ? or s.claimed_by = ?)
			and s.student_id <> ?
		order by (s.claimed_by = ? and s.claimed_at >= ?) desc nulls last, s.submitted_at, s.id
		limit 200`, expired, userID, userID, userID, expired)
	if err != nil {
		return nil, err
	}

	items := make([]Item, len(rows))
	for i, r := range rows {
		items[i] = Item{
			ID: r.ID, Assignment: r.Assignment, Course: r.Course, Subject: r.Subject, GradeLevel: r.GradeLevel,
			Student: FirstName(r.Student), Attempt: r.Attempt, SubmittedAt: r.SubmittedAt, UncheckedCount: r.Unchecked,
		}
		if r.ClaimedBy != nil && *r.ClaimedBy == userID && r.ClaimedAt != nil && r.ClaimedAt.After(expired) {
			until := r.ClaimedAt.Add(policies.OpenClaimTTL)
			items[i].Mine, items[i].ClaimedUntil = true, &until
		}
	}

	return items, nil
}

// WaitingCount — скільки робіт чекає в черзі й ніким не взяті (для адмінки й зведення).
func WaitingCount(ctx context.Context) (int, error) {
	counts, err := db.Select[int](ctx, `select count(*)`+waiting+` and (s.claimed_by is null or s.claimed_at < ?)`,
		date.Now(ctx).Add(-policies.OpenClaimTTL))
	if err != nil || len(counts) == 0 {
		return 0, err
	}

	return counts[0], nil
}

type claimRow struct {
	ID        int64      `db:"id"`
	StudentID int64      `db:"student_id"`
	ClaimedBy *int64     `db:"claimed_by"`
	ClaimedAt *time.Time `db:"claimed_at"`
}

// lockWaiting блокує здачу, якщо вона досі чекає перевірки у відкритому курсі.
func lockWaiting(ctx context.Context, submissionID int64) (claimRow, error) {
	rows, err := db.Select[claimRow](ctx, `select s.id, s.student_id, s.claimed_by, s.claimed_at`+waiting+`
		and s.id = ? for update of s`, submissionID)
	if err != nil {
		return claimRow{}, err
	}
	if len(rows) == 0 {
		// Чи є така здача взагалі, не кажемо: чужі роботи для перевіряльника не існують.
		return claimRow{}, &web.Error{Status: http.StatusNotFound}
	}

	return rows[0], nil
}

// Claim — узяти роботу. Двоє одночасно: рядок здачі заблоковано, другий побачить, що
// роботу вже взято. Не більше MaxClaims робіт одночасно.
func Claim(ctx context.Context, user *models.User, submissionID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		// Спершу замок на самого перевіряльника: дві його одночасні заявки на різні
		// роботи інакше обидві побачили б «узято 2 з 3».
		if _, err := db.Exec(ctx, "select pg_advisory_xact_lock(hashtext('open-review-claim'), ?::int)", user.ID%2147483647); err != nil {
			return err
		}
		row, err := lockWaiting(ctx, submissionID)
		if err != nil {
			return err
		}
		now := date.Now(ctx)
		expired := now.Add(-policies.OpenClaimTTL)
		switch {
		case row.StudentID == user.ID:
			return &web.Error{Status: http.StatusNotFound}
		case row.ClaimedBy != nil && *row.ClaimedBy == user.ID && row.ClaimedAt.After(expired):
			return nil
		case row.ClaimedBy != nil && row.ClaimedAt != nil && row.ClaimedAt.After(expired):
			return input.Invalid("submission", alreadyTaken)
		}

		held, err := db.Select[int](ctx, `select count(*)`+waiting+` and s.claimed_by = ? and s.claimed_at >= ?`, user.ID, expired)
		if err != nil {
			return err
		}
		if len(held) > 0 && held[0] >= MaxClaims {
			return input.Invalid("submission", tooManyClaims)
		}

		_, err = db.Table("submissions").WhereEq("id", row.ID).Update(ctx, db.Values{"claimed_by": user.ID, "claimed_at": now})

		return err
	})
}

// Release — повернути взяту роботу в чергу. Лише свою й лише поки вона не перевірена.
func Release(ctx context.Context, user *models.User, submissionID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		row, err := lockWaiting(ctx, submissionID)
		if err != nil {
			return err
		}
		if row.ClaimedBy == nil || *row.ClaimedBy != user.ID {
			return input.Invalid("submission", notInQueue)
		}

		_, err = db.Table("submissions").WhereEq("id", row.ID).Update(ctx, db.Values{"claimed_by": nil, "claimed_at": nil})

		return err
	})
}

// ReleaseExpired знімає закріплення, що сплили: робота знову вільна, а колишній
// перевіряльник втрачає до неї доступ. Повертає, скільки робіт повернулося в чергу.
func ReleaseExpired(ctx context.Context) (int, error) {
	released, err := db.Table("submissions").
		WhereEq("status", models.SubmissionSubmitted).
		WhereNotNull("claimed_by").
		Where("claimed_at", "<", date.Now(ctx).Add(-policies.OpenClaimTTL)).
		Update(ctx, db.Values{"claimed_by": nil, "claimed_at": nil})

	return int(released), err
}
