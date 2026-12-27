// Package nmtscales — шкали переведення тестового бала НМТ у 100–200, по одній на рік.
package nmtscales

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

// Index — шкали й форма, куди вставляють список.
func Index(r *web.Request) *web.Response {
	if err := panel.Authorize(r, panel.Viewer(r).CanManageNmt()); err != nil {
		return web.Fail(err)
	}
	scales, err := nmt.Scales(r)
	if err != nil {
		return web.Fail(err)
	}

	return panel.Render(r, "Admin/Nmt/Scales", inertia.Props{"scales": scales}, nil)
}

type Form struct {
	Year   *int16  `json:"year"`
	Source *string `json:"source"`
	Points string  `json:"points"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Year, rule.Required, rule.Between[int16](nmt.MinYear, nmt.MaxYear)),
		rule.Field(&f.Source, rule.Required, rule.Max(255)),
		rule.Field(&f.Points, rule.Required, rule.Max(5000)),
	)
}

// Store записує шкалу року; наявну замінює.
func Store(r *web.Request) *web.Response {
	if err := panel.Authorize(r, panel.Viewer(r).CanManageNmt()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	points, err := nmt.ParseScale(form.Points)
	if err != nil {
		return web.Fail(err)
	}
	if err := nmt.SaveScale(r, *form.Year, form.Source, false, points); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Шкалу збережено")

	return web.Back()
}

// Destroy прибирає шкалу, якою не користуються опубліковані тести.
func Destroy(r *web.Request) *web.Response {
	if err := panel.Authorize(r, panel.Viewer(r).CanManageNmt()); err != nil {
		return web.Fail(err)
	}
	scale, err := model.FromRoute[models.NmtScale](r, "scale")
	if err != nil {
		return web.Fail(err)
	}
	if err := nmt.DeleteScale(r, &scale); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Шкалу видалено")

	return web.Back()
}
