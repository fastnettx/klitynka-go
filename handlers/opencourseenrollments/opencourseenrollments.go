// Package opencourseenrollments — вступ учня у відкритий курс без коду (G17).
package opencourseenrollments

import (
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/courses"
	"app/limits"
	"app/models"
)

// Store записує учня в курс із {course} і веде на сторінку курсу. Спроби рахуються
// тим самим лічильником, що й вступ за кодом.
func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if err := limits.Join(r, user.ID); err != nil {
		return web.Fail(err)
	}
	id, err := strconv.ParseInt(r.PathValue("course"), 10, 64)
	if err != nil {
		return web.Abort(404)
	}

	course, err := courses.JoinOpen(r, user, id)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Ви в курсі «"+course.Title+"»")

	return web.Redirect("/courses/" + strconv.FormatInt(course.ID, 10))
}
