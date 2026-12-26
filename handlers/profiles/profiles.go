// Package profiles — сторінка профілю й зміна імені.
package profiles

import (
	"slices"

	"go.laravel.com/auth/social"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/actions/parents"
	"app/actions/puzzles"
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
	// Розділ «Батьки» — лише в учня (policies.ManageParents: роль учня).
	var linkedParents *parents.StudentParents
	// Зірки й відзнаки за головоломки (G10) — теж лише в учня.
	var puzzleSummary *puzzles.Summary
	if slices.Contains(roles, access.Student) {
		overview, err := parents.Overview(r, user.ID)
		if err != nil {
			return web.Fail(err)
		}
		linkedParents = &overview

		puzzlesOn, err := puzzles.Enabled(r)
		if err != nil {
			return web.Fail(err)
		}
		if puzzlesOn {
			summary, err := puzzles.SummaryOf(r, user.ID)
			if err != nil {
				return web.Fail(err)
			}
			puzzleSummary = &summary
		}
	}

	var openReviews *bool
	canTake, err := access.Can(r, user.ID, access.OpenReviewsTake)
	if err != nil {
		return web.Fail(err)
	}
	if canTake {
		openReviews = &user.ReviewsOpenCourses
	}

	return inertia.Render("Profile/Show", inertia.Props{
		"parents": linkedParents,
		"puzzles": puzzleSummary,
		"profile": inertia.Props{
			"name":       user.Name,
			"email":      user.Email,
			"avatar_url": user.AvatarURL,
			"roles":      roles,
		},
		"hasPassword":        user.Password != nil && *user.Password != "",
		"googleLinked":       googleLinked,
		"emailNotifications": users.EmailSettings(user),
		// Перемикач «Перевіряю роботи відкритих курсів» — лише тим, хто має право (G17).
		"openReviews": openReviews,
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
