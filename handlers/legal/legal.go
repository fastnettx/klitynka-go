// Package legal — «Умови користування» й «Політика конфіденційності».
package legal

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

// Show показує документ із шляху: /terms або /privacy. Текст — у фронтенді, як у PHP-версії.
func Show(r *web.Request) *web.Response {
	document := "terms"
	if r.URL.Path == "/privacy" {
		document = "privacy"
	}

	return inertia.Render("Legal/Show", inertia.Props{"document": document})
}
