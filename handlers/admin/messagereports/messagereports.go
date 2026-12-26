// Package messagereports — скарги на повідомлення в адмінці (G16): список зі шматком
// розмови навколо оскарженого повідомлення й позначка «Розглянуто».
package messagereports

import (
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/conversations"
	"app/handlers/admin/panel"
)

// Index — спершу нерозглянуті; ?pending=1 — лише вони.
func Index(r *web.Request) *web.Response {
	viewer := panel.Viewer(r)
	if err := panel.Authorize(r, viewer.CanViewMessageReports()); err != nil {
		return web.Fail(err)
	}

	pending := panel.Ternary(r, "pending")
	items, err := conversations.Reports(r, pending != nil && *pending)
	if err != nil {
		return web.Fail(err)
	}

	return panel.Render(r, "Admin/MessageReports/Index", inertia.Props{
		"items":   items,
		"filters": inertia.Props{"pending": pending},
	}, map[string]bool{
		"review":   viewer.CanReviewMessageReports(),
		"editUser": viewer.CanEditUser(),
	})
}

// Update — «Розглянуто». Що робити з автором (вимкнути акаунт), адміністратор вирішує
// в розділі «Користувачі».
func Update(r *web.Request) *web.Response {
	viewer := panel.Viewer(r)
	if err := panel.Authorize(r, viewer.CanReviewMessageReports()); err != nil {
		return web.Fail(err)
	}
	id, err := strconv.ParseInt(r.PathValue("report"), 10, 64)
	if err != nil {
		return web.Fail(&web.Error{Status: 404})
	}

	found, err := conversations.ResolveReport(r, id, viewer.UserID)
	if err != nil {
		return web.Fail(err)
	}
	if !found {
		return web.Fail(&web.Error{Status: 404})
	}

	inertia.Flash(r, "toast", "Скаргу розглянуто")

	return web.Back()
}
