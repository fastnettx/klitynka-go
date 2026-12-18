// Package submissioncomments — новий коментар до здачі. Ендпоїнт для fetch, а не для
// Inertia: 201 з коментарем, помилки — JSON (422 / 403 / 404 / 429). Список
// коментарів — prop сторінок здачі й перевірки.
package submissioncomments

import (
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/submissions"
	"app/handlers/submissionroute"
	"app/models"
	"app/policies"
)

// Form — StoreCommentRequest. problem_id — задача цього завдання; null — про всю роботу.
type Form struct {
	Body      string `json:"body"`
	ProblemID *int64 `json:"problem_id"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Body, rule.Required, rule.Max(submissions.MaxCommentLength)),
	)
}

// Store — пишуть сам учень і той, хто перевіряє. Не в архівному курсі й не до
// роботи учня, що вибув (помилка `submission`); чужа задача — помилка `problem_id`.
func Store(r *web.Request) *web.Response {
	submission, err := submissionroute.Submission(r, policies.CommentSubmission)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	comment, err := submissions.CreateComment(r, submission.ID, models.CurrentUser(r), strings.TrimSpace(form.Body), form.ProblemID)
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(comment)
}
