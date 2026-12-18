// Package submissiongrades — «Оцінити» на екрані перевірки (форма Inertia).
package submissiongrades

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/submissions"
	"app/handlers/submissionroute"
	"app/models"
	"app/policies"
)

// MaxNote — ReviewMarksRequest::MAX_NOTE.
const MaxNote = 1000

// MaxMarks — скільки задач можна оцінити одним запитом.
const MaxMarks = 100

// Form — ReviewMarksRequest: задачі, чиї бали чи нотатки змінюються; інших не чіпаємо.
type Form struct {
	Problems []MarkForm `json:"problems"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Problems, rule.Present, rule.Max(MaxMarks)),
	)
}

// MarkForm — ProblemMark. Обидва поля обовʼязково в запиті: запис замінює і бал, і
// нотатку, тож пропущене поле тихо стерло б збережене. teacher_points = null —
// лишити бал автоперевірки.
type MarkForm struct {
	ProblemID     *int64           `json:"problem_id"`
	TeacherPoints *numeric.Decimal `json:"teacher_points"`
	TeacherNote   *string          `json:"teacher_note"`
}

func (m *MarkForm) Rules() validation.Rules {
	return validation.For(m,
		rule.Field(&m.ProblemID, rule.Required, distinctProblem{}),
		rule.Field(&m.TeacherPoints,
			rule.Present,
			rule.Min(0).Message("Points cannot be negative."),
			rule.DecimalBetween(0, 2).Message("Points can have at most two decimals."),
		),
		rule.Field(&m.TeacherNote, rule.Present, rule.Max(MaxNote)),
	)
}

// Marks — ReviewMarksRequest::getDto: нотатка обрізається, порожня — null.
func Marks(forms []MarkForm) []submissions.Mark {
	marks := make([]submissions.Mark, len(forms))
	for i, form := range forms {
		marks[i] = submissions.Mark{TeacherPoints: form.TeacherPoints}
		if form.ProblemID != nil {
			marks[i].ProblemID = *form.ProblemID
		}
		if form.TeacherNote != nil {
			if note := strings.TrimSpace(*form.TeacherNote); note != "" {
				marks[i].TeacherNote = &note
			}
		}
	}

	return marks
}

// distinctProblem — `problems.*.problem_id: distinct`: кожна задача в запиті лише
// раз. Як і в Laravel, помилку отримує кожен повтор, зокрема перший.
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
			return field.Fail(fmt.Sprintf("The %s field has a duplicate value.", field.Path))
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

// Update — дозволено для зданої чи оціненої роботи в активному курсі. Відмова
// (не здано, архів, учень вибув, задача без балів) — помилка `submission`; бал
// поза межами — під полем задачі. Назад — на екран перевірки з тими самими фільтрами.
func Update(r *web.Request) *web.Response {
	submission, err := submissionroute.Submission(r, policies.ReviewSubmission)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	graded, err := submissions.GradeByTeacher(r, submission.ID, models.CurrentUser(r).ID, Marks(form.Problems))
	if err != nil {
		return web.Fail(err)
	}

	toast := "Оцінено"
	if graded.Grade12 != nil {
		toast = fmt.Sprintf("Оцінено: %d", *graded.Grade12)
	}
	inertia.Flash(r, "toast", toast)

	return web.Back()
}
