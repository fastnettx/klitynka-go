// Package openreviewsettings — перемикач у профілі «Перевіряю роботи відкритих курсів» (G17).
package openreviewsettings

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/models"
)

type Form struct {
	Enabled *bool `json:"enabled"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Enabled, rule.Required, rule.Boolean))
}

// Update вмикає або вимикає згоду. Доступно лише тим, хто має право брати роботи
// (підтверджений викладач); вимкнення одразу закриває доступ до взятих робіт.
func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	allowed, err := access.Can(r, user.ID, access.OpenReviewsTake)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Allow(allowed); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, user, db.Values{"reviews_open_courses": *form.Enabled}); err != nil {
			return err
		}
		if *form.Enabled {
			return nil
		}
		// Хто більше не перевіряє, не тримає чужих робіт: вони повертаються в чергу.
		_, err := db.Table("submissions").
			WhereEq("claimed_by", user.ID).
			WhereEq("status", models.SubmissionSubmitted).
			Update(ctx, db.Values{"claimed_by": nil, "claimed_at": nil})

		return err
	})
	if err != nil {
		return web.Fail(err)
	}

	if *form.Enabled {
		inertia.Flash(r, "toast", "Тепер вам доступна черга відкритих курсів")
	} else {
		inertia.Flash(r, "toast", "Ви більше не перевіряєте роботи відкритих курсів")
	}

	return web.Back()
}
