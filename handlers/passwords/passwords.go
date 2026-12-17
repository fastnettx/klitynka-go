// Package passwords — «Забули пароль?»: лист із посиланням і новий пароль за ним.
package passwords

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/limits"
	"app/mails"
	"app/models"
)

// resetLinkMinutes — скільки живе посилання для нового пароля (так у фреймворку й у PHP).
const resetLinkMinutes = 60

type ForgotPassword struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *ForgotPassword) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)))
}

// Create — форма «Відновлення пароля».
func Create(r *web.Request) *web.Response {
	return inertia.Render("Auth/ForgotPassword")
}

// Store надсилає посилання. Відповідь однакова для будь-якої адреси.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ForgotPassword]()
	if err != nil {
		return web.Fail(err)
	}
	if err := limits.Email(r, "forgot-password", form.Email); err != nil {
		return web.Fail(err)
	}

	// Повторний лист тій самій людині — не частіше ніж раз на хвилину; відповідь про це мовчить.
	err = auth.SendResetLinkWith(r, form.Email, func(ctx context.Context, user *models.User, link string) error {
		return mail.To(user).Queue(ctx, mails.ResetPassword{URL: link, Minutes: resetLinkMinutes})
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "sent", form.Email)

	return web.Back()
}

type NewPassword struct {
	Token                string `json:"token"`
	Email                string `json:"email" transform:"lowercase"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

func (f *NewPassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Token, rule.Required),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

// Edit — форма нового пароля за посиланням з листа.
func Edit(r *web.Request) *web.Response {
	return inertia.Render("Auth/ResetPassword", inertia.Props{
		"token": r.PathValue("token"),
		"email": r.URL.Query().Get("email"),
	})
}

// Update зберігає новий пароль і веде на вхід: на інших пристроях доведеться увійти знову.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[NewPassword]()
	if err != nil {
		return web.Fail(err)
	}
	if err := limits.Email(r, "reset-password", form.Email); err != nil {
		return web.Fail(err)
	}

	// Скидання виводить усі пристрої. Лист прийшов на цю адресу, тож вона заодно
	// стає підтвердженою — як у PHP-версії.
	user, err := auth.ResetPassword[models.User](r, form.Email, form.Token, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if !user.HasVerifiedEmail() {
		if err := model.Update(r, user, db.Values{"email_verified_at": date.Now(r)}); err != nil {
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "status", "Password changed. You can sign in now.")

	return web.RedirectRoute("login")
}
