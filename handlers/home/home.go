package home

import (
	laravel "go.laravel.com"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/attachments"
)

func Show(r *web.Request) *web.Response {
	links, err := attachments.Links(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Home", inertia.Props{
		"frameworkVersion": laravel.Version,
		"attachments":      links,
	})
}
