// Package problemfigures — рисунки задачі: додати й видалити.
package problemfigures

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/problems"
	"app/attachments"
	"app/handlers/problemroute"
	"app/models"
	"app/policies"
)

const wrongType = "Upload a PNG, JPG or WebP image."

// Form — один файл. Тип перевіряємо і за розширенням, і за вмістом: перейменований
// SVG чи HTML не пройде.
type Form struct {
	File *web.Upload `json:"file"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.File,
			rule.Bail,
			rule.Required,
			rule.Mimes(attachments.ImageMimes...).Message(wrongType),
			rule.Func(func(_ context.Context, field validation.Field) error {
				if upload, ok := field.Value.(*web.Upload); ok && !attachments.IsImage(upload) {
					return field.Fail(wrongType)
				}
				return nil
			}),
			rule.Max(attachments.MaxKilobytes).Message("The image must be at most 5 MB."),
		),
	)
}

// Store додає рисунок; сторінка редактора перезавантажить задачу разом із ним.
func Store(r *web.Request) *web.Response {
	problem, err := problemroute.Problem(r, policies.UpdateProblem)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := problems.AddFigure(r, &problem, form.File); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Destroy — рисунок {figure} саме цієї задачі.
func Destroy(r *web.Request) *web.Response {
	problem, err := problemroute.Problem(r, policies.UpdateProblem)
	if err != nil {
		return web.Fail(err)
	}
	figure, err := model.FromRoute[models.Attachment](r, "figure")
	if err != nil {
		return web.Fail(err)
	}

	if err := problems.DeleteFigure(r, &problem, &figure); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Малюнок видалено")

	return web.Back()
}
