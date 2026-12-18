// Package notificationreads — позначки «прочитано» на сповіщеннях.
package notificationreads

import (
	"go.laravel.com/web"

	"app/actions/notify"
	"app/models"
)

// Store — позначити прочитаними всі власні сповіщення.
func Store(r *web.Request) *web.Response {
	if err := notify.MarkAllRead(r, models.CurrentUser(r).ID); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Update — позначити прочитаним одне власне сповіщення; чуже чи неіснуюче — 404.
// Клієнт не чекає на відповідь і одразу йде за посиланням сповіщення.
func Update(r *web.Request) *web.Response {
	if err := notify.MarkRead(r, models.CurrentUser(r).ID, r.PathValue("notification")); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
