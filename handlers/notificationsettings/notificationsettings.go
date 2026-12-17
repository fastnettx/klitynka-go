// Package notificationsettings — які сповіщення приходять ще й листом.
package notificationsettings

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/users"
	"app/models"
)

type Settings struct {
	Email map[models.NotificationEvent]bool `json:"email"`
}

// Rules: потрібні всі події, невідомих бути не може — як у PHP-версії.
func (f *Settings) Rules() validation.Rules {
	keys := make([]string, len(users.NotificationEvents))
	for i, event := range users.NotificationEvents {
		keys[i] = string(event)
	}

	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.AllowedKeys(keys...), rule.RequiredKeys(keys...)),
	)
}

// Update зберігає вибір.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Settings]()
	if err != nil {
		return web.Fail(err)
	}

	if err := users.UpdateEmailSettings(r, models.CurrentUser(r), form.Email); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Налаштування листів збережено.")

	return web.Back()
}
