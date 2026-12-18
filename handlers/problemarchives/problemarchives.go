// Package problemarchives — архів задачі: перенести й повернути.
package problemarchives

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/problems"
	"app/handlers/problemroute"
	"app/policies"
)

func Store(r *web.Request) *web.Response {
	problem, err := problemroute.Problem(r, policies.UpdateProblem)
	if err != nil {
		return web.Fail(err)
	}

	if err := problems.Archive(r, &problem); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Задачу перенесено в архів")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	problem, err := problemroute.Problem(r, policies.UpdateProblem)
	if err != nil {
		return web.Fail(err)
	}

	if err := problems.Restore(r, &problem); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Задачу повернуто з архіву")

	return web.Back()
}
