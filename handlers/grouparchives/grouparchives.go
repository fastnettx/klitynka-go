// Package grouparchives — архів групи: перенести (з переведенням учнів) і повернути.
package grouparchives

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/courses"
	"app/handlers/courseroute"
	"app/policies"
)

// Form — куди перевести учнів; порожньо — зробити індивідуальними.
type Form struct {
	MoveToGroupID *int64 `json:"move_to_group_id"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.MoveToGroupID, rule.Integer))
}

func Store(r *web.Request) *web.Response {
	group, err := courseroute.Group(r, policies.ManageGroup)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	if err := courses.ArchiveGroup(r, &group, form.MoveToGroupID); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Групу «"+group.Name+"» перенесено в архів")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	group, err := courseroute.Group(r, policies.ManageGroup)
	if err != nil {
		return web.Fail(err)
	}

	if err := courses.RestoreGroup(r, &group); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Групу «"+group.Name+"» повернуто з архіву")

	return web.Back()
}
