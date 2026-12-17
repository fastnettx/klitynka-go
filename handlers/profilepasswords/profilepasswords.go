// Package profilepasswords — зміна пароля в профілі (або перший пароль Google-користувача).
package profilepasswords

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type ChangePassword struct {
	CurrentPassword      *string `json:"current_password"`
	Password             string  `json:"password"`
	PasswordConfirmation string  `json:"password_confirmation"`
}

// Rules: поточний пароль потрібен, якщо він є; Google-користувач задає перший без нього.
func (f *ChangePassword) Rules(r *web.Request) (validation.Rules, error) {
	current := rule.Field(&f.CurrentPassword, rule.Prohibited)
	if hasPassword(models.CurrentUser(r)) {
		current = rule.Field(&f.CurrentPassword, rule.Required, auth.CurrentPassword)
	}

	return validation.For(f,
		current,
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	), nil
}

// Update зберігає пароль. Поточний пристрій лишається в акаунті, інші виходять.
func Update(r *web.Request) *web.Response {
	had := hasPassword(models.CurrentUser(r))

	form, err := r.Validate[ChangePassword]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}

	if had {
		inertia.Flash(r, "toast", "Пароль змінено. Інші пристрої вийшли з акаунта.")
	} else {
		inertia.Flash(r, "toast", "Пароль задано.")
	}

	return web.Back()
}

func hasPassword(user *models.User) bool {
	return user.Password != nil && *user.Password != ""
}
