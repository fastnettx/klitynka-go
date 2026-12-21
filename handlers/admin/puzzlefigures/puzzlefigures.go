// Package puzzlefigures — рисунки головоломки: додати й видалити. Обмеження файла —
// ті самі, що в рисунків задач банку.
package puzzlefigures

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/puzzles"
	"app/handlers/admin/panel"
	adminpuzzles "app/handlers/admin/puzzles"
	"app/handlers/problemfigures"
	"app/models"
)

// Store додає рисунок; форма перезавантажить головоломку разом із ним.
func Store(r *web.Request) *web.Response {
	puzzle, err := adminpuzzles.Find(r, panel.Viewer(r).CanEditPuzzle())
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[problemfigures.Form]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := puzzles.AddFigure(r, &puzzle, form.File); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Destroy — рисунок {figure} саме цієї головоломки.
func Destroy(r *web.Request) *web.Response {
	puzzle, err := adminpuzzles.Find(r, panel.Viewer(r).CanEditPuzzle())
	if err != nil {
		return web.Fail(err)
	}
	figure, err := model.FromRoute[models.Attachment](r, "figure")
	if err != nil {
		return web.Fail(err)
	}

	if err := puzzles.DeleteFigure(r, &puzzle, &figure); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Малюнок видалено")

	return web.Back()
}
