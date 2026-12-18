package notify

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/access"
	"app/mails"
	"app/models"
)

// Тижневий лист батькам (SendParentDigestsService). Належить неділі 18:00 за Києвом.
// Команда запускається щогодини й перевіряє кожного з батьків раз на тиждень:
// позначка `parent_digest_sent_at` не дає дублів при повторному запуску, а пропущений
// через простій сервера лист надсилається пізніше — але не пізніше ніж за дві доби,
// щоб не слати «тижневий підсумок» посеред наступного тижня.
const (
	digestPeriod   = 7 * 24 * time.Hour
	digestCatchUp  = 48 * time.Hour
	digestSendHour = 18
	digestChunk    = 100
)

var kyiv = mustLoadLocation("Europe/Kyiv")

func mustLoadLocation(name string) *time.Location {
	location, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}

	return location
}

// LatestDigestSlot — остання неділя 18:00 за Києвом, що вже настала.
func LatestDigestSlot(now time.Time) time.Time {
	local := now.In(kyiv)
	sunday := local.AddDate(0, 0, -int(local.Weekday()))
	slot := time.Date(sunday.Year(), sunday.Month(), sunday.Day(), digestSendHour, 0, 0, 0, kyiv)
	if slot.After(local) {
		slot = slot.AddDate(0, 0, -7)
	}

	return slot.UTC()
}

// ParentDigests — по кожній дитині оцінки за тиждень, пропущені за тиждень завдання й
// дедлайни наступного тижня. Лише курси, де дитина досі вчиться. Тиждень без жодної
// події — без листа. Лист вимикається в профілі батьків. Повертає, скільки листів
// поставлено в чергу.
func ParentDigests(ctx context.Context) (int, error) {
	now := date.Now(ctx)
	slot := LatestDigestSlot(now)
	if now.After(slot.Add(digestCatchUp)) {
		return 0, nil
	}

	sent := 0
	var after int64
	for {
		parents, err := model.Query[models.User]().
			WhereGt("id", after).
			WhereRaw(`id in (select user_roles.user_id from user_roles
				join roles on roles.id = user_roles.role_id where roles.name = ?)`, access.Parent).
			WhereRaw(`id in (select parent_id from parent_links where confirmed_at is not null)`).
			WhereRaw(`(parent_digest_sent_at is null or parent_digest_sent_at < ?)`, slot).
			OrderBy("id").
			Limit(digestChunk).
			Get(ctx)
		if err != nil {
			return sent, err
		}
		if len(parents) == 0 {
			return sent, nil
		}
		after = parents[len(parents)-1].ID

		for i := range parents {
			outcome, err := digestTo(ctx, &parents[i], now)
			if err != nil {
				return sent, err
			}
			// Невдалий лист не позначаємо: наступний запуск спробує ще раз.
			if outcome == digestFailed {
				continue
			}
			if _, err := model.Query[models.User]().WhereEq("id", parents[i].ID).
				Update(ctx, db.Values{"parent_digest_sent_at": now}); err != nil {
				return sent, err
			}
			if outcome == digestSent {
				sent++
			}
		}

		if len(parents) < digestChunk {
			return sent, nil
		}
	}
}

type digestOutcome int

const (
	digestNothing digestOutcome = iota
	digestSent
	digestFailed
)

func digestTo(ctx context.Context, parent *models.User, now time.Time) (digestOutcome, error) {
	if !WantsEmail(parent, models.EventWeeklyDigest) {
		return digestNothing, nil
	}

	children, err := model.Query[models.User]().
		Join("parent_links", "parent_links.student_id", "=", "users.id").
		WhereEq("parent_links.parent_id", parent.ID).
		WhereNotNull("parent_links.confirmed_at").
		OrderBy("parent_links.confirmed_at").
		OrderBy("users.id").
		Get(ctx)
	if err != nil {
		return digestNothing, err
	}

	summaries := []mails.DigestChild{}
	for i := range children {
		summary, err := summaryOf(ctx, &children[i], now)
		if err != nil {
			return digestNothing, err
		}
		if len(summary.Graded) > 0 || len(summary.Missed) > 0 || len(summary.Upcoming) > 0 {
			summaries = append(summaries, summary)
		}
	}
	if len(summaries) == 0 {
		return digestNothing, nil
	}

	// Збій постановки в чергу не зупиняє решту: лише потрапляє в лог. Збій самої
	// відправки ловить черга (SendParentDigest.Failed).
	if _, err := queue.Dispatch(ctx, SendParentDigest{ParentID: parent.ID, Children: summaries}); err != nil {
		report(ctx, fmt.Sprintf("queueing parent digest for user %d", parent.ID), err)

		return digestFailed, nil
	}

	return digestSent, nil
}

// visibleOf — здачі, які бачить сама дитина: видані завдання активних курсів, де вона
// досі вчиться.
func visibleOf(childID int64) *model.Builder[models.Submission] {
	return model.Query[models.Submission]().
		With("assignment.course").
		WhereEq("student_id", childID).
		WhereRaw(`exists (select 1 from assignments
			join courses on courses.id = assignments.course_id
			join enrollments on enrollments.course_id = courses.id
			where assignments.id = submissions.assignment_id
			and assignments.status in (?, ?)
			and courses.status = ?
			and enrollments.user_id = submissions.student_id and enrollments.role = ?)`,
			models.AssignmentPublished, models.AssignmentClosed, models.CourseActive, models.EnrollmentStudent)
}

func summaryOf(ctx context.Context, child *models.User, now time.Time) (mails.DigestChild, error) {
	from, until := now.Add(-digestPeriod), now.Add(digestPeriod)
	summary := mails.DigestChild{
		ID: child.ID, Name: child.Name,
		Graded: []mails.DigestItem{}, Missed: []mails.DigestItem{}, Upcoming: []mails.DigestItem{},
	}

	graded, err := visibleOf(child.ID).
		WhereEq("status", models.SubmissionGraded).
		WhereRaw("graded_at between ? and ?", from, now).
		OrderBy("graded_at").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return summary, err
	}
	for _, s := range graded {
		summary.Graded = append(summary.Graded, mails.DigestItem{
			Title: s.Assignment.Title, Course: s.Assignment.Course.Title, Grade12: s.Grade12,
		})
	}

	// Остання спроба кожного завдання, над якою дитина ще працює.
	working, err := visibleOf(child.ID).
		WhereRaw(`attempt = (select max(latest.attempt) from submissions latest
			where latest.assignment_id = submissions.assignment_id and latest.student_id = submissions.student_id)`).
		WhereIn("status", inWork).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return summary, err
	}
	working = slices.DeleteFunc(working, func(s models.Submission) bool { return s.Assignment.DueAt == nil })
	sort.SliceStable(working, func(i, j int) bool {
		return working[i].Assignment.DueAt.Before(*working[j].Assignment.DueAt)
	})

	for _, s := range working {
		assignment := s.Assignment
		due := *assignment.DueAt
		item := mails.DigestItem{Title: assignment.Title, Course: assignment.Course.Title, DueAt: &due}
		rework := s.Attempt > 1

		// Пропущене (SubmissionState::isMissed) за минулий тиждень.
		missed := !rework && now.After(due) && !assignment.AllowLate
		if missed && !due.Before(from) {
			summary.Missed = append(summary.Missed, item)
		}
		if !rework && assignment.Status == models.AssignmentPublished && due.After(now) && !due.After(until) {
			summary.Upcoming = append(summary.Upcoming, item)
		}
	}

	return summary, nil
}

// SendParentDigest — тижневий лист з черги. Дані — знімок на момент збору: лист про
// минулий тиждень не змінюється, поки чекає. Але поки чекав, батьки могли його
// вимкнути, а дитина — відвʼязати їх: відвʼязка діє одразу, і про таку дитину лист
// уже нічого не каже (ParentDigestNotification::shouldSend).
type SendParentDigest struct {
	ParentID int64
	Children []mails.DigestChild
}

func (SendParentDigest) JobName() string { return "notify.send-parent-digest" }

func (j SendParentDigest) Handle(ctx context.Context) error {
	parent, err := model.Find[models.User](ctx, j.ParentID)
	// Адресата видалили, поки лист чекав у черзі, — слати нема кому.
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}

	digest, err := j.Letter(ctx, &parent)
	if err != nil || digest == nil {
		return err
	}

	return mail.To(&parent).Send(ctx, *digest)
}

// Failed — черга вичерпала спроби (наприклад, SMTP лежав). Позначку «надіслано»
// ставлять, щойно лист став у чергу, тож знімаємо її: наступний щогодинний запуск у
// межах вікна надолуження збере лист заново.
func (j SendParentDigest) Failed(ctx context.Context, _ error) error {
	_, err := model.Query[models.User]().WhereEq("id", j.ParentID).
		Update(ctx, db.Values{"parent_digest_sent_at": nil})

	return err
}

// Letter — лист для батьків зараз або nil, якщо слати вже нічого: лист вимкнено,
// акаунт більше не батьки або відвʼязалися всі діти зі знімка.
func (j SendParentDigest) Letter(ctx context.Context, parent *models.User) (*mails.ParentDigest, error) {
	if !WantsEmail(parent, models.EventWeeklyDigest) {
		return nil, nil
	}
	isParent, err := access.HasRole(ctx, parent.ID, access.Parent)
	if err != nil || !isParent {
		return nil, err
	}

	ids := make([]int64, len(j.Children))
	for i, child := range j.Children {
		ids[i] = child.ID
	}
	linked, err := db.Table("parent_links").
		WhereEq("parent_id", parent.ID).
		WhereNotNull("confirmed_at").
		WhereIn("student_id", ids).
		Pluck[int64](ctx, "student_id")
	if err != nil {
		return nil, err
	}

	children := []mails.DigestChild{}
	for _, child := range j.Children {
		if slices.Contains(linked, child.ID) {
			children = append(children, child)
		}
	}
	if len(children) == 0 {
		return nil, nil
	}

	return &mails.ParentDigest{Children: children, URL: link(ctx, "/dashboard")}, nil
}
