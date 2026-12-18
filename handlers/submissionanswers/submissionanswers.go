// Package submissionanswers — автозбереження відповіді. Ендпоїнт для fetch, а не
// для Inertia: 204 без тіла, помилки — JSON (422 / 403 / 404 / 429).
package submissionanswers

import (
	"encoding/json"
	"encoding/json/jsontext"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/submissions"
	"app/handlers/submissionroute"
	"app/policies"
)

// Form — `value` має бути в тілі (null очищує відповідь). Форма значення залежить
// від типу задачі — її перевіряє answercheck.NormalizeAnswerValue.
type Form struct {
	Value any `json:"value"`
}

// rawBody — те саме значення сирим JSON: прив'язка до Form робить з кожного числа
// float64, а `1`, `1.0` і `"1"` для варіанта — різні відповіді (PHP `is_int`).
type rawBody struct {
	Value jsontext.Value `json:"value"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Value, rule.Present))
}

// Update — перша збережена відповідь переводить здачу «в роботу». Не можна після
// здачі, після дедлайну без пізньої здачі й у закритому завданні.
func Update(r *web.Request) *web.Response {
	submission, problem, err := submissionroute.WithProblem(r, policies.WorkSubmission)
	if err != nil {
		return web.Fail(err)
	}
	if _, err := r.Validate[Form](); err != nil {
		return web.Fail(err)
	}
	body, err := r.JSON[rawBody]()
	if err != nil {
		return web.Fail(err)
	}

	if err := submissions.SaveAnswer(r, submission.ID, &problem, json.RawMessage(body.Value)); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
