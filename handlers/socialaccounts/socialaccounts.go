// Package socialaccounts — Google-акаунт у профілі: привʼязати й відвʼязати.
package socialaccounts

import (
	"go.laravel.com/auth/social"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/googlecallbacks"
	"app/models"
)

// Store починає привʼязку: Google поверне користувача в googlecallbacks.Show.
func Store(r *web.Request) *web.Response {
	googlecallbacks.RememberLink(r, models.CurrentUser(r).ID)

	return googlecallbacks.Redirect(r, "profile")
}

// Destroy відвʼязує Google, якщо в користувача є пароль — інакше увійти буде нічим.
func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.Password == nil || *user.Password == "" {
		return web.Invalid("password", "Set a password before unlinking Google.")
	}

	if _, err := model.Query[models.SocialAccount]().
		WhereEq("user_id", user.ID).
		WhereEq("provider", social.Google).
		Delete(r); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Google відвʼязано.")

	return web.Back()
}
