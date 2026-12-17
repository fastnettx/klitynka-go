// Package verifiedemails — сторінка після переходу за посиланням з листа.
package verifiedemails

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/users"
)

// Show — «підтверджено», «уже підтверджено» чи «не спрацювало».
func Show(r *web.Request) *web.Response {
	status := r.URL.Query().Get("status")
	if status != users.Verified && status != users.AlreadyVerified {
		status = users.InvalidLink
	}

	return inertia.Render("Auth/Verified", inertia.Props{"status": status})
}
