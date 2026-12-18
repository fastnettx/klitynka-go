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
	"app/policies"
)

// Межі головної викладача — як у TeachingOverviewService.
const (
	upcomingDays  = 7
	upcomingLimit = 10
	overdueLimit  = 20
)

// Teaching — TeachingOverviewResource: головна викладача.
type Teaching struct {
	// PendingReview — здані роботи, що чекають перевірки, в усіх курсах.
	PendingReview int                `json:"pending_review"`
	Courses       []TeachingCourse   `json:"courses"`
	Upcoming      []UpcomingDeadline `json:"upcoming"`
	Overdue       []OverdueWork      `json:"overdue"`
	OverdueCount  int                `json:"overdue_count"`
}

type TeachingCourse struct {
	ID            int64          `json:"id"`
	Title         string         `json:"title"`
	Subject       models.Subject `json:"subject"`
	PendingReview int            `json:"pending_review"`
}

// TitleRef — курс чи завдання коротко: id і назва.
type TitleRef struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

// UpcomingDeadline — опубліковане завдання з дедлайном у найближчі 7 днів.
type UpcomingDeadline struct {
	ID              int64      `json:"id"`
	Title           string     `json:"title"`
	DueAt           *time.Time `json:"due_at"`
	RecipientsCount int        `json:"recipients_count"`
	HandedInCount   int        `json:"handed_in_count"`
	Course          TitleRef   `json:"course"`
}

// OverdueWork — учень, що не здав першу спробу до дедлайну.
type OverdueWork struct {
	SubmissionID int64             `json:"submission_id"`
	Student      UserRef           `json:"student"`
	Assignment   OverdueAssignment `json:"assignment"`
	Course       TitleRef          `json:"course"`
}

type UserRef struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type OverdueAssignment struct {
	ID        int64      `json:"id"`
	Title     string     `json:"title"`
	DueAt     *time.Time `json:"due_at"`
	AllowLate bool       `json:"allow_late"`
}

// TeachingOverview — TeachingOverviewService: скільки робіт чекає перевірки в
// кожному курсі, найближчі дедлайни й учні з простроченими роботами. Лише активні
// курси, де людина викладач чи асистент (за назвою); асистент — у межах своїх груп.
// Для решти — порожні списки й нулі.
func TeachingOverview(ctx context.Context, user *models.User) (Teaching, error) {
	overview := Teaching{Courses: []TeachingCourse{}, Upcoming: []UpcomingDeadline{}, Overdue: []OverdueWork{}}

	courses, err := model.Query[models.Course]().
		WhereEq("status", models.CourseActive).
		WhereIn("id", db.Table("enrollments").Select("course_id").
			WhereEq("user_id", user.ID).
			WhereIn("role", []models.EnrollmentRole{models.EnrollmentTeacher, models.EnrollmentAssistant})).
		OrderBy("title").
		Get(ctx)
	if err != nil {
		return overview, err
	}

	now := date.Now(ctx)
	for i := range courses {
		course := &courses[i]
		viewer, err := policies.LoadCourseViewer(ctx, course.ID, user.ID)
		if err != nil {
			return overview, err
		}
		if !viewer.CanReview() {
			continue
		}
		ref := TitleRef{ID: course.ID, Title: course.Title}

		pending, err := visibleSubmissions(course.ID, viewer).WhereEq("submissions.status", models.SubmissionSubmitted).Count(ctx)
		if err != nil {
			return overview, err
		}
		overview.Courses = append(overview.Courses, TeachingCourse{
			ID: course.ID, Title: course.Title, Subject: course.Subject, PendingReview: pending,
		})
		overview.PendingReview += pending

		upcoming, err := upcomingIn(ctx, course.ID, viewer, ref, now)
		if err != nil {
			return overview, err
		}
		overview.Upcoming = append(overview.Upcoming, upcoming...)

		// Боржник — не здав першу спробу, а дедлайн минув. Повернена робота дедлайну
		// не має (рішення замовника, розділ 8). Боржників за рік набирається багато:
		// рахуємо в базі, а вантажимо лише тих, кого покажемо, — найдавніші дедлайни.
		overdue := func() *model.Builder[models.Submission] {
			return visibleSubmissions(course.ID, viewer).
				WhereEq("submissions.attempt", 1).
				WhereIn("submissions.status", []models.SubmissionStatus{models.SubmissionAssigned, models.SubmissionInProgress}).
				WhereRaw(`exists (select 1 from assignments as overdue
					where overdue.id = submissions.assignment_id and overdue.status = ? and overdue.due_at < ?)`,
					models.AssignmentPublished, now)
		}
		count, err := overdue().Count(ctx)
		if err != nil {
			return overview, err
		}
		overview.OverdueCount += count

		rows, err := overdue().
			With("student", "assignment").
			OrderByRaw("(select due_at from assignments as due where due.id = submissions.assignment_id)").
			OrderBy("submissions.id").
			Limit(overdueLimit).
			Get(ctx)
		if err != nil {
			return overview, err
		}
		for _, row := range rows {
			overview.Overdue = append(overview.Overdue, OverdueWork{
				SubmissionID: row.ID,
				Student:      UserRef{ID: row.Student.ID, Name: row.Student.Name},
				Assignment: OverdueAssignment{
					ID: row.Assignment.ID, Title: row.Assignment.Title,
					DueAt: row.Assignment.DueAt, AllowLate: row.Assignment.AllowLate,
				},
				Course: ref,
			})
		}
	}

	slices.SortStableFunc(overview.Upcoming, func(a, b UpcomingDeadline) int { return compareDue(a.DueAt, b.DueAt) })
	slices.SortStableFunc(overview.Overdue, func(a, b OverdueWork) int { return compareDue(a.Assignment.DueAt, b.Assignment.DueAt) })
	overview.Upcoming = overview.Upcoming[:min(len(overview.Upcoming), upcomingLimit)]
	overview.Overdue = overview.Overdue[:min(len(overview.Overdue), overdueLimit)]

	return overview, nil
}

// upcomingIn — дедлайни курсу в найближчі 7 днів, до 10. Учень — це його перша
// спроба: повернення додає рядки, а не учнів.
func upcomingIn(ctx context.Context, courseID int64, viewer *policies.CourseViewer, ref TitleRef, now time.Time) ([]UpcomingDeadline, error) {
	query := model.Query[models.Assignment]().
		WhereEq("assignments.course_id", courseID).
		WhereEq("assignments.status", models.AssignmentPublished).
		WhereBetween("assignments.due_at", now, now.AddDate(0, 0, upcomingDays)).
		OrderBy("assignments.due_at").
		Limit(upcomingLimit)
	if clause, args := policies.ReachableAssignments(viewer); clause != "" {
		query = query.WhereRaw(clause, args...)
	}
	assignments, err := query.Get(ctx)
	if err != nil || len(assignments) == 0 {
		return nil, err
	}

	ids := make([]int64, len(assignments))
	for i, assignment := range assignments {
		ids[i] = assignment.ID
	}
	type row struct {
		AssignmentID int64 `db:"assignment_id"`
		Recipients   int   `db:"recipients"`
		HandedIn     int   `db:"handed_in"`
	}
	clause, args := visibleClause(courseID, viewer)
	rows, err := db.Select[row](ctx, `select submissions.assignment_id,
			count(*) as recipients,
			count(submissions.submitted_at) as handed_in
		from submissions
		where submissions.assignment_id in (?) and submissions.attempt = 1 and `+clause+`
		group by submissions.assignment_id`, append([]any{db.In(ids)}, args...)...)
	if err != nil {
		return nil, err
	}
	counts := make(map[int64]row, len(rows))
	for _, r := range rows {
		counts[r.AssignmentID] = r
	}

	upcoming := make([]UpcomingDeadline, len(assignments))
	for i, assignment := range assignments {
		upcoming[i] = UpcomingDeadline{
			ID: assignment.ID, Title: assignment.Title, DueAt: assignment.DueAt,
			RecipientsCount: counts[assignment.ID].Recipients,
			HandedInCount:   counts[assignment.ID].HandedIn,
			Course:          ref,
		}
	}

	return upcoming, nil
}

// compareDue — за дедлайном; у цих списках він завжди є.
func compareDue(a, b *time.Time) int {
	if a == nil || b == nil {
		return cmp.Compare(boolInt(a == nil), boolInt(b == nil))
	}

	return a.Compare(*b)
}

func boolInt(b bool) int {
	if b {
		return 1
	}

	return 0
}
