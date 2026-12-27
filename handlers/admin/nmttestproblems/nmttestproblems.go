// Package nmttestproblems — склад тесту НМТ: задачі, порядок, бали й теми.
package nmttestproblems

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/nmt"
	"app/handlers/admin/nmttests"
	"app/models"
)

// Item — задача в тесті.
type Item struct {
	ProblemID int64  `json:"id"`
	Points    int16  `json:"points"`
	TopicID   *int64 `json:"nmt_topic_id"`
}

func (i *Item) Rules() validation.Rules {
	return validation.For(i,
		rule.Field(&i.ProblemID, rule.Required),
		rule.Field(&i.Points, rule.Required, rule.Between[int16](1, nmt.MaxPoints).Message("Points for a problem must be from 1 to 20.")),
	)
}

// Form — увесь склад одразу, у потрібному порядку.
type Form struct {
	Problems []Item `json:"problems"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Problems, rule.Present, rule.Max(nmt.MaxProblems).Message("A test can hold at most 50 problems.")),
	)
}

// Update замінює склад тесту.
func Update(r *web.Request) *web.Response {
	test, err := nmttests.Find(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	items := make([]nmt.Item, len(form.Problems))
	for i, item := range form.Problems {
		items[i] = nmt.Item{ProblemID: item.ProblemID, Points: item.Points, TopicID: item.TopicID}
	}
	if err := nmt.SetProblems(r, &test, models.CurrentUser(r).ID, items); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Склад тесту збережено")

	return web.Back()
}
