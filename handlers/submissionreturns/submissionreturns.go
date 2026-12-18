// Package submissionreturns — «Повернути на доопрацювання» (форма Inertia).
package submissionreturns

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/submissions"
	"app/handlers/submissiongrades"
	"app/handlers/submissionroute"
	"app/models"
	"app/policies"
)

// Form — ReturnSubmissionRequest: повернення може водночас зберегти бали й нотатки —
// вони лишаться в старій спробі як історія. Без `problems` бали не змінюються.
type Form struct {
	Problems []submissiongrades.MarkForm `json:"problems"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Problems, rule.Max(submissiongrades.MaxMarks)),
	)
}

// Store — спроба стає `returned`, учень отримує нову з копією відповідей і фото.
// Дозволено для зданої чи оціненої роботи, поки завдання відкрите й спроби лишились;
// дедлайн на нову спробу не діє. Відмова — помилка `submission`.
func Store(r *web.Request) *web.Response {
	submission, err := submissionroute.Submission(r, policies.ReviewSubmission)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := submissions.Return(r, submission.ID, models.CurrentUser(r).ID, submissiongrades.Marks(form.Problems)); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Роботу повернуто на доопрацювання")

	return web.Back()
}
