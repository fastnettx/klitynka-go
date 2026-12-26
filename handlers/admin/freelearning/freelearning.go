// Package freelearning — налаштування «Навчання без оплати» в адмінці (G17): вимикач
// розділу, місячний ліміт ручних перевірок і скільки робіт чекає в спільній черзі.
package freelearning

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	actions "app/actions/freelearning"
	"app/actions/openreviews"
	"app/handlers/admin/panel"
)

// Edit — форма налаштувань і стан черги.
func Edit(r *web.Request) *web.Response {
	if err := panel.Authorize(r, panel.Viewer(r).CanManageOpenCourses()); err != nil {
		return web.Fail(err)
	}
	enabled, err := actions.Enabled(r)
	if err != nil {
		return web.Fail(err)
	}
	limit, err := actions.Limit(r)
	if err != nil {
		return web.Fail(err)
	}
	courses, err := actions.OpenCourses(r, 0)
	if err != nil {
		return web.Fail(err)
	}
	waiting, err := openreviews.WaitingCount(r)
	if err != nil {
		return web.Fail(err)
	}
	reviewers, err := actions.ReviewersCount(r)
	if err != nil {
		return web.Fail(err)
	}

	return panel.Render(r, "Admin/FreeLearning/Edit", inertia.Props{
		"settings":  inertia.Props{"enabled": enabled, "limit": limit, "max_limit": actions.MaxLimit},
		"courses":   courses,
		"waiting":   waiting,
		"reviewers": reviewers,
	}, map[string]bool{"update": true})
}

type Form struct {
	Enabled *bool `json:"enabled"`
	Limit   *int  `json:"limit"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Enabled, rule.Required, rule.Boolean),
		rule.Field(&f.Limit, rule.Required, rule.Between(0, actions.MaxLimit)),
	)
}

// Update зберігає вимикач і ліміт. Ліміт діє з наступної здачі: уже прийняті на
// перевірку роботи лишаються в черзі.
func Update(r *web.Request) *web.Response {
	if err := panel.Authorize(r, panel.Viewer(r).CanManageOpenCourses()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.SetEnabled(r, *form.Enabled); err != nil {
		return web.Fail(err)
	}
	if err := actions.SetLimit(r, *form.Limit); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Збережено")

	return web.Back()
}
