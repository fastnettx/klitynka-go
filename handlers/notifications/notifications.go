// Package notifications — сторінка сповіщень (дзвіночок).
package notifications

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/notify"
	"app/models"
)

// perPage — як NOTIFICATIONS_PER_PAGE фронтенду PHP-версії.
const perPage = 20

// Index — власні сповіщення, найновіші першими; ?filter=unread — лише непрочитані.
func Index(r *web.Request) *web.Response {
	userID := models.CurrentUser(r).ID
	unreadOnly := r.URL.Query().Get("filter") == "unread"

	page, err := notify.Page(r, userID, unreadOnly, r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}
	unread, err := notify.UnreadCount(r, userID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Notifications/Index", inertia.Props{
		"notifications": page,
		"filters":       inertia.Props{"unread": unreadOnly},
		"unread":        unread,
	})
}
