package submissions

import (
	"cmp"
	"context"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// recentLimit — скільки нещодавно зданих показує «Сьогодні».
const recentLimit = 10

// Todo — кабінет «Сьогодні»: що робити й нещодавно здане.
type Todo struct {
	Active []Summary `json:"active"`
	Done   []Summary `json:"done"`
}

// TodoFor — SubmissionService::todoFor. Active — повернуті першими, далі за
// дедлайном, без дедлайну (новіші першими), пропущені в кінці. Done — останні 10
// зданих. Для викладача чи батьків — порожні списки.
func TodoFor(ctx context.Context, student *models.User) (Todo, error) {
	now := date.Now(ctx)

	active, err := currentFor(student.ID, models.AssignmentPublished).
		WhereIn("status", []models.SubmissionStatus{models.SubmissionAssigned, models.SubmissionInProgress}).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return Todo{}, err
	}
	slices.SortStableFunc(active, func(a, b models.Submission) int {
		ka, kb := todoOrder(&a, now), todoOrder(&b, now)
		return cmp.Or(cmp.Compare(ka[0], kb[0]), cmp.Compare(ka[1], kb[1]), cmp.Compare(ka[2], kb[2]))
	})

	done, err := currentFor(student.ID, models.AssignmentPublished, models.AssignmentClosed).
		WhereIn("status", []models.SubmissionStatus{models.SubmissionSubmitted, models.SubmissionGraded}).
		OrderByDesc("submitted_at").
		OrderByDesc("id").
		Limit(recentLimit).
		Get(ctx)
	if err != nil {
		return Todo{}, err
	}

	counts, err := problemCounts(ctx, append(slices.Clone(active), done...))
	if err != nil {
		return Todo{}, err
	}

	todo := Todo{Active: make([]Summary, len(active)), Done: make([]Summary, len(done))}
	for i := range active {
		todo.Active[i] = summaryOf(&active[i], counts[active[i].AssignmentID], student, now)
	}
	for i := range done {
		todo.Done[i] = summaryOf(&done[i], counts[done[i].AssignmentID], student, now)
	}

	return todo, nil
}

// currentFor — остання спроба кожного завдання з потрібним станом у курсах, де
// учень досі вчиться (курс активний). Учні, яких вивели з курсу, його завдань не бачать.
func currentFor(studentID int64, statuses ...models.AssignmentStatus) *model.Builder[models.Submission] {
	newer := db.Table("submissions as newer").
		WhereColumn("newer.assignment_id", "=", "submissions.assignment_id").
		WhereColumn("newer.student_id", "=", "submissions.student_id").
		WhereColumn("newer.attempt", ">", "submissions.attempt")

	studying := db.Table("enrollments").Select("course_id").
		WhereEq("user_id", studentID).
		WhereEq("role", models.EnrollmentStudent)
	courses := db.Table("courses").Select("id").
		WhereEq("status", models.CourseActive).
		WhereIn("id", studying)
	assignments := db.Table("assignments").Select("id").
		WhereIn("status", statuses).
		WhereIn("course_id", courses)

	return model.Query[models.Submission]().
		With("assignment.course", "assignment.topic").
		WhereEq("student_id", studentID).
		WhereNotExists(newer).
		WhereIn("assignment_id", assignments)
}

// todoOrder — [група, дедлайн або 0, −час публікації]: повернута — 0, пропущена — 3,
// з дедлайном — 1, без — 2. Секунди, як getTimestamp() у PHP.
func todoOrder(submission *models.Submission, now time.Time) [3]int64 {
	assignment := submission.Assignment
	state := StateOf(submission, now)

	group := int64(2)
	switch {
	case isRework(submission):
		group = 0
	case state.IsMissed():
		group = 3
	case assignment.DueAt != nil:
		group = 1
	}

	var due, published int64
	if assignment.DueAt != nil {
		due = assignment.DueAt.Unix()
	}
	if assignment.PublishedAt != nil {
		published = assignment.PublishedAt.Unix()
	}

	return [3]int64{group, due, -published}
}

// problemCounts — скільки задач у кожному завданні (`withCount('items')`).
func problemCounts(ctx context.Context, submissions []models.Submission) (map[int64]int, error) {
	ids := make([]int64, 0, len(submissions))
	for _, submission := range submissions {
		ids = append(ids, submission.AssignmentID)
	}
	counts := map[int64]int{}
	if len(ids) == 0 {
		return counts, nil
	}

	type row struct {
		AssignmentID int64 `db:"assignment_id"`
		Count        int   `db:"count"`
	}
	rows, err := db.Table("assignment_problems").
		SelectRaw("assignment_id, count(*) as count").
		WhereIn("assignment_id", ids).
		GroupBy("assignment_id").
		Get[row](ctx)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		counts[r.AssignmentID] = r.Count
	}

	return counts, nil
}
