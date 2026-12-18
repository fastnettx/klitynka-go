package dashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/submissions"
	"app/models"
)

// Show — домашній екран. todo — «Сьогодні» учня: лише його власні здачі; у
// викладача чи батьків списки порожні.
func Show(r *web.Request) *web.Response {
	todo, err := submissions.TodoFor(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard", inertia.Props{"todo": todo})
}
