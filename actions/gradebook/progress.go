package gradebook

import (
	"cmp"
	"context"
	"math"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/submissions"
	"app/models"
)

// Межі рівнів теми: високий рівень — сильна тема, середній і початковий — слабка.
const (
	strongFrom = 10
	weakUpTo   = 6
)

type StudentRef struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// OnTime — вчасно здані ÷ (усі здані + пропущені); percent — nil, коли рахувати нема з чого.
type OnTime struct {
	OnTime   int  `json:"on_time"`
	HandedIn int  `json:"handed_in"`
	Missed   int  `json:"missed"`
	Percent  *int `json:"percent"`
}

type TopicProgress struct {
	Topic   *TopicRef `json:"topic"`
	Summary Summary   `json:"summary"`
	Level   *string   `json:"level"`
}

type TimelinePoint struct {
	AssignmentID int64      `json:"assignment_id"`
	Title        string     `json:"title"`
	GradedAt     *time.Time `json:"graded_at"`
	Percent      float64    `json:"percent"`
	Grade12      *int16     `json:"grade_12"`
}

type AssignmentProgress struct {
	Assignment AssignmentColumn `json:"assignment"`
	Cell       *Cell            `json:"cell"`
}

// Progress — StudentProgressResource.
type Progress struct {
	Student     StudentRef           `json:"student"`
	Average     *Summary             `json:"average"`
	OnTime      OnTime               `json:"on_time"`
	Topics      []TopicProgress      `json:"topics"`
	Timeline    []TimelinePoint      `json:"timeline"`
	Assignments []AssignmentProgress `json:"assignments"`
}

// StudentProgress — StudentProgressService: середня оцінка, вчасність, результати по
// темах і оцінки в часі. Правила — TUTORING_PLAN.md, «Журнал і прогрес (розділ 9)».
// Право (policies.CanViewProgress) перевіряє обробник.
func StudentProgress(ctx context.Context, course *models.Course, student *models.User) (*Progress, error) {
	assignments, err := issuedAssignments(ctx, course.ID,
		db.Table("submissions").Select("assignment_id").WhereEq("student_id", student.ID))
	if err != nil {
		return nil, err
	}

	attempts, err := model.Query[models.Submission]().
		WhereIn("assignment_id", assignmentIDs(assignments)).
		WhereEq("student_id", student.ID).
		Get(ctx)
	if err != nil {
		return nil, err
	}
	byAssignment := map[int64][]*models.Submission{}
	for i := range attempts {
		byAssignment[attempts[i].AssignmentID] = append(byAssignment[attempts[i].AssignmentID], &attempts[i])
	}

	scale, err := submissions.ResolveScale(ctx, course)
	if err != nil {
		return nil, err
	}

	now := date.Now(ctx)
	entries := make([]*Entry, 0, len(assignments))
	for _, assignment := range assignments {
		entries = append(entries, newEntry(assignment, byAssignment[assignment.ID], now))
	}

	progress := &Progress{
		Student:     StudentRef{ID: student.ID, Name: student.Name},
		Average:     summarize(entries, scale),
		OnTime:      onTime(entries),
		Topics:      topics(entries, scale),
		Timeline:    timeline(entries),
		Assignments: make([]AssignmentProgress, len(entries)),
	}
	for i, entry := range entries {
		progress.Assignments[i] = AssignmentProgress{Assignment: column(entry.Assignment), Cell: cell(entry)}
	}

	return progress, nil
}

// onTime — пропущене знижує вчасність (рішення замовника, розділ 9). Ще не здане без
// простроченого дедлайну не рахується ні туди, ні туди.
func onTime(entries []*Entry) OnTime {
	var result OnTime
	for _, entry := range entries {
		switch {
		case entry.firstHandedIn():
			result.HandedIn++
			if !entry.IsLate {
				result.OnTime++
			}
		case entry.isMissing():
			result.Missed++
		}
	}
	if total := result.HandedIn + result.Missed; total > 0 {
		percent := int(math.Round(float64(result.OnTime) / float64(total) * 100))
		result.Percent = &percent
	}

	return result
}

// topics — теми в порядку курсу, «без теми» — у кінці. Тема зʼявляється, коли в ній є
// хоча б одне оцінене завдання.
func topics(entries []*Entry, scale models.GradingScale) []TopicProgress {
	var order []int64
	groups := map[int64][]*Entry{}
	for _, entry := range entries {
		var id int64
		if entry.Assignment.TopicID != nil {
			id = *entry.Assignment.TopicID
		}
		if _, seen := groups[id]; !seen {
			order = append(order, id)
		}
		groups[id] = append(groups[id], entry)
	}

	type ranked struct {
		progress TopicProgress
		topic    *models.Topic
	}
	var list []ranked
	for _, id := range order {
		group := groups[id]
		summary := summarize(group, scale)
		if summary == nil {
			continue
		}
		item := ranked{progress: TopicProgress{Summary: *summary}, topic: group[0].Assignment.Topic}
		if item.topic != nil {
			item.progress.Topic = &TopicRef{ID: item.topic.ID, Title: item.topic.Title}
		}
		switch {
		case summary.Grade >= strongFrom:
			item.progress.Level = new("strong")
		case summary.Grade <= weakUpTo:
			item.progress.Level = new("weak")
		}
		list = append(list, item)
	}

	// [topic === null, position, id]: без теми — у кінці.
	slices.SortStableFunc(list, func(a, b ranked) int {
		if c := cmp.Compare(boolRank(a.topic == nil), boolRank(b.topic == nil)); c != 0 {
			return c
		}
		if a.topic == nil {
			return 0
		}

		return cmp.Or(cmp.Compare(a.topic.Position, b.topic.Position), cmp.Compare(a.topic.ID, b.topic.ID))
	})

	result := make([]TopicProgress, len(list))
	for i, item := range list {
		result[i] = item.progress
	}

	return result
}

// timeline — оцінені завдання за датою оцінювання, для графіка.
func timeline(entries []*Entry) []TimelinePoint {
	var graded []*Entry
	for _, entry := range entries {
		if entry.counts() {
			graded = append(graded, entry)
		}
	}
	slices.SortStableFunc(graded, func(a, b *Entry) int {
		return cmp.Or(cmp.Compare(unix(a.Graded.GradedAt), unix(b.Graded.GradedAt)), cmp.Compare(a.Graded.ID, b.Graded.ID))
	})

	points := make([]TimelinePoint, len(graded))
	for i, entry := range graded {
		points[i] = TimelinePoint{
			AssignmentID: entry.Assignment.ID,
			Title:        entry.Assignment.Title,
			GradedAt:     entry.Graded.GradedAt,
			Percent:      entry.Graded.Percent.Float64(),
			Grade12:      entry.Graded.Grade12,
		}
	}

	return points
}

func unix(t *time.Time) int64 {
	if t == nil {
		return 0
	}

	return t.Unix()
}

func boolRank(b bool) int {
	if b {
		return 1
	}

	return 0
}

type CourseRef struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

// StudentCourses — курси, де людина вчиться (і архівні теж), нові зверху — як список
// «Мої курси», з якого PHP-сторінка прогресу брала курси учня.
func StudentCourses(ctx context.Context, userID int64) ([]CourseRef, error) {
	courses, err := model.Query[models.Course]().
		WhereIn("id", db.Table("enrollments").Select("course_id").
			WhereEq("user_id", userID).WhereEq("role", models.EnrollmentStudent)).
		OrderByDesc("created_at").
		OrderByDesc("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	refs := make([]CourseRef, len(courses))
	for i, c := range courses {
		refs[i] = CourseRef{ID: c.ID, Title: c.Title}
	}

	return refs, nil
}
