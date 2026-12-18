package notify

import (
	"context"
	"fmt"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/mails"
	"app/models"
)

// ReminderWindow — нагадування приходить, коли до дедлайну менше доби.
const ReminderWindow = 24 * time.Hour

const reminderChunk = 200

var inWork = []models.SubmissionStatus{models.SubmissionAssigned, models.SubmissionInProgress}

// DeadlineReminders — SendDeadlineRemindersService: «до дедлайну менше доби» лише
// тим, хто ще не здав першу спробу, і рівно один раз. Якщо завдання учневі видали
// менш ніж за добу до дедлайну, нагадування немає — дедлайн уже був у сповіщенні про
// видачу.
//
// Здача «забирається» умовним оновленням `deadline_reminded_at`: два одночасні запуски
// не надішлють одне нагадування двічі. Перенесений дедлайн позначку знімає
// (assignments.Save) — нагадування прийде й перед новим.
//
// Повертає, скільки нагадувань надіслано.
func DeadlineReminders(ctx context.Context) (int, error) {
	now := date.Now(ctx)
	sent := 0
	var after int64

	for {
		submissions, err := model.Query[models.Submission]().
			With("assignment.course").
			WhereGt("id", after).
			WhereEq("attempt", 1).
			WhereIn("status", inWork).
			WhereNull("deadline_reminded_at").
			WhereRaw(`exists (select 1 from assignments
				join courses on courses.id = assignments.course_id
				where assignments.id = submissions.assignment_id
				and assignments.status = ? and assignments.due_at > ? and assignments.due_at <= ?
				and courses.status = ?)`,
				models.AssignmentPublished, now, now.Add(ReminderWindow), models.CourseActive).
			OrderBy("id").
			Limit(reminderChunk).
			Get(ctx)
		if err != nil {
			return sent, err
		}
		if len(submissions) == 0 {
			return sent, nil
		}
		after = submissions[len(submissions)-1].ID

		enrolled, err := enrolledPairs(ctx, submissions)
		if err != nil {
			return sent, err
		}

		for i := range submissions {
			ok, err := remind(ctx, &submissions[i], enrolled)
			if err != nil {
				return sent, err
			}
			if ok {
				sent++
			}
		}

		if len(submissions) < reminderChunk {
			return sent, nil
		}
	}
}

type coursePair struct{ courseID, userID int64 }

// enrolledPairs — «курс:учень» для тих, хто досі учень курсу.
func enrolledPairs(ctx context.Context, submissions []models.Submission) (map[coursePair]bool, error) {
	courseIDs, studentIDs := []int64{}, []int64{}
	for _, s := range submissions {
		if !slices.Contains(courseIDs, s.Assignment.CourseID) {
			courseIDs = append(courseIDs, s.Assignment.CourseID)
		}
		if !slices.Contains(studentIDs, s.StudentID) {
			studentIDs = append(studentIDs, s.StudentID)
		}
	}

	enrollments, err := model.Query[models.Enrollment]().
		WhereEq("role", models.EnrollmentStudent).
		WhereIn("course_id", courseIDs).
		WhereIn("user_id", studentIDs).
		Get(ctx)
	if err != nil {
		return nil, err
	}

	pairs := make(map[coursePair]bool, len(enrollments))
	for _, e := range enrollments {
		pairs[coursePair{e.CourseID, e.UserID}] = true
	}

	return pairs, nil
}

// remind — одна здача: позначити, нагадати в дзвіночку й поставити лист у чергу.
// Помилка — лише збій бази, що зупиняє весь запуск; збій сповіщення лише в лог.
func remind(ctx context.Context, submission *models.Submission, enrolled map[coursePair]bool) (bool, error) {
	assignment := submission.Assignment
	now := date.Now(ctx)

	// Видали вже в межах доби — дедлайн є в сповіщенні про видачу. Позначаємо як
	// оброблену, щоб наступні запуски її не перебирали; перенесений дедлайн позначку
	// знімає.
	if submission.CreatedAt.After(assignment.DueAt.Add(-ReminderWindow)) {
		_, err := model.Query[models.Submission]().WhereEq("id", submission.ID).
			Update(ctx, db.Values{"deadline_reminded_at": now})

		return false, err
	}

	// Вибулий з курсу учень завдання вже не бачить.
	if !enrolled[coursePair{assignment.CourseID, submission.StudentID}] {
		return false, nil
	}

	claimed, err := model.Query[models.Submission]().
		WhereEq("id", submission.ID).
		WhereNull("deadline_reminded_at").
		Update(ctx, db.Values{"deadline_reminded_at": now})
	if err != nil || claimed != 1 {
		return false, err
	}

	student, err := model.Find[models.User](ctx, submission.StudentID)
	if err != nil {
		return false, err
	}

	data := assignmentContext(assignment)
	data["submission_id"] = submission.ID
	data["audience"] = audienceStudent

	// Дзвіночок не записався — знімаємо позначку, і наступний запуск спробує знову.
	// Записався, а впала лише черга листів — нагадування вже є, друге було б зайвим.
	if !deliver(ctx, &student, models.EventDeadlineSoon, data, nil) {
		_, err := model.Query[models.Submission]().WhereEq("id", submission.ID).
			Update(ctx, db.Values{"deadline_reminded_at": nil})

		return false, err
	}

	if WantsEmail(&student, models.EventDeadlineSoon) {
		if _, err := queue.Dispatch(ctx, SendDeadlineSoon{SubmissionID: submission.ID}); err != nil {
			report(ctx, fmt.Sprintf("queueing deadline mail for submission %d", submission.ID), err)
		}
	}

	return true, nil
}

// SendDeadlineSoon — лист «Скоро дедлайн» з черги. Поки дійшла черга, учень міг
// здати роботу, а викладач — прибрати чи перенести дедлайн (перенесення знімає
// позначку `deadline_reminded_at`): тоді нагадувати вже нема про що
// (DeadlineSoonNotification::shouldSend). Здачу встигли видалити — теж.
type SendDeadlineSoon struct {
	SubmissionID int64
}

func (SendDeadlineSoon) JobName() string { return "notify.send-deadline-soon" }

func (j SendDeadlineSoon) Handle(ctx context.Context) error {
	submission, err := model.Query[models.Submission]().
		With("assignment.course").
		With("student").
		WhereEq("id", j.SubmissionID).
		First(ctx)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if !ShouldRemind(&submission, date.Now(ctx)) || submission.Student == nil {
		return nil
	}

	assignment := submission.Assignment

	return mail.To(submission.Student).Send(ctx, mails.DeadlineSoon{
		Course:     assignment.Course.Title,
		Assignment: assignment.Title,
		DueAt:      *assignment.DueAt,
		URL:        link(ctx, fmt.Sprintf("/submissions/%d", submission.ID)),
	})
}

// ShouldRemind — чи ще актуальне нагадування про здачу (з Assignment).
func ShouldRemind(submission *models.Submission, now time.Time) bool {
	due := submission.Assignment.DueAt

	return submission.DeadlineRemindedAt != nil &&
		due != nil &&
		due.After(now) &&
		slices.Contains(inWork, submission.Status)
}
