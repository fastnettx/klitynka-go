// Package answerphotos — фото розвʼязку до задачі здачі. Ендпоїнти для fetch:
// 201 з вкладенням / 204, помилки — JSON.
package answerphotos

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/submissions"
	"app/attachments"
	"app/handlers/submissionroute"
	"app/models"
	"app/policies"
)

const wrongType = "Upload a JPG, PNG or WebP photo."

// Form — один файл. Перевіряємо і розширення, і справжній вміст: перейменований
// SVG чи HTML не пройде як фото.
type Form struct {
	File *web.Upload `json:"file"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.File,
			rule.Bail,
			rule.Required.Message("Choose a photo."),
			rule.Mimes(attachments.ImageMimes...).Message(wrongType),
			rule.Func(func(_ context.Context, field validation.Field) error {
				if upload, ok := field.Value.(*web.Upload); ok && !attachments.IsImage(upload) {
					return field.Fail(wrongType)
				}
				return nil
			}),
			rule.Max(attachments.PhotoMaxKilobytes).Message("The photo must be at most 10 MB."),
		),
	)
}

// Store — JPG, PNG чи WebP до 10 МБ, не більше 5 фото до задачі.
func Store(r *web.Request) *web.Response {
	submission, problem, err := submissionroute.WithProblem(r, policies.WorkSubmission)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	photo, err := submissions.AddPhoto(r, submission.ID, &problem, form.File)
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(attachments.ToProps(r, photo))
}

// Destroy — фото {photo} саме цієї відповіді (інакше 404).
func Destroy(r *web.Request) *web.Response {
	submission, problem, err := submissionroute.WithProblem(r, policies.WorkSubmission)
	if err != nil {
		return web.Fail(err)
	}
	photo, err := model.FromRoute[models.Attachment](r, "photo")
	if err != nil {
		return web.Fail(err)
	}

	if err := submissions.DeletePhoto(r, submission.ID, problem.ID, &photo); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
