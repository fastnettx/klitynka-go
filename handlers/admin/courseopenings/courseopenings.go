// Package courseopenings — позначка «Відкритий курс» в адмінці (G17). Окремо від форми
// курсу: це власне право (open-courses.manage), і зміна має наслідки для вступу.
package courseopenings

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/admin/panel"
	"app/models"
)

type Form struct {
	IsOpen *bool `json:"is_open"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.IsOpen, rule.Required, rule.Boolean))
}

// Update відкриває курс для вступу без коду або закриває його. Закриття учнів не
// виганяє: нові не вступлять, а здані роботи з черги ще перевірять.
func Update(r *web.Request) *web.Response {
	if err := panel.Authorize(r, panel.Viewer(r).CanManageOpenCourses()); err != nil {
		return web.Fail(err)
	}
	course, err := model.FromRoute[models.Course](r, "course")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &course, db.Values{"is_open": *form.IsOpen}); err != nil {
		return web.Fail(err)
	}

	if *form.IsOpen {
		inertia.Flash(r, "toast", "Курс відкрито: вступити може будь-який учень")
	} else {
		inertia.Flash(r, "toast", "Курс більше не відкритий")
	}

	return web.Back()
}
