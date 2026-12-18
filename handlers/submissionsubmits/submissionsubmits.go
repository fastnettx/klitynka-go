// Package submissionsubmits — «Здати роботу» (форма Inertia).
package submissionsubmits

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/submissions"
	"app/handlers/submissionroute"
	"app/models"
	"app/policies"
)

// Store — кожна відповідь проходить автоперевірку; без розгорнутих задач робота
// одразу оцінена. Відмова (уже здано, дедлайн, закрите) — помилка `submission`.
func Store(r *web.Request) *web.Response {
	submission, err := submissionroute.Submission(r, policies.WorkSubmission)
	if err != nil {
		return web.Fail(err)
	}

	submitted, err := submissions.Submit(r, submission.ID)
	if err != nil {
		return web.Fail(err)
	}

	toast := "Роботу здано"
	if submitted.Status == models.SubmissionGraded {
		toast = "Роботу здано й оцінено"
	}
	inertia.Flash(r, "toast", toast)

	return web.Redirect(submissionroute.Path(submission.ID))
}
