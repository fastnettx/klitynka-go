// Package assignmentclosures — закриття завдання: новачкам більше не приходить, здач
// не приймає. Відкрити знову не можна.
package assignmentclosures

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/assignments"
	"app/handlers/assignmentroute"
	"app/policies"
)

// Store закриває опубліковане завдання.
func Store(r *web.Request) *web.Response {
	assignment, _, err := assignmentroute.Assignment(r, policies.UpdateAssignment)
	if err != nil {
		return web.Fail(err)
	}

	if err := assignments.Close(r, &assignment); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Завдання закрито")

	return web.Back()
}
