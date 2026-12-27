// Package nmtsections — вимикач розділу «Підготовка до НМТ».
package nmtsections

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/nmt"
	"app/handlers/admin/panel"
)

type Form struct {
	Enabled *bool `json:"enabled"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Enabled, rule.Required, rule.Boolean))
}

// Update вмикає або вимикає розділ; тести й спроби лишаються.
func Update(r *web.Request) *web.Response {
	if err := panel.Authorize(r, panel.Viewer(r).CanManageNmt()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if err := nmt.SetEnabled(r, *form.Enabled); err != nil {
		return web.Fail(err)
	}

	if *form.Enabled {
		inertia.Flash(r, "toast", "Розділ увімкнено")
	} else {
		inertia.Flash(r, "toast", "Розділ вимкнено")
	}

	return web.Back()
}
