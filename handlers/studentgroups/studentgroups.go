// Package studentgroups — перевід учня в іншу групу чи в індивідуальні.
package studentgroups

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/courses"
	"app/handlers/courseroute"
	"app/policies"
)

// Form — нова група; null — індивідуально. Поле обовʼязково має бути в запиті.
type Form struct {
	StudyGroupID *int64 `json:"study_group_id"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.StudyGroupID, rule.Present, rule.Integer))
}

func Update(r *web.Request) *web.Response {
	course, err := courseroute.Course(r, policies.ManageStudents)
	if err != nil {
		return web.Fail(err)
	}
	user, err := courseroute.User(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	group, err := courses.MoveStudent(r, &course, user.ID, form.StudyGroupID)
	if err != nil {
		return web.Fail(err)
	}

	toast := "Тепер учень навчається індивідуально"
	if group != nil {
		toast = "Переведено в групу «" + group.Name + "»"
	}
	inertia.Flash(r, "toast", toast)

	return web.Back()
}
