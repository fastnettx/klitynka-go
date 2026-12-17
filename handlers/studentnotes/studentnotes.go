// Package studentnotes — нотатки викладача про учня.
package studentnotes

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/courses"
	"app/handlers/courseroute"
	"app/models"
	"app/policies"
)

type Form struct {
	Body string `json:"body"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Body, rule.Required, rule.Max(2000)))
}

// Store — нотатку пише лише викладач курсу (адміністратор — ні).
func Store(r *web.Request) *web.Response {
	course, err := courseroute.Course(r, policies.ManageNotes)
	if err != nil {
		return web.Fail(err)
	}
	user, err := courseroute.User(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := courses.AddNote(r, &course, user.ID, models.CurrentUser(r).ID, form.Body); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Нотатку додано")

	return web.Back()
}

// Destroy — лише автор, поки він викладач курсу.
func Destroy(r *web.Request) *web.Response {
	note, err := courseroute.Note(r, policies.DeleteStudentNote)
	if err != nil {
		return web.Fail(err)
	}

	if err := courses.DeleteNote(r, &note); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Нотатку видалено")

	return web.Back()
}
