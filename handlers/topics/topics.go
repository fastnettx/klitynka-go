// Package topics — теми курсу: додати, перейменувати, видалити.
package topics

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/courses"
	"app/handlers/courseroute"
	"app/policies"
)

// Form — назва й опис. Перейменування замінює й опис: фронтенд шле наявний.
type Form struct {
	Title       string  `json:"title"`
	Description *string `json:"description"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Description, rule.Max(5000)),
	)
}

func Store(r *web.Request) *web.Response {
	course, err := courseroute.Course(r, policies.ManageTopics)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := courses.CreateTopic(r, &course, form.Title, form.Description); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Тему додано")

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	topic, err := courseroute.Topic(r, policies.ManageTopic)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	if err := courses.RenameTopic(r, &topic, form.Title, form.Description); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Тему перейменовано")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	topic, err := courseroute.Topic(r, policies.ManageTopic)
	if err != nil {
		return web.Fail(err)
	}

	if err := courses.DeleteTopic(r, &topic); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Тему видалено")

	return web.Back()
}
