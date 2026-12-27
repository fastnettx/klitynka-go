// Package nmthistory — «Мої спроби»: завершені тести НМТ учня.
package nmthistory

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/nmt"
	"app/handlers/nmttests"
)

// Index — лише учневі: в інших ролей спроб не буває.
func Index(r *web.Request) *web.Response {
	visitor, err := nmttests.VisitorOf(r)
	if err != nil {
		return web.Fail(err)
	}
	if !visitor.HasHistory() {
		return web.Fail(&web.Error{Status: http.StatusForbidden})
	}
	attempts, err := nmt.History(r, visitor.UserID, nmt.HistoryLimit)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Nmt/History", inertia.Props{"attempts": attempts, "limit": nmt.HistoryLimit})
}
