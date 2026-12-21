// Package bonuslessonredemptions — відмітка «Проведено» на бонусному занятті.
package bonuslessonredemptions

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/puzzles"
	"app/models"
	"app/policies"
)

// Store — викладач курсу учня або адміністратор; чуже заняття — 403.
func Store(r *web.Request) *web.Response {
	bonus, err := model.FromRoute[models.BonusLesson](r, "bonus")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.RedeemBonusLesson(&bonus)); err != nil {
		return web.Fail(err)
	}

	if err := puzzles.Redeem(r, &bonus, models.CurrentUser(r).ID); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Заняття позначено проведеним")

	return web.Back()
}
