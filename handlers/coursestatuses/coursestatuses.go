// Package coursestatuses — перенести курс в архів або повернути з нього.
package coursestatuses

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/courses"
	"app/handlers/courseroute"
	"app/models"
	"app/policies"
)

type Form struct {
	Status models.CourseStatus `json:"status"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Status, rule.Required, rule.In(models.CourseActive, models.CourseArchived)))
}

func Update(r *web.Request) *web.Response {
	course, err := courseroute.Course(r, policies.ArchiveCourse)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	if err := courses.SetStatus(r, &course, form.Status); err != nil {
		return web.Fail(err)
	}

	toast := "Курс повернуто з архіву"
	if form.Status == models.CourseArchived {
		toast = "Курс перенесено в архів"
	}
	inertia.Flash(r, "toast", toast)

	return web.Back()
}
