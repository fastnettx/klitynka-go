package home

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/accounts"
)

// Show — лендінг для гостя; хто вже увійшов, іде на свій домашній екран.
func Show(r *web.Request) *web.Response {
	if auth.Check(r) {
		return accounts.Home(r)
	}

	return inertia.Render("Home")
}
