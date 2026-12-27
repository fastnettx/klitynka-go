// Package nmtcoefficients — предметні коефіцієнти калькулятора конкурсного бала, набір на рік.
package nmtcoefficients

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/nmt"
	"app/handlers/admin/panel"
	"app/models"
)

// Index — набори за роками й форма, куди вставляють таблицю додатка.
func Index(r *web.Request) *web.Response {
	if err := panel.Authorize(r, panel.Viewer(r).CanManageNmt()); err != nil {
		return web.Fail(err)
	}
	sets, err := nmt.AllCoefficients(r)
	if err != nil {
		return web.Fail(err)
	}

	return panel.Render(r, "Admin/Nmt/Coefficients", inertia.Props{"sets": sets}, nil)
}

type Form struct {
	Year          *int16   `json:"year"`
	Source        string   `json:"source"`
	SupportFactor *float64 `json:"support_factor"`
	Rows          string   `json:"rows"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Year, rule.Required, rule.Between[int16](nmt.MinYear, nmt.MaxYear)),
		rule.Field(&f.Source, rule.Required, rule.Max(255)),
		rule.Field(&f.SupportFactor, rule.Required, rule.Between[float64](1, nmt.MaxSupportFactor)),
		rule.Field(&f.Rows, rule.Required, rule.Max(nmt.MaxCoefficientsText)),
	)
}

// Store записує набір року; наявний замінює.
func Store(r *web.Request) *web.Response {
	if err := panel.Authorize(r, panel.Viewer(r).CanManageNmt()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	specialties, err := nmt.ParseSpecialties(form.Rows)
	if err != nil {
		return web.Fail(err)
	}
	if err := nmt.SaveCoefficients(r, *form.Year, form.Source, models.NmtCoefficientData{
		SupportFactor: *form.SupportFactor, Specialties: specialties,
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Коефіцієнти збережено")

	return web.Back()
}

// Destroy прибирає набір року; калькулятор переходить на попередній або ховається.
func Destroy(r *web.Request) *web.Response {
	if err := panel.Authorize(r, panel.Viewer(r).CanManageNmt()); err != nil {
		return web.Fail(err)
	}
	set, err := model.FromRoute[models.NmtCoefficients](r, "coefficients")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &set); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Коефіцієнти видалено")

	return web.Back()
}
