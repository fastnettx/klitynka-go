// Package nmtpublications — публікація тесту НМТ.
package nmtpublications

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/nmt"
	"app/handlers/admin/nmttests"
)

type Form struct {
	Published *bool `json:"published"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Published, rule.Required, rule.Boolean))
}

// Update публікує тест або ховає його від учнів.
func Update(r *web.Request) *web.Response {
	test, err := nmttests.Find(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if err := nmt.SetPublished(r, &test, *form.Published); err != nil {
		return web.Fail(err)
	}

	if *form.Published {
		inertia.Flash(r, "toast", "Тест опубліковано")
	} else {
		inertia.Flash(r, "toast", "Тест приховано")
	}

	return web.Back()
}
