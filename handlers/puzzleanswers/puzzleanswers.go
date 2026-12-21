// Package puzzleanswers — відповідь учня на головоломку.
package puzzleanswers

import (
	"encoding/json"
	"encoding/json/jsontext"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	puzzleactions "app/actions/puzzles"
	"app/handlers/puzzles"
	"app/models"
	"app/policies"
)

// Form — `value` має бути в тілі; його форму (рядок, індекс, список індексів)
// перевіряє answercheck.NormalizeAnswerValue.
type Form struct {
	Value any `json:"value"`
}

// rawBody — те саме значення сирим JSON: `1` і `"1"` для варіанта — різні відповіді.
type rawBody struct {
	Value jsontext.Value `json:"value"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Value, rule.Present))
}

// Store перевіряє відповідь одразу. Результат (правильно чи ні, зірки, нові відзнаки,
// зароблене заняття) сторінка читає з флешу `puzzle_result`.
func Store(r *web.Request) *web.Response {
	puzzle, viewer, _, err := puzzles.Find(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.Puzzles(viewer.Solver)); err != nil {
		return web.Fail(err)
	}
	if _, err := r.Validate[Form](); err != nil {
		return web.Fail(err)
	}
	body, err := r.JSON[rawBody]()
	if err != nil {
		return web.Fail(err)
	}

	outcome, err := puzzleactions.Submit(r, models.CurrentUser(r).ID, &puzzle, json.RawMessage(body.Value))
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "puzzle_result", outcome)

	return web.Back()
}
