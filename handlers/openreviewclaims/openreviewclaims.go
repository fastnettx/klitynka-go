// Package openreviewclaims — «Узяти» й «Повернути в чергу» роботу відкритого курсу (G17).
package openreviewclaims

import (
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	actions "app/actions/openreviews"
	"app/models"
	"app/policies"
)

func submissionID(r *web.Request) (int64, error) {
	if err := auth.Authorize(r, policies.TakeOpenReviews()); err != nil {
		return 0, err
	}
	id, err := strconv.ParseInt(r.PathValue("submission"), 10, 64)
	if err != nil {
		return 0, &web.Error{Status: 404}
	}

	return id, nil
}

// Store закріплює роботу за перевіряльником і відкриває екран перевірки.
func Store(r *web.Request) *web.Response {
	id, err := submissionID(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.Claim(r, models.CurrentUser(r), id); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/review/" + strconv.FormatInt(id, 10))
}

// Destroy повертає взяту роботу в чергу.
func Destroy(r *web.Request) *web.Response {
	id, err := submissionID(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.Release(r, models.CurrentUser(r), id); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Роботу повернуто в чергу")

	return web.Redirect("/open-reviews")
}
