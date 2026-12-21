// Package puzzlestatuses — опублікувати головоломку, сховати в архів, повернути з архіву.
package puzzlestatuses

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/puzzles"
	"app/handlers/admin/panel"
	adminpuzzles "app/handlers/admin/puzzles"
	"app/models"
)

type Form struct {
	Status models.PuzzleStatus `json:"status"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Status, rule.Required, rule.In(models.PuzzleStatuses...)))
}

var toasts = map[models.PuzzleStatus]string{
	models.PuzzlePublished: "Головоломку опубліковано",
	models.PuzzleArchived:  "Головоломку сховано в архів",
}

// Update — зміна статусу; недозволений перехід — сповіщенням.
func Update(r *web.Request) *web.Response {
	puzzle, err := adminpuzzles.Find(r, panel.Viewer(r).CanEditPuzzle())
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	if err := puzzles.SetStatus(r, &puzzle, form.Status); err != nil {
		if message, ok := panel.RuleBroken(err); ok {
			return panel.Refuse(r, message)
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", toasts[form.Status])

	return web.Back()
}
