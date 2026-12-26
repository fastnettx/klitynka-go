// Package puzzleanswers — відповідь учня або гостя на головоломку.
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
	"app/limits"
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
	puzzle, visitor, _, err := puzzles.Find(r)
	if err != nil {
		return web.Fail(err)
	}
	if visitor.Guest == nil {
		if err := auth.Authorize(r, policies.Puzzles(visitor.Viewer.Solver)); err != nil {
			return web.Fail(err)
		}
	}
	if _, err := r.Validate[Form](); err != nil {
		return web.Fail(err)
	}
	body, err := r.JSON[rawBody]()
	if err != nil {
		return web.Fail(err)
	}

	var outcome puzzleactions.Outcome
	if visitor.Guest != nil {
		// Гість: перевірка та сама, але результат лишається в його сесії. Пауза після
		// помилки — ще й за адресою IP: нова сесія її не знімає.
		solved := visitor.Guest[puzzle.ID].SolvedAt != nil
		if !solved {
			if err := limits.GuestPuzzleWait(r, puzzle.ID, puzzleactions.Cooldown); err != nil {
				return web.Fail(err)
			}
		}
		outcome, err = puzzleactions.SubmitGuest(r, visitor.Guest, &puzzle, json.RawMessage(body.Value))
		visitor.Save(r)
		if err == nil && !solved && !outcome.Correct {
			err = limits.GuestPuzzleMiss(r, puzzle.ID, puzzleactions.Cooldown)
		}
	} else {
		outcome, err = puzzleactions.Submit(r, visitor.UserID, &puzzle, json.RawMessage(body.Value))
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "puzzle_result", outcome)

	return web.Back()
}
