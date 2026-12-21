// Package puzzlesections — вимикач розділу «Цікаві задачі» для всієї платформи.
package puzzlesections

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/puzzles"
	"app/handlers/admin/panel"
)

type Form struct {
	Enabled *bool `json:"enabled"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Enabled, rule.Required, rule.Boolean))
}

// Update вмикає або вимикає розділ. Головоломки, зірки й зароблені заняття лишаються.
func Update(r *web.Request) *web.Response {
	if err := panel.Authorize(r, panel.Viewer(r).CanEditPuzzle()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	if err := puzzles.SetEnabled(r, *form.Enabled); err != nil {
		return web.Fail(err)
	}

	if *form.Enabled {
		inertia.Flash(r, "toast", "Розділ увімкнено")
	} else {
		inertia.Flash(r, "toast", "Розділ вимкнено")
	}

	return web.Back()
}
