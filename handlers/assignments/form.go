package assignments

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/assignments"
	"app/handlers/assignmentroute"
	"app/handlers/courseroute"
	"app/models"
	"app/policies"
)

// Form — поля завдання для створення й зміни (AssignmentFieldsRequest): завжди
// надсилається все завдання. Чи належать групи, учні й задачі курсу та людині,
// перевіряє дія: тут лише форма. Intent "publish" — після збереження відкрити
// підтвердження видачі.
type Form struct {
	Title            string                  `json:"title"`
	Instructions     *string                 `json:"instructions"`
	TopicID          *int64                  `json:"topic_id"`
	Kind             models.AssignmentKind   `json:"kind"`
	DueAt            *time.Time              `json:"due_at"`
	AllowLate        *bool                   `json:"allow_late"`
	AttemptsLimit    *int                    `json:"attempts_limit"`
	ShowAnswersAfter models.ShowAnswersAfter `json:"show_answers_after"`
	Problems         []ItemForm              `json:"problems"`
	Targets          *TargetsForm            `json:"targets"`
	Intent           string                  `json:"intent"`

	// courseID — курс завдання: з маршруту курсу або самого завдання.
	courseID int64
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(assignments.MaxTitleLength)),
		rule.Field(&f.Instructions, rule.Max(assignments.MaxInstructionsLength)),
		rule.Field(&f.TopicID, rule.Message(
			model.Exists[models.Topic]().Where("course_id", f.courseID),
			"Choose a topic of this course.",
		)),
		rule.Field(&f.Kind, rule.Required, rule.In(assignments.Kinds...)),
		rule.Field(&f.AllowLate, rule.Required),
		rule.Field(&f.AttemptsLimit, rule.Required, rule.Between(1, assignments.MaxAttempts)),
		rule.Field(&f.ShowAnswersAfter, rule.Required, rule.In(assignments.ShowAnswersAfters...)),
		rule.Field(&f.Problems,
			rule.Present,
			rule.Max(assignments.MaxProblems).Message("An assignment can hold at most 50 problems."),
		),
		rule.Field(&f.Targets, rule.Required, onlyKeys{"course", "group_ids", "student_ids"}),
	)
}

// ItemForm — задача в завданні. Ключі поза problem_id і points ігноруються.
type ItemForm struct {
	ProblemID *int64 `json:"problem_id"`
	Points    *int   `json:"points"`
}

func (i *ItemForm) Rules() validation.Rules {
	return validation.For(i,
		rule.Field(&i.ProblemID, rule.Required, distinctProblem{}),
		rule.Field(&i.Points, rule.Required,
			rule.Between(1, assignments.MaxPoints).Message("Points for a problem must be from 1 to 100.")),
	)
}

// TargetsForm — отримувачі; порожні — можна для чернетки.
type TargetsForm struct {
	Course     *bool   `json:"course"`
	GroupIDs   []int64 `json:"group_ids"`
	StudentIDs []int64 `json:"student_ids"`
}

func (t *TargetsForm) Rules() validation.Rules {
	return validation.For(t,
		rule.Field(&t.Course, rule.Required),
		rule.Field(&t.GroupIDs, rule.Present, rule.Each(rule.Distinct)),
		rule.Field(&t.StudentIDs, rule.Present, rule.Each(rule.Distinct)),
	)
}

// distinctProblem — `problems.*.problem_id: distinct`: кожна задача лише раз. Як і в
// Laravel, помилку отримує кожен повтор, зокрема перший. rule.Distinct тут не
// підходить: усередині правил елемента він порівнює лише в межах самого елемента.
type distinctProblem struct{}

func (distinctProblem) Validate(_ context.Context, field validation.Field) error {
	parts := strings.Split(field.Path, ".")
	if len(parts) != 3 {
		return nil
	}
	index, err := strconv.Atoi(parts[1])
	if err != nil {
		return nil
	}
	list, _ := field.Input()["problems"].([]any)
	if index >= len(list) {
		return nil
	}
	value := problemIDOf(list[index])
	for i, item := range list {
		if i != index && problemIDOf(item) == value {
			return field.Fail("Each problem can be added only once.")
		}
	}

	return nil
}

func problemIDOf(item any) string {
	object, _ := item.(map[string]any)
	value, ok := object["problem_id"]
	if !ok || value == nil {
		return "<none>"
	}

	return fmt.Sprint(value)
}

// onlyKeys — `array:course,group_ids,student_ids`: обʼєкт лише з цими ключами.
type onlyKeys []string

func (keys onlyKeys) Validate(_ context.Context, field validation.Field) error {
	object, ok := field.Input()[field.Path].(map[string]any)
	if !ok {
		return nil // не обʼєкт — це вже помилка типу поля
	}
	for key := range object {
		allowed := false
		for _, k := range keys {
			allowed = allowed || k == key
		}
		if !allowed {
			return field.Fail("The :attribute field must be an array.")
		}
	}

	return nil
}

func (f *Form) fields() assignments.Fields {
	fields := assignments.Fields{
		Title:            strings.TrimSpace(f.Title),
		TopicID:          f.TopicID,
		Kind:             f.Kind,
		AllowLate:        *f.AllowLate,
		AttemptsLimit:    int16(*f.AttemptsLimit),
		ShowAnswersAfter: f.ShowAnswersAfter,
		Items:            make([]assignments.Item, len(f.Problems)),
		Targets: assignments.Targets{
			Course:     *f.Targets.Course,
			GroupIDs:   nonNil(f.Targets.GroupIDs),
			StudentIDs: nonNil(f.Targets.StudentIDs),
		},
	}
	if f.Instructions != nil {
		if trimmed := strings.TrimSpace(*f.Instructions); trimmed != "" {
			fields.Instructions = &trimmed
		}
	}
	// Той самий момент, записаний в UTC: `+02:00` не зсуває дедлайн.
	if f.DueAt != nil {
		due := f.DueAt.UTC()
		fields.DueAt = &due
	}
	for i, item := range f.Problems {
		fields.Items[i] = assignments.Item{ProblemID: *item.ProblemID, Points: int16(*item.Points)}
	}

	return fields
}

func nonNil(ids []int64) []int64 {
	if ids == nil {
		return []int64{}
	}

	return ids
}

// Store — нова чернетка; далі її редактор. З intent "publish" редактор одразу відкриє
// підтвердження видачі — уже для збереженої чернетки.
func Store(r *web.Request) *web.Response {
	course, viewer, err := courseroute.CourseFor(r, (*policies.CourseViewer).CanManageAssignments)
	if err != nil {
		return web.Fail(err)
	}
	form := Form{courseID: course.ID}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	assignment, err := assignments.Create(r, &course, viewer, form.fields())
	if err != nil {
		return web.Fail(err)
	}

	if form.Intent == "publish" {
		return web.Redirect(assignmentroute.PublishPath(course.ID, assignment.ID))
	}
	inertia.Flash(r, "toast", "Чернетку збережено")

	return web.Redirect(assignmentroute.Path(course.ID, assignment.ID))
}

// Update — чернетка змінюється повністю; після публікації — лише текст, тема,
// дедлайн, дозвіл здавати пізніше, і можна додати отримувачів.
func Update(r *web.Request) *web.Response {
	assignment, viewer, err := assignmentroute.Assignment(r, policies.UpdateAssignment)
	if err != nil {
		return web.Fail(err)
	}
	form := Form{courseID: assignment.CourseID}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if err := assignments.Update(r, &assignment, viewer, form.fields()); err != nil {
		return web.Fail(err)
	}

	if form.Intent == "publish" {
		return web.Redirect(assignmentroute.PublishPath(assignment.CourseID, assignment.ID))
	}
	if assignment.Status == models.AssignmentDraft {
		inertia.Flash(r, "toast", "Чернетку збережено")
	} else {
		inertia.Flash(r, "toast", "Зміни збережено")
	}

	return web.Back()
}

// Destroy — лише чернетку; опубліковане завдання тільки закривають.
func Destroy(r *web.Request) *web.Response {
	assignment, _, err := assignmentroute.Assignment(r, policies.DeleteAssignment)
	if err != nil {
		return web.Fail(err)
	}

	if err := assignments.Delete(r, &assignment); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Чернетку видалено")

	return web.Redirect(fmt.Sprintf("/courses/%d", assignment.CourseID))
}
