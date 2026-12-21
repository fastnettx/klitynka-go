// Package bonuslessons — бонусні заняття в адмінці (G10): усі зароблені заняття й поріг
// зірок. «Проведено» — спільний обробник bonuslessonredemptions.
package bonuslessons

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/puzzles"
	"app/handlers/admin/panel"
)

// Index — спершу заняття, що чекають; ?pending=1 — лише вони.
func Index(r *web.Request) *web.Response {
	viewer := panel.Viewer(r)
	if err := panel.Authorize(r, viewer.CanViewBonusLessons()); err != nil {
		return web.Fail(err)
	}

	pending := panel.Ternary(r, "pending")
	rows, err := puzzles.AllBonusLessons(r, pending != nil && *pending)
	if err != nil {
		return web.Fail(err)
	}
	threshold, err := puzzles.Threshold(r)
	if err != nil {
		return web.Fail(err)
	}

	return panel.Render(r, "Admin/BonusLessons/Index", inertia.Props{
		"items":     rows,
		"threshold": threshold,
		"filters":   inertia.Props{"pending": pending},
	}, map[string]bool{"manage": viewer.CanManageBonusLessons()})
}
