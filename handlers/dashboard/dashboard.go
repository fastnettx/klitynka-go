package dashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/access"
	"app/actions/parents"
	"app/actions/submissions"
	"app/models"
)

// Show — домашній екран. todo — «Сьогодні» учня: лише його власні здачі; у
// викладача чи батьків списки порожні. teaching — головна викладача (черга
// перевірки, дедлайни, боржники) з активних курсів, де людина викладач чи асистент;
// в учня — нулі й порожні списки. children і parent — кабінет батьків (діти, обрані
// з `?child=&course=` дитина й курс, її прогрес). Який вигляд показати, вирішує
// сторінка за роллю.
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

	// Кабінет батьків — лише для ролі батьків; в інших children порожній, parent — null.
	var children []parents.Child
	var parent *parents.ParentView
	isParent, err := access.HasRole(r, user.ID, access.Parent)
	if err != nil {
		return web.Fail(err)
	}
	if isParent {
		query := r.URL.Query()
		list, view, err := parents.Home(r, user.ID, query.Get("child"), query.Get("course"))
		if err != nil {
			return web.Fail(err)
		}
		children, parent = list, &view
	}

	return inertia.Render("Dashboard", inertia.Props{
		"todo": todo, "teaching": teaching, "children": children, "parent": parent,
	})
}
