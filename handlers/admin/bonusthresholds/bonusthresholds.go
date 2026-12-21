// Package bonusthresholds — поріг зірок, за який учень отримує безкоштовне заняття.
package bonusthresholds

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/puzzles"
	"app/handlers/admin/panel"
)

type Form struct {
	Threshold *int `json:"threshold"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Threshold, rule.Required, rule.Integer, rule.Between(0, puzzles.MaxThreshold)))
}

// Update — новий поріг; 0 вимикає бонус. Зароблені заняття лишаються.
func Update(r *web.Request) *web.Response {
	if err := panel.Authorize(r, panel.Viewer(r).CanManageBonusLessons()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	if err := puzzles.SetThreshold(r, *form.Threshold); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Поріг збережено")

	return web.Back()
}
