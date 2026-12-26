// Package reviews — екран перевірки однієї здачі (сторінка Inertia).
package reviews

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/openreviews"
	"app/actions/submissions"
	"app/handlers/reviewqueues"
	"app/handlers/submissionroute"
	"app/models"
	"app/policies"
)

// Show — здача з правильними відповідями, автоперевіркою, балами й нотатками та
// всіма спробами; розмова через усі спроби; черга курсу з тими самими фільтрами
// (з неї клієнт рахує «Наступна»). Лише персонал, що бачить учня (403).
func Show(r *web.Request) *web.Response {
	submission, err := submissionroute.Submission(r, policies.ReviewSubmission)
	if err != nil {
		return web.Fail(err)
	}
	filters, filter, err := reviewqueues.ReadFilters(r)
	if err != nil {
		return web.Fail(err)
	}

	page, err := submissions.LoadForReview(r, submission.ID)
	if err != nil {
		return web.Fail(err)
	}
	comments, err := submissions.Thread(r, &submission)
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	viewer, err := policies.LoadCourseViewer(r, page.Assignment.Course.ID, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	// Перевіряльник відкритого курсу (G17) бачить одну взяту роботу: без черги курсу,
	// без прізвища й групи учня.
	openReviewer := !viewer.CanReview()
	queue := []submissions.QueueItem{}
	if openReviewer {
		page.Student = submissions.ReviewStudent{ID: page.Student.ID, Name: openreviews.FirstName(page.Student.Name)}
		for i := range comments {
			if comments[i].Author != nil && comments[i].Author.ID == page.Student.ID {
				comments[i].Author.Name = page.Student.Name
			}
		}
	} else if queue, err = submissions.Queue(r, page.Assignment.Course.ID, viewer, filter); err != nil {
		return web.Fail(err)
	}
	canComment, err := auth.Can(r, policies.CommentSubmission(&submission))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Reviews/Show", inertia.Props{
		"submission": page,
		"comments":   comments,
		"queue":      queue,
		"filters":    filters,
		"can":        map[string]bool{"comment": canComment},
		"openReview": openReviewer,
	})
}
