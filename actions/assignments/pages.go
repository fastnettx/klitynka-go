package assignments

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"app/actions/problems"
	"app/models"
	"app/policies"
)

// Форми props замість AssignmentResource і AssignmentSummaryResource у PHP-версії.
// Правильні відповіді задач тут є (problems.Detail): ці props бачить лише персонал курсу.

type Author struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type ItemProps struct {
	ProblemID int64           `json:"problem_id"`
	Points    int16           `json:"points"`
	Problem   problems.Detail `json:"problem"`
}

type TargetsProps struct {
	Course     bool    `json:"course"`
	GroupIDs   []int64 `json:"group_ids"`
	StudentIDs []int64 `json:"student_ids"`
}

// Recipients — «кому дійде» з поточних цілей (у чернетці теж правдиве).
type Recipients struct {
	Students    int `json:"students"`
	Groups      int `json:"groups"`
	Individuals int `json:"individuals"`
}

// Detail — завдання в редакторі (AssignmentResource), поле в поле.
type Detail struct {
	ID               int64                   `json:"id"`
	CourseID         int64                   `json:"course_id"`
	TopicID          *int64                  `json:"topic_id"`
	Title            string                  `json:"title"`
	Instructions     *string                 `json:"instructions"`
	Kind             models.AssignmentKind   `json:"kind"`
	Status           models.AssignmentStatus `json:"status"`
	DueAt            *time.Time              `json:"due_at"`
	AllowLate        bool                    `json:"allow_late"`
	AttemptsLimit    int16                   `json:"attempts_limit"`
	ShowAnswersAfter models.ShowAnswersAfter `json:"show_answers_after"`
	PublishedAt      *time.Time              `json:"published_at"`
	ClosedAt         *time.Time              `json:"closed_at"`
	Author           *Author                 `json:"author"`
	Problems         []ItemProps             `json:"problems"`
	MaxScore         int                     `json:"max_score"`
	Targets          TargetsProps            `json:"targets"`
	Recipients       Recipients              `json:"recipients"`
	SubmissionsCount int                     `json:"submissions_count"`
	SubmittedCount   int                     `json:"submitted_count"`
	CreatedAt        time.Time               `json:"created_at"`
	UpdatedAt        time.Time               `json:"updated_at"`
}

type submissionCounts struct {
	SubmissionsCount int `json:"submissions_count"`
	SubmittedCount   int `json:"submitted_count"`
}

// Учень — це його перша спроба: повернення додає рядки, а не учнів.
const countsSQL = `(select count(*) from submissions where submissions.assignment_id = assignments.id and submissions.attempt = 1) as submissions_count,
	(select count(*) from submissions where submissions.assignment_id = assignments.id and submissions.attempt = 1 and submissions.submitted_at is not null) as submitted_count`

// LoadForView — завдання для редактора: задачі з балами, отримувачі й підсумок «кому дійде».
func LoadForView(ctx context.Context, assignmentID int64) (Detail, error) {
	assignment, err := model.Query[models.Assignment]().WhereEq("id", assignmentID).With("author").First(ctx)
	if err != nil {
		return Detail{}, err
	}
	items, err := model.Query[models.AssignmentProblem]().
		WhereEq("assignment_id", assignment.ID).
		With("problem").
		OrderBy("position").
		Get(ctx)
	if err != nil {
		return Detail{}, err
	}
	targets, err := targetsOf(ctx, assignment.ID)
	if err != nil {
		return Detail{}, err
	}
	counts, err := db.Select[submissionCounts](ctx, "select "+countsSQL+" from assignments where id = ?", assignment.ID)
	if err != nil {
		return Detail{}, err
	}
	recipients, err := resolveRecipients(ctx, assignment.CourseID, targets)
	if err != nil {
		return Detail{}, err
	}

	detail := Detail{
		ID:               assignment.ID,
		CourseID:         assignment.CourseID,
		TopicID:          assignment.TopicID,
		Title:            assignment.Title,
		Instructions:     assignment.Instructions,
		Kind:             assignment.Kind,
		Status:           assignment.Status,
		DueAt:            assignment.DueAt,
		AllowLate:        assignment.AllowLate,
		AttemptsLimit:    assignment.AttemptsLimit,
		ShowAnswersAfter: assignment.ShowAnswersAfter,
		PublishedAt:      assignment.PublishedAt,
		ClosedAt:         assignment.ClosedAt,
		Problems:         make([]ItemProps, 0, len(items)),
		Targets:          TargetsProps{Course: targets.Course, GroupIDs: targets.GroupIDs, StudentIDs: targets.StudentIDs},
		Recipients:       summarize(recipients),
		CreatedAt:        assignment.CreatedAt,
		UpdatedAt:        assignment.UpdatedAt,
	}
	if assignment.Author != nil {
		detail.Author = &Author{ID: assignment.Author.ID, Name: assignment.Author.Name}
	}
	if len(counts) == 1 {
		detail.SubmissionsCount, detail.SubmittedCount = counts[0].SubmissionsCount, counts[0].SubmittedCount
	}
	for _, item := range items {
		problem, err := problems.Show(ctx, item.Problem)
		if err != nil {
			return Detail{}, err
		}
		detail.Problems = append(detail.Problems, ItemProps{ProblemID: item.ProblemID, Points: item.Points, Problem: problem})
		detail.MaxScore += int(item.Points)
	}

	return detail, nil
}

func summarize(recipients []recipient) Recipients {
	summary := Recipients{Students: len(recipients)}
	groups := map[int64]bool{}
	for _, r := range recipients {
		if r.StudyGroupID == nil {
			summary.Individuals++
		} else {
			groups[*r.StudyGroupID] = true
		}
	}
	summary.Groups = len(groups)

	return summary
}

// Summary — завдання в списку курсу (AssignmentSummaryResource).
type Summary struct {
	ID               int64                   `json:"id"`
	CourseID         int64                   `json:"course_id"`
	TopicID          *int64                  `json:"topic_id"`
	Title            string                  `json:"title"`
	Kind             models.AssignmentKind   `json:"kind"`
	Status           models.AssignmentStatus `json:"status"`
	DueAt            *time.Time              `json:"due_at"`
	PublishedAt      *time.Time              `json:"published_at"`
	ClosedAt         *time.Time              `json:"closed_at"`
	ProblemsCount    int                     `json:"problems_count"`
	MaxScore         int                     `json:"max_score"`
	SubmissionsCount int                     `json:"submissions_count"`
	SubmittedCount   int                     `json:"submitted_count"`
}

// ListForCourse — завдання курсу для огляду: розкладаються по темах, тому список
// цілий, без сторінок (за рік у курсі — десятки, рідко сотні завдань). Асистент,
// обмежений групами, бачить лише досяжні йому. Спершу з дедлайном (найближчі першими),
// без дедлайну — в кінці, нові вище.
func ListForCourse(ctx context.Context, courseID int64, viewer *policies.CourseViewer) ([]Summary, error) {
	query := `select assignments.id, assignments.course_id, assignments.topic_id, assignments.title,
			assignments.kind, assignments.status, assignments.due_at, assignments.published_at, assignments.closed_at,
			(select count(*) from assignment_problems where assignment_problems.assignment_id = assignments.id) as problems_count,
			(select coalesce(sum(points), 0) from assignment_problems where assignment_problems.assignment_id = assignments.id) as max_score,
			` + countsSQL + `
		from assignments
		where assignments.course_id = ?`
	args := []any{courseID}
	if clause, more := policies.ReachableAssignments(viewer); clause != "" {
		query += " and " + clause
		args = append(args, more...)
	}
	query += " order by assignments.due_at is null, assignments.due_at, assignments.id desc"

	list, err := db.Select[Summary](ctx, query, args...)
	if err != nil {
		return nil, err
	}
	if list == nil {
		list = []Summary{}
	}

	return list, nil
}

// TopicOption — тема у виборі редактора.
type TopicOption struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

// Topics — теми курсу по порядку.
func Topics(ctx context.Context, courseID int64) ([]TopicOption, error) {
	topics, err := model.Query[models.Topic]().WhereEq("course_id", courseID).OrderBy("position").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}

	options := make([]TopicOption, len(topics))
	for i, t := range topics {
		options[i] = TopicOption{ID: t.ID, Title: t.Title}
	}

	return options, nil
}

// GroupOption — група, якій глядач може видати завдання (активні й архівні: архівну,
// вже обрану, можна зняти).
type GroupOption struct {
	ID            int64             `json:"id"`
	Name          string            `json:"name"`
	Color         models.GroupColor `json:"color"`
	IsArchived    bool              `json:"is_archived"`
	StudentsCount int               `json:"students_count"`
}

// Groups — групи курсу, які бачить глядач (обмежений асистент — лише свої): активні
// спершу, далі за назвою.
func Groups(ctx context.Context, courseID int64, viewer *policies.CourseViewer) ([]GroupOption, error) {
	query := `select study_groups.id, study_groups.name, study_groups.color, study_groups.is_archived,
			(select count(*) from enrollments where enrollments.study_group_id = study_groups.id and enrollments.role = ?) as students_count
		from study_groups where study_groups.course_id = ?`
	args := []any{models.EnrollmentStudent, courseID}
	if ids := viewer.VisibleGroupIDs(); ids != nil {
		if len(ids) == 0 {
			return []GroupOption{}, nil
		}
		query += " and study_groups.id in (?)"
		args = append(args, db.In(ids))
	}
	query += " order by study_groups.is_archived, study_groups.name, study_groups.id"

	groups, err := db.Select[GroupOption](ctx, query, args...)
	if groups == nil {
		groups = []GroupOption{}
	}

	return groups, err
}

type GroupBadge struct {
	ID    int64             `json:"id"`
	Name  string            `json:"name"`
	Color models.GroupColor `json:"color"`
}

// StudentOption — учень курсу для «Окремі учні».
type StudentOption struct {
	ID        int64       `json:"id"`
	Name      string      `json:"name"`
	AvatarURL *string     `json:"avatar_url"`
	Group     *GroupBadge `json:"group"`
}

// Students — усі учні курсу за іменем (лише для того, хто бачить усіх).
func Students(ctx context.Context, courseID int64) ([]StudentOption, error) {
	enrollments, err := model.Query[models.Enrollment]().
		Join("users", "users.id", "=", "enrollments.user_id").
		WhereEq("enrollments.course_id", courseID).
		WhereEq("enrollments.role", models.EnrollmentStudent).
		With("user", "study_group").
		OrderBy("users.name").
		OrderBy("enrollments.id").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	options := make([]StudentOption, len(enrollments))
	for i, e := range enrollments {
		options[i] = StudentOption{ID: e.UserID, Name: e.User.Name, AvatarURL: e.User.AvatarURL}
		if g := e.StudyGroup; g != nil {
			options[i].Group = &GroupBadge{ID: g.ID, Name: g.Name, Color: g.Color}
		}
	}

	return options, nil
}

// BankItem — задача у виборі «Задачі з банку».
type BankItem struct {
	ID            int64             `json:"id"`
	Title         *string           `json:"title"`
	Statement     string            `json:"statement"`
	AnswerType    models.AnswerType `json:"answer_type"`
	DefaultPoints int16             `json:"default_points"`
}

// Bank — власні активні задачі глядача з пошуком, як список банку (G4).
func Bank(ctx context.Context, ownerID int64, search string, page pagination.Page) (*pagination.Paginator[BankItem], error) {
	filter := problems.NewFilter(search, "", "", 0, nil, false)
	cards, err := problems.Index(ctx, ownerID, filter, page)
	if err != nil {
		return nil, err
	}

	return cards.Map[BankItem](func(card problems.Card) BankItem {
		return BankItem{
			ID: card.ID, Title: card.Title, Statement: card.Statement,
			AnswerType: card.AnswerType, DefaultPoints: card.DefaultPoints,
		}
	}), nil
}
