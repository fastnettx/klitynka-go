// Package gradingscales — шкали оцінок в адмінці: усі видно, змінити можна лише
// системну (GradingScaleResource); шкали курсів змінює викладач у застосунку.
package gradingscales

import (
	"fmt"
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/admin"
	"app/actions/gradebook"
	"app/handlers/admin/panel"
	"app/input"
	"app/models"
)

// Index — спершу системна, далі шкали курсів; без сторінок. ?kind=system|course.
func Index(r *web.Request) *web.Response {
	viewer := panel.Viewer(r)
	if err := panel.Authorize(r, viewer.CanViewGradingScales()); err != nil {
		return web.Fail(err)
	}

	kind := r.URL.Query().Get("kind")
	if kind != admin.ScaleSystem && kind != admin.ScaleCourse {
		kind = ""
	}
	search := panel.Search(r)
	scales, err := admin.Scales(r, search, kind, viewer.CanEditGradingScale)
	if err != nil {
		return web.Fail(err)
	}

	return panel.Render(r, "Admin/GradingScales/Index", inertia.Props{
		"items":   scales,
		"filters": inertia.Props{"search": panel.Nullable(search), "kind": panel.Nullable(kind)},
	}, nil)
}

// scale — шкала з {scale}, якщо її можна змінити (лише системна й courses.update).
func scale(r *web.Request) (models.GradingScale, error) {
	found, err := model.FromRoute[models.GradingScale](r, "scale")
	if err != nil {
		return found, err
	}
	systemID, err := admin.SystemScaleID(r)
	if err != nil {
		return found, err
	}

	return found, panel.Authorize(r, panel.Viewer(r).CanEditGradingScale(found.ID == systemID))
}

// ScaleProps — пороги системної шкали від 12 до 1.
type ScaleProps struct {
	ID         int64                   `json:"id"`
	Name       string                  `json:"name"`
	Thresholds []models.GradeThreshold `json:"thresholds"`
}

// Edit — форма порогів системної шкали; шкала курсу — 403.
func Edit(r *web.Request) *web.Response {
	found, err := scale(r)
	if err != nil {
		return web.Fail(err)
	}

	return panel.Render(r, "Admin/GradingScales/Edit", inertia.Props{
		"scale": ScaleProps{ID: found.ID, Name: found.Name, Thresholds: admin.SortedThresholds(found.Thresholds.V)},
	}, nil)
}

// Form — пороги оцінок 12…2 (оцінка 1 завжди від 0%).
type Form struct {
	Min12 *int `json:"min_12"`
	Min11 *int `json:"min_11"`
	Min10 *int `json:"min_10"`
	Min9  *int `json:"min_9"`
	Min8  *int `json:"min_8"`
	Min7  *int `json:"min_7"`
	Min6  *int `json:"min_6"`
	Min5  *int `json:"min_5"`
	Min4  *int `json:"min_4"`
	Min3  *int `json:"min_3"`
	Min2  *int `json:"min_2"`
}

// fields — поля від 12 до 2.
func (f *Form) fields() []**int {
	return []**int{&f.Min12, &f.Min11, &f.Min10, &f.Min9, &f.Min8, &f.Min7, &f.Min6, &f.Min5, &f.Min4, &f.Min3, &f.Min2}
}

func (f *Form) Rules() validation.Rules {
	fields := f.fields()
	rules := make([]validation.FieldRules, len(fields))
	for i, field := range fields {
		rules[i] = rule.Field(field, rule.Required, rule.Integer, rule.Between(1, 100))
	}

	return validation.For(f, rules...)
}

// thresholds — від 12 до 1; оцінка 1 — від 0%.
func (f *Form) thresholds() []models.GradeThreshold {
	rows := make([]models.GradeThreshold, 0, 12)
	for i, field := range f.fields() {
		rows = append(rows, models.GradeThreshold{Grade: 12 - i, Min: **field})
	}

	return append(rows, models.GradeThreshold{Grade: 1, Min: 0})
}

// scaleErrors — правила дії англійською, адмінка — українською (EditGradingScale::ERRORS).
var scaleErrors = map[string]string{
	gradebook.LowestMustStartAtZero: "Оцінка 1 має починатися з 0%.",
	gradebook.MustGrow:              "Кожна вища оцінка має починатися з вищого відсотка.",
}

// Update — нові пороги системної шкали; наявні курси отримують копію старих.
func Update(r *web.Request) *web.Response {
	if _, err := scale(r); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	thresholds := form.thresholds()
	if err := gradebook.UpdateSystemScale(r, thresholds); err != nil {
		message, ok := panel.RuleBroken(err)
		if !ok {
			return web.Fail(err)
		}
		return web.Fail(errorNextToField(thresholds, message))
	}

	inertia.Flash(r, "toast", "Пороги збережено. Їх отримають нові курси.")

	return web.Back()
}

// errorNextToField — дія каже лише, що пороги не ростуть. Адмін бачить помилку біля
// першої оцінки, поріг якої не вищий за поріг попередньої, а не вгорі форми; інакше —
// біля оцінки 12.
func errorNextToField(thresholds []models.GradeThreshold, message string) error {
	minByGrade := map[int]int{}
	for _, t := range thresholds {
		minByGrade[t.Grade] = t.Min
	}
	for grade := 2; grade <= 12; grade++ {
		lower := minByGrade[grade-1]
		if minByGrade[grade] <= lower {
			return input.Invalid("min_"+strconv.Itoa(grade), fmt.Sprintf("Має бути більше, ніж поріг оцінки %d (%d%%).", grade-1, lower))
		}
	}
	if text, ok := scaleErrors[message]; ok {
		message = text
	}

	return input.Invalid("min_12", message)
}
