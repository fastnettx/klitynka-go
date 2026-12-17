// Package emailverifications — посилання з листа й повторний лист. Обидва працюють без
// входу: непідтверджений користувач у PHP-версії не входить узагалі.
package emailverifications

import (
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/users"
	"app/limits"
)

// Show — перехід за посиланням з листа. Будь-який результат веде на сторінку з текстом.
func Show(r *web.Request) *web.Response {
	status := users.InvalidLink

	if id, err := strconv.ParseInt(r.PathValue("id"), 10, 64); err == nil && r.HasValidSignature() {
		status, err = users.VerifyEmail(r, id, r.PathValue("hash"))
		if err != nil {
			return web.Fail(err)
		}
	}

	return web.Redirect("/email/verified?status=" + status)
}

type Resend struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *Resend) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)))
}

// Store — повторний лист. Відповідь однакова, чи є така адреса, чи ні.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Resend]()
	if err != nil {
		return web.Fail(err)
	}
	if err := limits.Email(r, "verification-resend", form.Email); err != nil {
		return web.Fail(err)
	}

	if err := users.ResendVerificationLink(r, form.Email); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "If the address is registered and not yet confirmed, we have sent a new email.")

	return web.Back()
}
