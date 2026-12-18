// Package parentcodes — учень видає код для батьків (профіль, розділ «Батьки»).
package parentcodes

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/actions/parents"
	"app/models"
	"app/policies"
)

// Store видає новий код; він приходить у props `parents` профілю. Тосту немає, як у
// PHP: код і так видно на сторінці.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageParents()); err != nil {
		return web.Fail(err)
	}

	if _, err := parents.GenerateCode(r, models.CurrentUser(r).ID); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
