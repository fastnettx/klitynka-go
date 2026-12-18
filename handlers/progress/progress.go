// Package progress — прогрес учня: середня, вчасність, теми й оцінки в часі.
package progress

import (
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/gradebook"
	"app/models"
	"app/policies"
)

// Show — прогрес по одному курсу з тих, де людина вчиться. Курс — у адресі
// (`?course=`), щоб після оновлення сторінки лишався той самий; без нього чи з чужим —
// перший у списку.
func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	courses, err := gradebook.StudentCourses(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	var selected *int64
	if len(courses) > 0 {
		selected = &courses[0].ID
	}
	if requested, err := strconv.ParseInt(r.URL.Query().Get("course"), 10, 64); err == nil {
		for i := range courses {
			if courses[i].ID == requested {
				selected = &courses[i].ID
			}
		}
	}

	var progress *gradebook.Progress
	if selected != nil {
		if err := auth.Authorize(r, policies.ViewProgress(*selected, user.ID)); err != nil {
			return web.Fail(err)
		}
		course, err := model.Find[models.Course](r, *selected)
		if err != nil {
			return web.Fail(err)
		}
		if progress, err = gradebook.StudentProgress(r, &course, user); err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Progress/Show", inertia.Props{
		"courses":  courses,
		"selected": selected,
		"progress": progress,
	})
}
