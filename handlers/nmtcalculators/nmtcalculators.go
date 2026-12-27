// Package nmtcalculators — калькулятор конкурсного бала. Рахує браузер: бали людини
// на сервер не надходять і ніде не зберігаються.
package nmtcalculators

import (
	"fmt"
	"net/http"

	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/nmt"
)

// Show — форма з коефіцієнтами найновішого року; доки їх не внесли, сторінки немає.
func Show(r *web.Request) *web.Response {
	set, err := nmt.LatestCoefficients(r)
	if err != nil {
		return web.Fail(err)
	}
	if set == nil {
		return web.Fail(&web.Error{Status: http.StatusNotFound})
	}
	head.Merge(r, head.Head{
		Title: fmt.Sprintf("Калькулятор конкурсного бала НМТ — правила %d року", set.Year),
		Description: fmt.Sprintf("Порахуйте конкурсний бал для вступу за балами НМТ і коефіцієнтами спеціальності. Правила прийому %d року.",
			set.Year),
	})

	return inertia.Render("Nmt/Calculator", inertia.Props{
		"year":           set.Year,
		"source":         set.Source,
		"support_factor": set.Data.V.SupportFactor,
		"specialties":    set.Data.V.Specialties,
	})
}
