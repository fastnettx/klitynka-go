// Package gradingscales — шкала оцінок курсу.
package gradingscales

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/gradebook"
	"app/handlers/courseroute"
	"app/models"
	"app/policies"
)

// Form — UpdateGradingScaleRequest: рівно 12 рядків, по одному на оцінку 1–12.
type Form struct {
	Thresholds []ThresholdForm `json:"thresholds"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Thresholds, rule.Required, rule.Size(12)))
}

// ThresholdForm — найменший цілий відсоток для оцінки.
type ThresholdForm struct {
	Grade *int `json:"grade"`
	Min   *int `json:"min"`
}

func (t *ThresholdForm) Rules() validation.Rules {
	return validation.For(t,
		rule.Field(&t.Grade, rule.Required, rule.Between(1, 12), distinctGrade{}),
		rule.Field(&t.Min, rule.Required, rule.Between(0, 100)),
	)
}

// thresholds — пороги від 12 до 1 (getDto у PHP).
func (f *Form) thresholds() []models.GradeThreshold {
	rows := make([]models.GradeThreshold, len(f.Thresholds))
	for i, t := range f.Thresholds {
		rows[i] = models.GradeThreshold{Grade: *t.Grade, Min: *t.Min}
	}
	slices.SortStableFunc(rows, func(a, b models.GradeThreshold) int { return b.Grade - a.Grade })

	return rows
}

// distinctGrade — `thresholds.*.grade: distinct`: кожна оцінка лише раз. Помилку
// отримує кожен повтор, як у Laravel (див. distinctProblem у завданнях).
type distinctGrade struct{}

func (distinctGrade) Validate(_ context.Context, field validation.Field) error {
	parts := strings.Split(field.Path, ".")
	if len(parts) != 3 {
		return nil
	}
	index, err := strconv.Atoi(parts[1])
	if err != nil {
		return nil
	}
	list, _ := field.Input()["thresholds"].([]any)
	if index >= len(list) {
		return nil
	}
	value := gradeOf(list[index])
	for i, item := range list {
		if i != index && gradeOf(item) == value {
			return field.Fail("The " + field.Path + " field has a duplicate value.")
		}
	}

	return nil
}

func gradeOf(item any) any {
	row, _ := item.(map[string]any)

	return row["grade"]
}

// Update — нові пороги: викладач курсу чи адміністратор, лише активний курс. Оцінки
// курсу перераховуються в черзі; відсотки не змінюються.
func Update(r *web.Request) *web.Response {
	course, err := courseroute.Course(r, policies.ManageGradingScale)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	if err := gradebook.UpdateScale(r, course.ID, form.thresholds()); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Шкалу збережено. Оцінки курсу перераховуються.")

	return web.Back()
}
