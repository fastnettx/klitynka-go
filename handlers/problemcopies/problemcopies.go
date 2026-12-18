// Package problemcopies — копія задачі разом із рисунками.
package problemcopies

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/problems"
	"app/handlers/problemroute"
	"app/models"
	"app/policies"
)

// Store — копія; викладач одразу потрапляє в її редактор.
func Store(r *web.Request) *web.Response {
	problem, err := problemroute.Problem(r, policies.DuplicateProblem)
	if err != nil {
		return web.Fail(err)
	}

	copy, err := problems.Duplicate(r, &problem, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Копію створено. Змініть її, як потрібно.")

	return web.Redirect(problemroute.Path(copy.ID))
}
