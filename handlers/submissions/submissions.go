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

// Show — сам учень або його привʼязані батьки (лише перегляд: is_own і accepts_work —
// false). Правильні відповіді — лише коли answers_visible; бали за задачі — лише після
// оцінки.
func Show(r *web.Request) *web.Response {
	submission, err := submissionroute.Submission(r, policies.ViewSubmission)
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	page, err := submissions.LoadForStudent(r, submission.ID, user)
	if err != nil {
		return web.Fail(err)
	}

	// Розмова через усі спроби (G6). Батьки її читають, але не пишуть
	// (policies.CommentSubmission їх не пускає).
	comments := []submissions.CommentProps{}
	canView, err := policies.CanViewSubmissionComments(r, user, &submission)
	if err != nil {
		return web.Fail(err)
	}
	if canView {
		if comments, err = submissions.Thread(r, &submission); err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Submissions/Show", inertia.Props{"submission": page, "comments": comments})
}
