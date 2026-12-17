// Package onboardings — екран «Хто ви?» для акаунта без ролі.
package onboardings

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/accounts"
	"app/actions/users"
	"app/models"
)

// Create — вибір ролі. Викладач іде на анкету, учень і батьки обирають тут.
func Create(r *web.Request) *web.Response {
	return inertia.Render("Onboarding/Index", inertia.Props{"name": models.CurrentUser(r).Name})
}

type ChooseRole struct {
	Role access.Role `json:"role"`
}

func (f *ChooseRole) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Role, rule.Required, rule.In(access.SelfAssignable...)))
}

// Store обирає роль учня чи батьків і веде на домашній екран.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ChooseRole]()
	if err != nil {
		return web.Fail(err)
	}

	if err := users.Onboard(r, models.CurrentUser(r).ID, form.Role); err != nil {
		return web.Fail(err)
	}

	return accounts.Home(r)
}
