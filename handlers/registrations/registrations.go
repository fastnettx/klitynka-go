package registrations

import (
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/users"
	"app/limits"
	"app/models"
)

type SignUp struct {
	Name                 string `json:"name"`
	Email                string `json:"email" transform:"lowercase"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

func (f *SignUp) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Auth/Register")
}

// Store реєструє й повертає на сторінку реєстрації, яка за флешем показує
// «Перевірте пошту» з адресою й кнопкою повторного листа.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SignUp]()
	if err != nil {
		return web.Fail(err)
	}
	if err := limits.Email(r, "register", form.Email); err != nil {
		return web.Fail(err)
	}

	if _, err := users.Register(r, form.Name, form.Email, form.Password); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "registered", form.Email)

	return web.RedirectRoute("register")
}
