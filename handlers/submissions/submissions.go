// Package submissions — екран здачі учня.
package submissions

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/submissions"
	"app/handlers/submissionroute"
	"app/models"
	"app/policies"
)

// Show — лише сам учень (і, з G7, його батьки). Правильні відповіді — лише коли
// answers_visible; бали за задачі — лише після оцінки.
func Show(r *web.Request) *web.Response {
	submission, err := submissionroute.Submission(r, policies.ViewSubmission)
	if err != nil {
		return web.Fail(err)
	}

	page, err := submissions.LoadForStudent(r, submission.ID, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Submissions/Show", inertia.Props{"submission": page})
}
