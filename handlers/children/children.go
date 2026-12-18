// Package children — батьки привʼязують дитину кодом і прибирають її з кабінету.
// Самі оцінки й роботи дитини — на головній (кабінет батьків) і на екрані здачі.
package children

import (
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/parents"
	"app/limits"
	"app/models"
	"app/policies"
)

type Form struct {
	Code string `json:"code"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Code, rule.Required, rule.Max(32)))
}

// Store — право батьків, потім ліміт спроб (як `can:` перед `throttle:` у PHP), потім
// код. Привʼязану дитину одразу відкриває кабінет.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageChildren()); err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	if err := limits.ParentLinks(r, user.ID); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	child, err := parents.Link(r, user, form.Code)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", child.Name+" — привʼязано. Тепер тут видно оцінки й роботи.")

	return web.Redirect("/dashboard?child=" + strconv.FormatInt(child.ID, 10))
}

// Destroy — користувач з {child} (немає — 404), право батьків (403), привʼязка (не
// своя дитина — 404).
func Destroy(r *web.Request) *web.Response {
	child, err := model.FromRoute[models.User](r, "child")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ManageChildren()); err != nil {
		return web.Fail(err)
	}

	if err := parents.Unlink(r, models.CurrentUser(r).ID, child.ID); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", child.Name+" більше не у вашому кабінеті.")

	return web.Redirect("/dashboard")
}
