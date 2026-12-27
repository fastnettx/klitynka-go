// Package nmtattemptanswers — автозбереження відповіді в тесті НМТ. Ендпоїнт для fetch,
// а не для Inertia: 204 без тіла, помилки — JSON.
package nmtattemptanswers

import (
	"encoding/json"
	"encoding/json/jsontext"
	"net/http"
	"strconv"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/nmt"
	"app/handlers/nmtattempts"
)

// Form — `value` має бути в тілі (null очищує відповідь).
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

// Update зберігає відповідь на одну задачу.
func Update(r *web.Request) *web.Response {
	attempt, err := nmtattempts.Find(r)
	if err != nil {
		return web.Fail(err)
	}
	problemID, err := strconv.ParseInt(r.PathValue("problem"), 10, 64)
	if err != nil {
		return web.Fail(&web.Error{Status: http.StatusNotFound})
	}
	if _, err := r.Validate[Form](); err != nil {
		return web.Fail(err)
	}
	body, err := r.JSON[rawBody]()
	if err != nil {
		return web.Fail(err)
	}
	if err := nmt.Answer(r, attempt.ID, problemID, json.RawMessage(body.Value)); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
