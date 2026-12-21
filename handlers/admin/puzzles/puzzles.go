// Package puzzles — головоломки в адмінці (G10): список зі статистикою, створення,
// редагування й видалення чернетки. Публікація й архів — пакет puzzlestatuses.
package puzzles

import (
	"context"
	"slices"
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/admin"
	"app/actions/puzzles"
	"app/handlers/admin/panel"
	"app/models"
)

// Index — усі головоломки; ?search= і ?status=.
func Index(r *web.Request) *web.Response {
	viewer := panel.Viewer(r)
	if err := panel.Authorize(r, viewer.CanViewPuzzles()); err != nil {
		return web.Fail(err)
	}

	status := models.PuzzleStatus(r.URL.Query().Get("status"))
	if !slices.Contains(models.PuzzleStatuses, status) {
		status = ""
	}
	search := panel.Search(r)

	rows, err := puzzles.AdminIndex(r, search, status)
	if err != nil {
		return web.Fail(err)
	}

	enabled, err := puzzles.Enabled(r)
	if err != nil {
		return web.Fail(err)
	}

	statuses := make([]admin.Option, len(models.PuzzleStatuses))
	for i, s := range models.PuzzleStatuses {
		statuses[i] = admin.Option{Value: s, Label: s.Label()}
	}

	return panel.Render(r, "Admin/Puzzles/Index", inertia.Props{
		"items":    rows,
		"filters":  inertia.Props{"search": panel.Nullable(search), "status": panel.Nullable(string(status))},
		"statuses": statuses,
		"enabled":  enabled,
	}, map[string]bool{
		"create": viewer.CanCreatePuzzle(),
		"update": viewer.CanEditPuzzle(),
	})
}

// Create — порожня форма.
func Create(r *web.Request) *web.Response {
	if err := panel.Authorize(r, panel.Viewer(r).CanCreatePuzzle()); err != nil {
		return web.Fail(err)
	}

	return panel.Render(r, "Admin/Puzzles/Form", inertia.Props{"puzzle": nil}, nil)
}

// Find — головоломка з {puzzle}, якщо правило адмінки дозволяє.
func Find(r *web.Request, allowed bool) (models.Puzzle, error) {
	if err := panel.Authorize(r, allowed); err != nil {
		return models.Puzzle{}, err
	}

	return model.FromRoute[models.Puzzle](r, "puzzle")
}

// Edit — форма з правильною відповіддю, рисунками й кнопками статусу.
func Edit(r *web.Request) *web.Response {
	viewer := panel.Viewer(r)
	puzzle, err := Find(r, viewer.CanEditPuzzle())
	if err != nil {
		return web.Fail(err)
	}
	detail, err := puzzles.AdminShow(r, &puzzle)
	if err != nil {
		return web.Fail(err)
	}

	return panel.Render(r, "Admin/Puzzles/Form", inertia.Props{"puzzle": detail}, map[string]bool{
		"delete": viewer.CanDeletePuzzle(&puzzle),
	})
}

// Form — поля головоломки; зміна — повна заміна.
type Form struct {
	Title      string            `json:"title"`
	Statement  string            `json:"statement"`
	Hint       *string           `json:"hint"`
	Solution   *string           `json:"solution"`
	AnswerType models.AnswerType `json:"answer_type"`
	AnswerSpec any               `json:"answer_spec"`
	Difficulty *int16            `json:"difficulty"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(120)),
		rule.Field(&f.Statement, rule.Required, rule.Max(10000)),
		rule.Field(&f.Hint, rule.Max(2000)),
		rule.Field(&f.Solution, rule.Max(10000)),
		rule.Field(&f.AnswerType, rule.Required, rule.In(models.PuzzleAnswerTypes...)),
		rule.Field(&f.AnswerSpec, rule.Present, specShape{}),
		rule.Field(&f.Difficulty, rule.Required, rule.Between[int16](puzzles.MinDifficulty, puzzles.MaxDifficulty)),
	)
}

// specShape — answer_spec має бути обʼєктом; null теж відмова (як у банку задач).
type specShape struct{}

func (specShape) Implicit() bool { return true }

func (specShape) Validate(_ context.Context, field validation.Field) error {
	switch field.Value.(type) {
	case map[string]any, []any:
		return nil
	}
	if field.Value == nil && field.Input() != nil {
		if _, sent := field.Input()["answer_spec"]; !sent {
			return nil // відсутність ловить rule.Present
		}
	}

	return field.Fail("The answer spec field must be an array.")
}

func (f *Form) fields() puzzles.Fields {
	return puzzles.Fields{
		Title: f.Title, Statement: f.Statement, Hint: f.Hint, Solution: f.Solution,
		AnswerType: f.AnswerType, AnswerSpec: f.AnswerSpec, Difficulty: *f.Difficulty,
	}
}

func editPath(id int64) string {
	return "/admin/puzzles/" + strconv.FormatInt(id, 10) + "/edit"
}

// Store — нова чернетка; далі форма, де можна додати рисунки й опублікувати.
func Store(r *web.Request) *web.Response {
	if err := panel.Authorize(r, panel.Viewer(r).CanCreatePuzzle()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	puzzle, err := puzzles.Create(r, models.CurrentUser(r).ID, form.fields())
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Чернетку збережено. Додайте малюнки й опублікуйте.")

	return web.Redirect(editPath(puzzle.ID))
}

// Update — повна заміна полів.
func Update(r *web.Request) *web.Response {
	puzzle, err := Find(r, panel.Viewer(r).CanEditPuzzle())
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	if err := puzzles.Update(r, &puzzle, form.fields()); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Зміни збережено")

	return web.Back()
}

// Destroy — лише чернетку.
func Destroy(r *web.Request) *web.Response {
	puzzle, err := model.FromRoute[models.Puzzle](r, "puzzle")
	if err != nil {
		return web.Fail(err)
	}
	if err := panel.Authorize(r, panel.Viewer(r).CanDeletePuzzle(&puzzle)); err != nil {
		return web.Fail(err)
	}

	if err := puzzles.Delete(r, &puzzle); err != nil {
		if message, ok := panel.RuleBroken(err); ok {
			return panel.Refuse(r, message)
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Чернетку видалено")

	return web.Redirect("/admin/puzzles")
}
