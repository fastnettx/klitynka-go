// Package home — вхід в адмінку: перший розділ, який людина може бачити.
package home

import (
	"net/http"

	"go.laravel.com/web"

	"app/handlers/admin/panel"
)

// Show — редірект на перший пункт меню; немає жодного — 403.
func Show(r *web.Request) *web.Response {
	nav, err := panel.Nav(r, panel.Viewer(r))
	if err != nil {
		return web.Fail(err)
	}
	if len(nav) == 0 {
		return web.Abort(http.StatusForbidden)
	}

	return web.Redirect(nav[0].Href)
}
