// Package googlelogins починає вхід або реєстрацію через Google (лише для гостей).
package googlelogins

import (
	"go.laravel.com/web"

	"app/handlers/googlecallbacks"
)

func Create(r *web.Request) *web.Response {
	googlecallbacks.ForgetLink(r)

	return googlecallbacks.Redirect(r, "login")
}
