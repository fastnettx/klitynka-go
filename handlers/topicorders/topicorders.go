// Package topicorders — порядок тем курсу.
package topicorders

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/courses"
	"app/handlers/courseroute"
	"app/policies"
)

type Form struct {
	TopicIDs []int64 `json:"topic_ids"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.TopicIDs, rule.Required, rule.Min(1), rule.Each(rule.Required, rule.Integer, rule.Distinct)),
	)
}

// Update ставить теми в порядку списку. Без тоста: порядок видно одразу.
func Update(r *web.Request) *web.Response {
	course, err := courseroute.Course(r, policies.ManageTopics)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	if err := courses.ReorderTopics(r, &course, form.TopicIDs); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
