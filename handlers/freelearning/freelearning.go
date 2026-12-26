// Package freelearning — відкрита сторінка «Навчання без оплати» (G17): що це, які
// обмеження, список відкритих курсів. Бачить і гість.
package freelearning

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/access"
	actions "app/actions/freelearning"
	"app/models"
)

// Show — сторінка розділу. Вимкнений розділ — 404, як і вимкнені головоломки.
func Show(r *web.Request) *web.Response {
	enabled, err := actions.Enabled(r)
	if err != nil {
		return web.Fail(err)
	}
	if !enabled {
		return web.Abort(http.StatusNotFound)
	}
	limit, err := actions.Limit(r)
	if err != nil {
		return web.Fail(err)
	}

	// viewer: guest — гість; student — може вступати; unverified — учень без
	// підтвердженої пошти; other — викладач, батьки чи акаунт без ролі.
	viewer, userID := "guest", int64(0)
	var usage *actions.Usage
	if user := models.CurrentUser(r); user != nil {
		userID, viewer = user.ID, "other"
		student, err := access.HasRole(r, user.ID, access.Student)
		if err != nil {
			return web.Fail(err)
		}
		if student {
			viewer = "student"
			if user.EmailVerifiedAt == nil {
				viewer = "unverified"
			}
			used, err := actions.UsageOf(r, user.ID)
			if err != nil {
				return web.Fail(err)
			}
			usage = &used
		}
	}
	courses, err := actions.OpenCourses(r, userID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Free/Show", inertia.Props{
		"courses": courses,
		"limit":   limit,
		"usage":   usage,
		"viewer":  viewer,
	})
}
