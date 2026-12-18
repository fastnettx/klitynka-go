package assignments

import (
	"context"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/input"
	"app/models"
)

// syncItems записує задачі чернетки в заданому порядку з балами. Нові задачі людина
// бере лише зі свого банку й не з архіву; ті, що вже були в завданні (наприклад, додав
// асистент), лишаються, навіть якщо вони з чужого банку.
func syncItems(ctx context.Context, assignment *models.Assignment, actorID int64, items []Item) error {
	present, err := model.Query[models.AssignmentProblem]().
		WhereEq("assignment_id", assignment.ID).
		Pluck[int64](ctx, "problem_id")
	if err != nil {
		return err
	}

	added := []int64{}
	for _, item := range items {
		if !slices.Contains(present, item.ProblemID) {
			added = append(added, item.ProblemID)
		}
	}
	if len(added) > 0 {
		usable, err := model.Query[models.Problem]().
			WhereIn("id", added).
			WhereEq("owner_id", actorID).
			WhereNull("archived_at").
			Count(ctx)
		if err != nil {
			return err
		}
		if usable != len(added) {
			return input.Invalid("problems", "Add active problems from your own bank.")
		}
	}

	if _, err := model.Query[models.AssignmentProblem]().WhereEq("assignment_id", assignment.ID).Delete(ctx); err != nil {
		return err
	}
	for position, item := range items {
		if err := model.Create(ctx, &models.AssignmentProblem{
			AssignmentID: assignment.ID,
			ProblemID:    item.ProblemID,
			Position:     int16(position),
			Points:       item.Points,
		}); err != nil {
			return err
		}
	}

	return nil
}

// issueChunk — рядків здач за одну вставку, як array_chunk у PHP.
const issueChunk = 500

// issue створює здачі `assigned` тим учням, у кого ще немає здачі на це завдання, і
// сповіщає саме їх. Повторний виклик нічого не дублює: він же видає завдання новачкам
// і доданим після публікації отримувачам.
func issue(ctx context.Context, assignment *models.Assignment, studentIDs []int64) error {
	if len(studentIDs) == 0 {
		return nil
	}

	already, err := model.Query[models.Submission]().
		WhereEq("assignment_id", assignment.ID).
		WhereIn("student_id", studentIDs).
		Pluck[int64](ctx, "student_id")
	if err != nil {
		return err
	}
	fresh := []int64{}
	for _, id := range studentIDs {
		if !slices.Contains(already, id) && !slices.Contains(fresh, id) {
			fresh = append(fresh, id)
		}
	}

	now := date.Now(ctx)
	issued := []int64{}
	for chunk := range slices.Chunk(fresh, issueChunk) {
		rows := make([]string, len(chunk))
		args := make([]any, 0, len(chunk)*6)
		for i, studentID := range chunk {
			rows[i] = "(?, ?, ?, 1, ?, ?)"
			args = append(args, assignment.ID, studentID, models.SubmissionAssigned, now, now)
		}
		// on conflict do nothing — на випадок, якщо паралельний запит щойно видав те саме
		// (insertOrIgnore у PHP). returning — щоб сповістити лише тих, кому справді видали.
		ids, err := db.Select[int64](ctx,
			`insert into submissions (assignment_id, student_id, status, attempt, created_at, updated_at)
			 values `+strings.Join(rows, ", ")+`
			 on conflict (assignment_id, student_id, attempt) do nothing
			 returning student_id`, args...)
		if err != nil {
			return err
		}
		issued = append(issued, ids...)
	}

	if len(issued) == 0 {
		return nil
	}

	assignmentID := assignment.ID

	return db.AfterCommit(ctx, func(ctx context.Context) error {
		notifyIssued(ctx, assignmentID, issued)

		return nil
	})
}

// notifyIssued — місце сповіщення «Нове завдання» (AssignmentIssuedNotification):
// лише нові отримувачі, після коміту, помилка сповіщення не відкочує видачу.
//
// TODO(G7): дзвіночок і лист — разом із рештою сповіщень класу.
var notifyIssued = func(ctx context.Context, assignmentID int64, studentIDs []int64) {}

// GrantOpen — новачок (вступив у курс, переведений в іншу групу чи з групи в архіві)
// отримує відкриті завдання курсу цілком і своєї групи, у яких дедлайн не минув або
// його немає. Прострочені й закриті не приходять — він їх не встигне. Особисті цілі
// заново не зіставляються: персональне завдання видають явно. Викликається в тій самій
// транзакції, що й вступ чи перевід: учень не має опинитися в групі без її відкритих
// завдань навіть на мить.
func GrantOpen(ctx context.Context, enrollment *models.Enrollment) error {
	if enrollment.Role != models.EnrollmentStudent {
		return nil
	}
	if err := lockRoster(ctx, enrollment.CourseID); err != nil {
		return err
	}

	targets := "assignment_targets.target_type = ?"
	args := []any{models.TargetCourse}
	if enrollment.StudyGroupID != nil {
		targets += " or (assignment_targets.target_type = ? and assignment_targets.target_id = ?)"
		args = append(args, models.TargetGroup, *enrollment.StudyGroupID)
	}

	open, err := model.Query[models.Assignment]().
		WhereEq("course_id", enrollment.CourseID).
		WhereEq("status", models.AssignmentPublished).
		WhereRaw("(due_at is null or due_at > ?)", date.Now(ctx)).
		WhereRaw(`exists (select 1 from assignment_targets
			where assignment_targets.assignment_id = assignments.id and (`+targets+`))`, args...).
		OrderBy("id").
		// Спільний замок: закриття бере завдання FOR UPDATE без замка курсу. Без
		// цього завдання, закрите між читанням і вставкою, дісталося б новачку;
		// так Postgres після очікування перечитує status і закрите відкидає.
		SharedLock().
		Get(ctx)
	if err != nil {
		return err
	}

	for i := range open {
		if err := issue(ctx, &open[i], []int64{enrollment.UserID}); err != nil {
			return err
		}
	}

	return nil
}
