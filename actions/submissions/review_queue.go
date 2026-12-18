package submissions

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/policies"
)

// gradedLimit — ReviewService::GRADED_LIMIT: оцінених за рік набираються сотні; у
// черзі досить останніх.
const gradedLimit = 100

// QueueFilter — ReviewQueueFilterData. Individual — лише учні без групи.
type QueueFilter struct {
	GroupID      *int64
	Individual   bool
	StudentID    *int64
	AssignmentID *int64
}

// GroupRef — група учня на картці; nil — індивідуальний учень.
type GroupRef struct {
	ID    int64             `json:"id"`
	Name  string            `json:"name"`
	Color models.GroupColor `json:"color"`
}

// ReviewStudent — учень на картці й на екрані перевірки. Група — з його запису в
// курсі, а не зі здачі: учня могли перевести, і картка показує, де він зараз.
type ReviewStudent struct {
	ID    int64     `json:"id"`
	Name  string    `json:"name"`
	Group *GroupRef `json:"group"`
}

type QueueAssignment struct {
	ID    int64      `json:"id"`
	Title string     `json:"title"`
	DueAt *time.Time `json:"due_at"`
}

// QueueItem — ReviewQueueItemResource: картка черги перевірки.
type QueueItem struct {
	ID          int64                   `json:"id"`
	Status      models.SubmissionStatus `json:"status"`
	Attempt     int16                   `json:"attempt"`
	IsLate      bool                    `json:"is_late"`
	SubmittedAt *time.Time              `json:"submitted_at"`
	GradedAt    *time.Time              `json:"graded_at"`
	Score       *float64                `json:"score"`
	MaxScore    *float64                `json:"max_score"`
	Percent     *float64                `json:"percent"`
	Grade12     *int16                  `json:"grade_12"`
	// UncheckedCount — задачі, що чекають балів викладача.
	UncheckedCount int             `json:"unchecked_count"`
	Student        ReviewStudent   `json:"student"`
	Assignment     QueueAssignment `json:"assignment"`
}

// QueueOptions — варіанти фільтрів, з усієї (нефільтрованої) черги, щоб не
// зникали, коли фільтр уже обрано. Порядок — першої появи в черзі; за іменем
// (з українською абеткою) сортує клієнт, як filterOptions у PHP.
type QueueOptions struct {
	Groups         []GroupRef        `json:"groups"`
	Students       []ReviewStudent   `json:"students"`
	Assignments    []QueueAssignment `json:"assignments"`
	HasIndividuals bool              `json:"has_individuals"`
}

// Queue — ReviewService::queue. По одній картці на учня й завдання — остання здана,
// повернена чи оцінена спроба. Здані — від найдавнішої (хто чекає довше), повернені
// й оцінені — від найсвіжішої, оцінених — не більше 100. Обмежений асистент бачить
// лише учнів своїх груп. viewer — персонал курсу (перевірено політикою).
func Queue(ctx context.Context, courseID int64, viewer *policies.CourseViewer, filter QueueFilter) ([]QueueItem, error) {
	base := func() *model.Builder[models.Submission] {
		query := visibleSubmissions(courseID, viewer).With("student", "assignment")
		statuses := []models.SubmissionStatus{models.SubmissionSubmitted, models.SubmissionReturned, models.SubmissionGraded}
		query = query.WhereIn("submissions.status", statuses).
			WhereRaw(`not exists (
				select 1 from submissions as newer
				where newer.assignment_id = submissions.assignment_id
				  and newer.student_id = submissions.student_id
				  and newer.attempt > submissions.attempt
				  and newer.status in (?)
			)`, db.In(statuses))
		if filter.StudentID != nil {
			query = query.WhereEq("submissions.student_id", *filter.StudentID)
		}
		if filter.AssignmentID != nil {
			query = query.WhereEq("submissions.assignment_id", *filter.AssignmentID)
		}
		if filter.Individual {
			query = query.WhereRaw(studentEnrollment+" and enrollments.study_group_id is null)", courseID, models.EnrollmentStudent)
		} else if filter.GroupID != nil {
			query = query.WhereRaw(studentEnrollment+" and enrollments.study_group_id = ?)", courseID, models.EnrollmentStudent, *filter.GroupID)
		}

		return query
	}

	submitted, err := base().WhereEq("submissions.status", models.SubmissionSubmitted).
		OrderBy("submissions.submitted_at").OrderBy("submissions.id").Get(ctx)
	if err != nil {
		return nil, err
	}
	// Повернених небагато: учень або виправляє, або вже здав нову спробу.
	returned, err := base().WhereEq("submissions.status", models.SubmissionReturned).
		OrderByDesc("submissions.graded_at").OrderByDesc("submissions.id").Get(ctx)
	if err != nil {
		return nil, err
	}
	graded, err := base().WhereEq("submissions.status", models.SubmissionGraded).
		OrderByDesc("submissions.graded_at").OrderByDesc("submissions.id").Limit(gradedLimit).Get(ctx)
	if err != nil {
		return nil, err
	}

	all := append(append(submitted, returned...), graded...)
	ids := make([]int64, len(all))
	studentIDs := make([]int64, len(all))
	for i, submission := range all {
		ids[i], studentIDs[i] = submission.ID, submission.StudentID
	}
	unchecked, err := uncheckedCounts(ctx, ids)
	if err != nil {
		return nil, err
	}
	groups, err := studentGroups(ctx, courseID, studentIDs)
	if err != nil {
		return nil, err
	}

	items := make([]QueueItem, len(all))
	for i := range all {
		submission := &all[i]
		items[i] = QueueItem{
			ID:             submission.ID,
			Status:         submission.Status,
			Attempt:        submission.Attempt,
			IsLate:         submission.IsLate,
			SubmittedAt:    submission.SubmittedAt,
			GradedAt:       submission.GradedAt,
			Score:          toFloat(submission.Score),
			MaxScore:       toFloat(submission.MaxScore),
			Percent:        toFloat(submission.Percent),
			Grade12:        submission.Grade12,
			UncheckedCount: unchecked[submission.ID],
			Student:        reviewStudent(submission.Student, groups),
			Assignment: QueueAssignment{
				ID: submission.Assignment.ID, Title: submission.Assignment.Title, DueAt: submission.Assignment.DueAt,
			},
		}
	}

	return items, nil
}

// OptionsOf — filterOptions з PHP-сторінки черги, порахований на сервері з
// нефільтрованої черги.
func OptionsOf(queue []QueueItem) QueueOptions {
	options := QueueOptions{Groups: []GroupRef{}, Students: []ReviewStudent{}, Assignments: []QueueAssignment{}}
	seenGroups, seenStudents, seenAssignments := map[int64]bool{}, map[int64]bool{}, map[int64]bool{}
	for _, item := range queue {
		if !seenStudents[item.Student.ID] {
			seenStudents[item.Student.ID] = true
			options.Students = append(options.Students, item.Student)
		}
		if !seenAssignments[item.Assignment.ID] {
			seenAssignments[item.Assignment.ID] = true
			options.Assignments = append(options.Assignments, item.Assignment)
		}
		switch group := item.Student.Group; {
		case group == nil:
			options.HasIndividuals = true
		case !seenGroups[group.ID]:
			seenGroups[group.ID] = true
			options.Groups = append(options.Groups, *group)
		}
	}

	return options
}

// studentEnrollment — початок умови «учень записаний у курс…»; дописується умовою
// про групу й закривною дужкою.
const studentEnrollment = `exists (
	select 1 from enrollments
	where enrollments.user_id = submissions.student_id
	  and enrollments.course_id = ?
	  and enrollments.role = ?`

// visibleSubmissions — Submission::scopeVisibleTo: здачі завдань курсу від учнів, які
// досі в ньому вчаться; обмежений асистент — лише учні його груп.
func visibleSubmissions(courseID int64, viewer *policies.CourseViewer) *model.Builder[models.Submission] {
	clause, args := visibleClause(courseID, viewer)

	return model.Query[models.Submission]().WhereRaw(clause, args...)
}

// visibleClause — та сама умова сирим SQL (про таблицю submissions).
func visibleClause(courseID int64, viewer *policies.CourseViewer) (string, []any) {
	clause := "submissions.assignment_id in (select id from assignments where assignments.course_id = ?) and " + studentEnrollment
	args := []any{courseID, courseID, models.EnrollmentStudent}
	if ids := viewer.VisibleGroupIDs(); ids != nil {
		clause += " and enrollments.study_group_id in (?)"
		args = append(args, db.In(ids))
	}

	return clause + ")", args
}

// uncheckedCounts — скільки розгорнутих відповідей кожної здачі ще чекають балів.
func uncheckedCounts(ctx context.Context, submissionIDs []int64) (map[int64]int, error) {
	counts := map[int64]int{}
	if len(submissionIDs) == 0 {
		return counts, nil
	}

	type row struct {
		SubmissionID int64 `db:"submission_id"`
		Count        int   `db:"count"`
	}
	rows, err := db.Select[row](ctx, `select submission_id, count(*) as count from answers
		where submission_id in (?) and auto_result = ? and teacher_points is null
		group by submission_id`, db.In(submissionIDs), models.AnswerNeedsReview)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		counts[r.SubmissionID] = r.Count
	}

	return counts, nil
}

// studentGroups — група кожного учня з його запису в курсі (nil — без групи або
// учня вже немає в курсі).
func studentGroups(ctx context.Context, courseID int64, studentIDs []int64) (map[int64]*GroupRef, error) {
	groups := map[int64]*GroupRef{}
	if len(studentIDs) == 0 {
		return groups, nil
	}

	enrollments, err := model.Query[models.Enrollment]().
		With("study_group").
		WhereEq("course_id", courseID).
		WhereEq("role", models.EnrollmentStudent).
		WhereIn("user_id", studentIDs).
		Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, enrollment := range enrollments {
		if group := enrollment.StudyGroup; group != nil {
			groups[enrollment.UserID] = &GroupRef{ID: group.ID, Name: group.Name, Color: group.Color}
		}
	}

	return groups, nil
}

func reviewStudent(student *models.User, groups map[int64]*GroupRef) ReviewStudent {
	return ReviewStudent{ID: student.ID, Name: student.Name, Group: groups[student.ID]}
}
