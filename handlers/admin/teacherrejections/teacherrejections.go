// Package teacherrejections — «Відхилити» заявку викладача з причиною.
package teacherrejections

import (
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/users"
	"app/handlers/admin/panel"
	"app/models"
)

// Form — причина відмови; її отримає заявник у листі.
type Form struct {
	Reason string `json:"reason"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reason, rule.Required, rule.Max(1000)))
}

// Store — RejectTeacherApplicationService. Уже вирішена заявка — сповіщення.
func Store(r *web.Request) *web.Response {
	viewer := panel.Viewer(r)
	if err := panel.Authorize(r, viewer.CanReviewTeacherApplications()); err != nil {
		return web.Fail(err)
	}
	application, err := model.FromRoute[models.TeacherApplication](r, "application")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	if err := users.Reject(r, application.ID, viewer.UserID, form.Reason, config.From(r).App.URL); err != nil {
		if _, ok := panel.RuleBroken(err); ok {
			return panel.Refuse(r, "Заявку вже розглянуто")
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Заявку відхилено")

	return web.Back()
}
