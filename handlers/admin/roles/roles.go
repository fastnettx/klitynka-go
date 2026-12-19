// Package roles — ролі в адмінці, лише перегляд: набір задає access.Seed.
package roles

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/admin"
	"app/handlers/admin/panel"
)

// Index — ролі за назвою з кількістю людей і правами.
func Index(r *web.Request) *web.Response {
	if err := panel.Authorize(r, panel.Viewer(r).CanViewRoles()); err != nil {
		return web.Fail(err)
	}

	roles, err := admin.Roles(r)
	if err != nil {
		return web.Fail(err)
	}

	return panel.Render(r, "Admin/Roles/Index", inertia.Props{"items": roles}, nil)
}
