// Package courseinvites — індивідуальні запрошення: створити й відкликати.
package courseinvites

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/courses"
	"app/handlers/courseroute"
	"app/models"
	"app/policies"
)

type Form struct {
	Email *string `json:"email" transform:"lowercase"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Email, rule.Max(255)))
}

// Store створює код; сторінка показує його з кнопками копіювання (флеш invite_code).
func Store(r *web.Request) *web.Response {
	course, err := courseroute.Course(r, policies.ManageInvites)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	invite, err := courses.CreateInvite(r, &course, models.CurrentUser(r).ID, form.Email)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "invite_code", invite.Code)
	inertia.Flash(r, "toast", "Запрошення створено")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	invite, err := courseroute.Invite(r, policies.DeleteInvite)
	if err != nil {
		return web.Fail(err)
	}

	if err := courses.RevokeInvite(r, &invite); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Запрошення відкликано")

	return web.Back()
}
