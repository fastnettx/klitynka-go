// Package linkedparents — учень відвʼязує акаунт батьків (профіль, розділ «Батьки»).
package linkedparents

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/parents"
	"app/models"
	"app/policies"
)

// Destroy — порядок як у PHP: користувач з {parent} (немає — 404), право учня (403),
// привʼязка (не його — 404).
func Destroy(r *web.Request) *web.Response {
	parent, err := model.FromRoute[models.User](r, "parent")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ManageParents()); err != nil {
		return web.Fail(err)
	}

	if err := parents.Unlink(r, parent.ID, models.CurrentUser(r).ID); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", parent.Name+" більше не бачить ваших оцінок і робіт.")

	return web.Back()
}
