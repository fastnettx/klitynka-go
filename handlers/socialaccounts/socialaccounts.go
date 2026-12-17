// Package socialaccounts — Google-акаунт у профілі: привʼязати й відвʼязати.
package socialaccounts

import (
	"go.laravel.com/auth/social"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/googlecallbacks"
	"app/models"
)

// Store починає привʼязку: Google поверне користувача в googlecallbacks.Show.
func Store(r *web.Request) *web.Response {
	googlecallbacks.RememberLink(r, models.CurrentUser(r).ID)
	return social.Redirect(r, social.Google)
}

// Destroy відвʼязує Google, якщо в користувача лишається пароль — інакше він не зможе увійти.
func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.Password == nil {
		return web.Invalid("google", "google_last_login_method")
	}

	if _, err := model.Query[models.SocialAccount]().
		WhereEq("user_id", user.ID).
		WhereEq("provider", social.Google).
		Delete(r); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("status", "Google відвʼязано.")
}
