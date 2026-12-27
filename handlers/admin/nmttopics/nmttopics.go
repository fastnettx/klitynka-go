// Package nmttopics — теми НМТ в адмінці.
package nmttopics

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/nmt"
	"app/handlers/admin/panel"
	"app/models"
)

// Index — список тем із формою додавання.
func Index(r *web.Request) *web.Response {
	if err := panel.Authorize(r, panel.Viewer(r).CanManageNmt()); err != nil {
		return web.Fail(err)
	}
	topics, err := nmt.Topics(r)
	if err != nil {
		return web.Fail(err)
	}

	return panel.Render(r, "Admin/Nmt/Topics", inertia.Props{"topics": topics}, nil)
}

type Form struct {
	Name     string            `json:"name"`
	Section  models.NmtSection `json:"section"`
	Position *int16            `json:"position"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Section, rule.Required, rule.In(models.NmtSections...)),
		rule.Field(&f.Position, rule.Required, rule.Between[int16](1, 999)),
	)
}

func (f *Form) fields() nmt.TopicFields {
	return nmt.TopicFields{Name: f.Name, Section: f.Section, Position: *f.Position}
}

// Store — нова тема.
func Store(r *web.Request) *web.Response {
	if err := panel.Authorize(r, panel.Viewer(r).CanManageNmt()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if err := nmt.CreateTopic(r, form.fields()); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Тему додано")

	return web.Back()
}

func find(r *web.Request) (models.NmtTopic, error) {
	if err := panel.Authorize(r, panel.Viewer(r).CanManageNmt()); err != nil {
		return models.NmtTopic{}, err
	}

	return model.FromRoute[models.NmtTopic](r, "topic")
}

// Update міняє тему.
func Update(r *web.Request) *web.Response {
	topic, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if err := nmt.UpdateTopic(r, &topic, form.fields()); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Зміни збережено")

	return web.Back()
}

// Destroy — тему без тестів.
func Destroy(r *web.Request) *web.Response {
	topic, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := nmt.DeleteTopic(r, &topic); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Тему видалено")

	return web.Back()
}
