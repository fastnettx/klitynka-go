// Package useractivations — увімкнення й вимкнення акаунта в адмінці.
package useractivations

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/users"
	"app/handlers/admin/panel"
	"app/models"
)

type Form struct {
	IsActive *bool `json:"is_active"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.IsActive, rule.Required, rule.Boolean))
}

// Store — UpdateUserActivationService: свій акаунт вимкнути не можна; вимкнений
// користувач виходить на наступному запиті.
func Store(r *web.Request) *web.Response {
	viewer := panel.Viewer(r)
	if err := panel.Authorize(r, viewer.CanActivateUser()); err != nil {
		return web.Fail(err)
	}
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	if err := users.SetActive(r, user.ID, viewer.UserID, *form.IsActive); err != nil {
		if _, ok := panel.RuleBroken(err); ok {
			return panel.Refuse(r, "Свій акаунт вимкнути не можна")
		}
		return web.Fail(err)
	}

	if *form.IsActive {
		inertia.Flash(r, "toast", "Акаунт увімкнено")
	} else {
		inertia.Flash(r, "toast", "Акаунт вимкнено")
	}

	return web.Back()
}
