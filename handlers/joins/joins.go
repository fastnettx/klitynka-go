// Package joins — вступ учня в курс за кодом групи або запрошенням.
package joins

import (
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/accounts"
	"app/actions/courses"
	"app/limits"
	"app/models"
)

// Create — сторінка вступу; код можна передати посиланням /join?code=…
// Хто не учень, іде на свій домашній екран.
func Create(r *web.Request) *web.Response {
	student, err := access.HasRole(r, models.CurrentUser(r).ID, access.Student)
	if err != nil {
		return web.Fail(err)
	}
	if !student {
		return accounts.Home(r)
	}

	return inertia.Render("Courses/Join", inertia.Props{"code": r.URL.Query().Get("code")})
}

type Form struct {
	Code string `json:"code"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Code, rule.Required, rule.Max(32)))
}

// Store рахує спробу ще до перевірки коду: перебір обмежено й невдалими спробами.
func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if err := limits.Join(r, user.ID); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	joined, err := courses.Join(r, user, form.Code)
	if err != nil {
		return web.Fail(err)
	}

	toast := "Ви в курсі «" + joined.Course.Title + "»"
	if joined.Group != nil {
		toast += ", група " + joined.Group.Name
	}
	inertia.Flash(r, "toast", toast)

	return web.Redirect("/courses/" + strconv.FormatInt(joined.Course.ID, 10))
}
