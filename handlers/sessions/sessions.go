package sessions

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/str"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/accounts"
	"app/limits"
	"app/models"
)

type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Auth/Login")
}

// Store — вхід паролем. Порядок перевірок як у PHP-версії: неправильні дані (і для
// непідтвердженого акаунта теж — щоб не розкривати, що він існує), вимкнений акаунт,
// непідтверджена пошта. Непідтверджений не входить: форма пропонує надіслати лист ще раз.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	// 5 спроб на хвилину для пари «пошта + IP»; лічильник рахує ще до перевірки пароля,
	// щоб паралельні запити не обійшли ліміт.
	key := "login:" + strings.ToLower(str.ASCII(form.Email)) + "|" + r.IP()
	if err := limits.Attempt(r, key, "email"); err != nil {
		return web.Fail(err)
	}

	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	switch {
	case user == nil:
		return web.Invalid("email", "The provided credentials are incorrect.")
	case !user.IsActive:
		return web.Invalid("email", "This account has been deactivated.")
	case !user.HasVerifiedEmail():
		return web.Invalid("email", "Your email address is not verified.")
	}

	if err := auth.Login(r, user, form.Remember); err != nil {
		return web.Fail(err)
	}
	if err := rate.Clear(r, key); err != nil {
		return web.Fail(err)
	}

	return accounts.Home(r)
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.RedirectRoute("home")
}
