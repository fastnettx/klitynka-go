package dashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/submissions"
	"app/models"
)

// Show — домашній екран. todo — «Сьогодні» учня: лише його власні здачі; у
// викладача чи батьків списки порожні. teaching — головна викладача (черга
// перевірки, дедлайни, боржники) з активних курсів, де людина викладач чи асистент;
// в учня — нулі й порожні списки. Який вигляд показати, вирішує сторінка за роллю.
func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	todo, err := submissions.TodoFor(r, user)
	if err != nil {
		return web.Fail(err)
	}
	teaching, err := submissions.TeachingOverview(r, user)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard", inertia.Props{"todo": todo, "teaching": teaching})
}
