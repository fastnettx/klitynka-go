// Package permissions — глобальні права в адмінці, лише перегляд.
package permissions

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/admin"
	"app/handlers/admin/panel"
)

// Index — права за назвою з ролями, що їх мають; ?search= — частина назви.
func Index(r *web.Request) *web.Response {
	if err := panel.Authorize(r, panel.Viewer(r).CanViewPermissions()); err != nil {
		return web.Fail(err)
	}

	search := panel.Search(r)
	permissions, err := admin.Permissions(r, search)
	if err != nil {
		return web.Fail(err)
	}

	return panel.Render(r, "Admin/Permissions/Index", inertia.Props{
		"items":   permissions,
		"filters": inertia.Props{"search": panel.Nullable(search)},
	}, nil)
}
