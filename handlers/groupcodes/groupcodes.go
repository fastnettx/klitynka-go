// Package groupcodes — новий код групи.
package groupcodes

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/courses"
	"app/handlers/courseroute"
	"app/policies"
)

// Store дає групі новий код; асистент — лише своїй групі.
func Store(r *web.Request) *web.Response {
	group, err := courseroute.Group(r, policies.RegenerateGroupCode)
	if err != nil {
		return web.Fail(err)
	}

	if err := courses.RegenerateCode(r, &group); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Новий код групи «"+group.Name+"»: "+group.InviteCode+". Старий більше не працює.")

	return web.Back()
}
