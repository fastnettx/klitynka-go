// Package assignmentpublications — публікація завдання: кожен отримувач отримує здачу.
package assignmentpublications

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/assignments"
	"app/handlers/assignmentroute"
	"app/policies"
)

// Store видає завдання. Потрібні хоча б одна задача, хоча б один отримувач і дедлайн
// у майбутньому (або без дедлайну).
func Store(r *web.Request) *web.Response {
	assignment, viewer, err := assignmentroute.Assignment(r, policies.UpdateAssignment)
	if err != nil {
		return web.Fail(err)
	}

	if err := assignments.Publish(r, &assignment, viewer); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Завдання видано")

	return web.Back()
}
