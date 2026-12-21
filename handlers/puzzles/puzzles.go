// Package puzzles — розділ «Цікаві задачі»: список головоломок із зірками й відзнаками
// учня та сторінка однієї головоломки.
package puzzles

import (
	"net/http"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/puzzles"
	"app/models"
	"app/policies"
)

// Index — опубліковані головоломки з фільтрами з адреси. Учень бачить ще свої зірки,
// відзнаки й шлях до бонусного заняття; викладач і адміністратор — лише список.
func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	viewer, err := policies.LoadPuzzleViewer(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.Puzzles(viewer.CanView())); err != nil {
		return web.Fail(err)
	}

	query := r.URL.Query()
	difficulty, _ := strconv.Atoi(query.Get("difficulty"))
	filter := puzzles.NewFilter(query.Get("show"), difficulty)

	cards, err := puzzles.Index(r, user.ID, filter)
	if err != nil {
		return web.Fail(err)
	}
	courses, err := puzzles.CoursesOf(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	props := inertia.Props{
		"puzzles": cards,
		"filters": filter,
		"courses": courses,
		"can":     map[string]bool{"solve": viewer.Solver},
		"summary": nil,
		"bonus":   nil,
	}
	if viewer.Solver {
		summary, err := puzzles.SummaryOf(r, user.ID)
		if err != nil {
			return web.Fail(err)
		}
		bonus, err := puzzles.BonusOf(r, user.ID, summary.Stars)
		if err != nil {
			return web.Fail(err)
		}
		props["summary"], props["bonus"] = summary, bonus
	}

	return inertia.Render("Puzzles/Index", props)
}

// Find — головоломка з {puzzle}, якщо людина може її відкрити: чернетка й чужа
// архівна — 404, ніби їх немає; розділ не для цієї ролі — 403.
func Find(r *web.Request) (models.Puzzle, policies.PuzzleViewer, puzzles.State, error) {
	user := models.CurrentUser(r)
	viewer, err := policies.LoadPuzzleViewer(r, user.ID)
	if err != nil {
		return models.Puzzle{}, viewer, puzzles.State{}, err
	}
	if err := auth.Authorize(r, policies.Puzzles(viewer.CanView())); err != nil {
		return models.Puzzle{}, viewer, puzzles.State{}, err
	}

	puzzle, err := model.FromRoute[models.Puzzle](r, "puzzle")
	if err != nil {
		return puzzle, viewer, puzzles.State{}, err
	}
	state, err := puzzles.StateOf(r, puzzle.ID, user.ID)
	if err != nil {
		return puzzle, viewer, state, err
	}
	if !viewer.CanOpen(&puzzle, state.IsSolved) {
		return puzzle, viewer, state, &web.Error{Status: http.StatusNotFound}
	}

	return puzzle, viewer, state, nil
}

// Show — умова й поле відповіді. Правильної відповіді в props немає; розвʼязок — лише
// після правильної відповіді, підказка — після першої спроби.
func Show(r *web.Request) *web.Response {
	puzzle, viewer, state, err := Find(r)
	if err != nil {
		return web.Fail(err)
	}

	view, err := puzzles.Show(r, &puzzle, state, viewer.Staff && !viewer.Solver)
	if err != nil {
		return web.Fail(err)
	}
	next, err := puzzles.NextUnsolved(r, models.CurrentUser(r).ID, puzzle.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Puzzles/Show", inertia.Props{
		"puzzle": view,
		"state":  state,
		"next":   next,
		"can":    map[string]bool{"solve": viewer.Solver && !view.IsArchived},
	})
}

// Enabled закриває розділ, коли адміністратор його вимкнув: сторінки головоломок
// відповідають 404 усім, а керування лишається в адмінці. Рейтинг курсу закриває
// сам обробник leaderboards — він лишається тим, хто відмічає заняття проведеними.
type Enabled struct{}

func (Enabled) Handle(r *web.Request, next web.Next) *web.Response {
	enabled, err := puzzles.Enabled(r)
	if err != nil {
		return web.Fail(err)
	}
	if !enabled {
		return web.Fail(&web.Error{Status: http.StatusNotFound})
	}

	return next(r)
}
