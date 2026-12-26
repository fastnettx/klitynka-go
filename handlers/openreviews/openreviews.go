// Package openreviews — сторінка «Черга відкритих курсів» (G17): роботи, які може
// взяти на перевірку викладач, що погодився перевіряти відкриті курси.
package openreviews

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	actions "app/actions/openreviews"
	"app/models"
	"app/policies"
)

// Index — черга: узяті мною зверху, далі — хто чекає найдовше. Без згоди чи права — 403.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.TakeOpenReviews()); err != nil {
		return web.Fail(err)
	}
	items, err := actions.Queue(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("OpenReviews/Index", inertia.Props{
		"items":     items,
		"maxClaims": actions.MaxClaims,
		"ttlHours":  int(policies.OpenClaimTTL.Hours()),
	})
}
