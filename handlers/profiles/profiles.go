// Package profiles — сторінка профілю й зміна імені.
package profiles

import (
	"go.laravel.com/auth/social"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/actions/users"
	"app/models"
)

// Show — профіль: імʼя, пароль, вхід через Google, листи.
func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	roles, err := access.RolesOf(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	googleLinked, err := model.Query[models.SocialAccount]().
		WhereEq("user_id", user.ID).
		WhereEq("provider", social.Google).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Profile/Show", inertia.Props{
		"profile": inertia.Props{
			"name":       user.Name,
			"email":      user.Email,
			"avatar_url": user.AvatarURL,
			"roles":      roles,
		},
		"hasPassword":        user.Password != nil && *user.Password != "",
		"googleLinked":       googleLinked,
		"emailNotifications": users.EmailSettings(user),
	})
}

type Rename struct {
	Name string `json:"name"`
}

func (f *Rename) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(255)))
}

// Update змінює імʼя. Пошту тут не змінити — як у PHP-версії.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Rename]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, models.CurrentUser(r), db.Values{"name": form.Name}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Імʼя збережено.")

	return web.Back()
}
