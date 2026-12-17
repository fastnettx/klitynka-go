// Package lessonrequests — заявка на пробне заняття з форми на лендінгу.
package lessonrequests

import (
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/lessonrequests"
	"app/limits"
	"app/models"
)

type Form struct {
	Name       string          `json:"name"`
	Contact    string          `json:"contact"`
	Subject    *models.Subject `json:"subject"`
	GradeLevel *int16          `json:"grade_level"`
	Comment    *string         `json:"comment"`
	// Website — пастка для ботів: людина цього поля не бачить.
	Website *string `json:"website"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Contact, rule.Required, rule.Min(5), rule.Max(100)),
		rule.Field(&f.Subject, rule.In(models.SubjectMath, models.SubjectAlgebra, models.SubjectGeometry)),
		rule.Field(&f.GradeLevel, rule.Between(1, 11)),
		rule.Field(&f.Comment, rule.Max(1000)),
		rule.Field(&f.Website, rule.Max(255)),
	)
}

// Store приймає заявку. Бот, що заповнив пастку, бачить той самий успіх, але нічого
// не зберігається й не надсилається.
func Store(r *web.Request) *web.Response {
	// Ліміт рахує й невалідні спроби — як проміжний шар у PHP-версії.
	if err := limits.LessonRequest(r); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	if form.Website == nil {
		request := lessonrequests.Request{
			Name: form.Name, Contact: form.Contact, Subject: form.Subject,
			GradeLevel: form.GradeLevel, Comment: form.Comment,
		}
		listURL := config.From(r).App.URL + "/admin/lesson-requests"
		if err := lessonrequests.Create(r, request, listURL); err != nil {
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "lessonRequested", form.Name)

	return web.Back()
}
