package gradebook

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/submissions"
	"app/models"
	"app/policies"
)

// Filter — GradebookFilterData: одна група, лише індивідуальні учні або всі.
type Filter struct {
	GroupID    *int64
	Individual bool
}

// assignmentRow — колонка журналу: видане завдання з темою й сумою балів задач.
type assignmentRow struct {
	models.Assignment
	MaxPoints float64
}

// Row — рядок журналу: учень, його клітинки за id завдання й середня.
type Row struct {
	Enrollment *models.Enrollment
	Entries    map[int64]*Entry
	Average    *Summary
}

// Book — журнал курсу: колонки, рядки й шкала, за якою пораховано середні.
type Book struct {
	Assignments []*assignmentRow
	Rows        []Row
	Scale       models.GradingScale
}

// Read — GradebookService: учні × завдання. Читається фіксованою кількістю запитів —
// учні (з користувачами й групами), завдання (з темами), суми балів, усі спроби одним
// запитом і шкала, — скільки б не було учнів і завдань (перевіряється тестом).
//
// Колонки — видані завдання, які отримав хоч один учень у рядках. Тому обмежений
// асистент бачить завдання курсу цілком теж, але лише рядки своїх груп. Право
// (CanViewGradebook) перевіряє обробник.
func Read(ctx context.Context, course *models.Course, viewer *policies.CourseViewer, filter Filter) (*Book, error) {
	courseID := course.ID
	query := model.Query[models.Enrollment]().
		With("user", "study_group").
		WhereEq("course_id", courseID).
		WhereEq("role", models.EnrollmentStudent)
	if !viewer.SeesAllGroups() {
		query = query.WhereIn("study_group_id", viewer.VisibleGroupIDs())
	}
	if filter.Individual {
		query = query.WhereNull("study_group_id")
	}
	if filter.GroupID != nil {
		query = query.WhereEq("study_group_id", *filter.GroupID)
	}
	enrollments, err := query.OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	// Як sortBy(mb_strtolower(name)) у PHP: за байтами імені в нижньому регістрі.
	slices.SortStableFunc(enrollments, func(a, b models.Enrollment) int {
		return cmp.Compare(strings.ToLower(a.User.Name), strings.ToLower(b.User.Name))
	})

	studentIDs := make([]int64, len(enrollments))
	for i := range enrollments {
		studentIDs[i] = enrollments[i].UserID
	}

	assignments, err := issuedAssignments(ctx, courseID, db.Table("submissions").
		Select("assignment_id").WhereIn("student_id", studentIDs))
	if err != nil {
		return nil, err
	}

	attempts, err := model.Query[models.Submission]().
		WhereIn("assignment_id", assignmentIDs(assignments)).
		WhereIn("student_id", studentIDs).
		Get(ctx)
	if err != nil {
		return nil, err
	}
	type key struct{ student, assignment int64 }
	byKey := map[key][]*models.Submission{}
	for i := range attempts {
		k := key{attempts[i].StudentID, attempts[i].AssignmentID}
		byKey[k] = append(byKey[k], &attempts[i])
	}

	scale, err := submissions.ResolveScale(ctx, course)
	if err != nil {
		return nil, err
	}

	now := date.Now(ctx)
	rows := make([]Row, len(enrollments))
	for i := range enrollments {
		entries := map[int64]*Entry{}
		var counted []*Entry
		for _, assignment := range assignments {
			if own := byKey[key{enrollments[i].UserID, assignment.ID}]; own != nil {
				entry := newEntry(assignment, own, now)
				entries[assignment.ID] = entry
				counted = append(counted, entry)
			}
		}
		rows[i] = Row{Enrollment: &enrollments[i], Entries: entries, Average: summarize(counted, scale)}
	}

	return &Book{Assignments: assignments, Rows: rows, Scale: scale}, nil
}

// issuedAssignments — невидані (чернетки) не беремо; з тих, що отримав хтось зі
// studentsSubquery, по даті видачі. Суми балів — одним запитом на всі завдання.
func issuedAssignments(ctx context.Context, courseID int64, studentsSubquery *db.Query) ([]*assignmentRow, error) {
	assignments, err := model.Query[models.Assignment]().
		With("topic").
		WhereEq("course_id", courseID).
		WhereNe("status", models.AssignmentDraft).
		WhereIn("id", studentsSubquery).
		OrderBy("published_at").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	rows := make([]*assignmentRow, len(assignments))
	for i := range assignments {
		rows[i] = &assignmentRow{Assignment: assignments[i]}
	}

	type total struct {
		AssignmentID int64
		MaxPoints    float64
	}
	totals, err := db.Table("assignment_problems").
		Select("assignment_id").
		SelectRaw("sum(points)::float8 as max_points").
		WhereIn("assignment_id", assignmentIDs(rows)).
		GroupBy("assignment_id").
		Get[total](ctx)
	if err != nil {
		return nil, err
	}
	byID := make(map[int64]float64, len(totals))
	for _, t := range totals {
		byID[t.AssignmentID] = t.MaxPoints
	}
	for _, row := range rows {
		row.MaxPoints = byID[row.ID]
	}

	return rows, nil
}

func assignmentIDs(assignments []*assignmentRow) []int64 {
	ids := make([]int64, len(assignments))
	for i, a := range assignments {
		ids[i] = a.ID
	}

	return ids
}

// Форми props замість GradebookResource.

type TopicRef struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

type AssignmentColumn struct {
	ID        int64                   `json:"id"`
	Title     string                  `json:"title"`
	Kind      models.AssignmentKind   `json:"kind"`
	Status    models.AssignmentStatus `json:"status"`
	DueAt     *time.Time              `json:"due_at"`
	Topic     *TopicRef               `json:"topic"`
	MaxPoints float64                 `json:"max_points"`
}

// Cell — GradebookCell: оцінка — з останньої оціненої спроби, стан — з останньої.
type Cell struct {
	Status             string   `json:"status"`
	SubmissionID       *int64   `json:"submission_id"`
	LatestSubmissionID int64    `json:"latest_submission_id"`
	Attempt            int16    `json:"attempt"`
	IsLate             bool     `json:"is_late"`
	Score              *float64 `json:"score"`
	MaxScore           *float64 `json:"max_score"`
	Percent            *float64 `json:"percent"`
	Grade12            *int16   `json:"grade_12"`
}

type GroupRef struct {
	ID    int64             `json:"id"`
	Name  string            `json:"name"`
	Color models.GroupColor `json:"color"`
}

type StudentRow struct {
	ID      int64     `json:"id"`
	Name    string    `json:"name"`
	Group   *GroupRef `json:"group"`
	Cells   []*Cell   `json:"cells"`
	Average *Summary  `json:"average"`
}

// Props — GradebookResource: `cells` рядка йдуть у порядку колонок; null — завдання
// цьому учневі не видавали.
type Props struct {
	Assignments []AssignmentColumn `json:"assignments"`
	Students    []StudentRow       `json:"students"`
}

func (b *Book) Props() Props {
	props := Props{Assignments: make([]AssignmentColumn, len(b.Assignments)), Students: make([]StudentRow, len(b.Rows))}
	for i, assignment := range b.Assignments {
		props.Assignments[i] = column(assignment)
	}
	for i, row := range b.Rows {
		student := StudentRow{
			ID:      row.Enrollment.User.ID,
			Name:    row.Enrollment.User.Name,
			Cells:   make([]*Cell, len(b.Assignments)),
			Average: row.Average,
		}
		if group := row.Enrollment.StudyGroup; group != nil {
			student.Group = &GroupRef{ID: group.ID, Name: group.Name, Color: group.Color}
		}
		for j, assignment := range b.Assignments {
			if entry := row.Entries[assignment.ID]; entry != nil {
				student.Cells[j] = cell(entry)
			}
		}
		props.Students[i] = student
	}

	return props
}

func column(a *assignmentRow) AssignmentColumn {
	c := AssignmentColumn{
		ID: a.ID, Title: a.Title, Kind: a.Kind, Status: a.Status, DueAt: a.DueAt, MaxPoints: a.MaxPoints,
	}
	if a.Topic != nil {
		c.Topic = &TopicRef{ID: a.Topic.ID, Title: a.Topic.Title}
	}

	return c
}

func cell(entry *Entry) *Cell {
	c := &Cell{
		Status:             entry.State,
		LatestSubmissionID: entry.Latest.ID,
		Attempt:            entry.Latest.Attempt,
		IsLate:             entry.IsLate,
	}
	if entry.HandedIn != nil {
		c.SubmissionID = &entry.HandedIn.ID
	}
	if graded := entry.Graded; graded != nil {
		c.Score, c.MaxScore, c.Percent = toFloat(graded.Score), toFloat(graded.MaxScore), toFloat(graded.Percent)
		c.Grade12 = graded.Grade12
	}

	return c
}

// GroupOption — група в перемикачі журналу; архівні теж: їхні підсумкові оцінки
// потрібні й після кінця року.
type GroupOption struct {
	ID         int64             `json:"id"`
	Name       string            `json:"name"`
	Color      models.GroupColor `json:"color"`
	IsArchived bool              `json:"is_archived"`
}

// Groups — групи курсу, які бачить глядач: активні спершу, далі архівні, за назвою.
func Groups(ctx context.Context, courseID int64, viewer *policies.CourseViewer) ([]GroupOption, error) {
	query := model.Query[models.StudyGroup]().WhereEq("course_id", courseID).OrderBy("is_archived").OrderBy("name")
	if ids := viewer.VisibleGroupIDs(); ids != nil {
		query = query.WhereIn("id", ids)
	}
	groups, err := query.Get(ctx)
	if err != nil {
		return nil, err
	}

	options := make([]GroupOption, len(groups))
	for i, g := range groups {
		options[i] = GroupOption{ID: g.ID, Name: g.Name, Color: g.Color, IsArchived: g.IsArchived}
	}

	return options, nil
}
