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

	user := models.CurrentUser(r)
	page, err := submissions.LoadForStudent(r, submission.ID, user)
	if err != nil {
		return web.Fail(err)
	}

	// Розмова через усі спроби (G6). Батьки читатимуть її з G7; поки правило для
	// них таке саме, як для екрана здачі.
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
