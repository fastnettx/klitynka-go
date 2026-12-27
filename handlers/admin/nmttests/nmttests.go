// Package nmttests — тести НМТ в адмінці (G14): список із вимикачем розділу, опис тесту
// і складач. Склад, публікація, експорт та імпорт — окремі пакети.
package nmttests

import (
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/nmt"
	"app/handlers/admin/panel"
	"app/models"
)

// Index — усі тести й вимикач розділу.
func Index(r *web.Request) *web.Response {
	if err := panel.Authorize(r, panel.Viewer(r).CanManageNmt()); err != nil {
		return web.Fail(err)
	}
	tests, err := nmt.AdminIndex(r)
	if err != nil {
		return web.Fail(err)
	}
	enabled, err := nmt.Enabled(r)
	if err != nil {
		return web.Fail(err)
	}

	return panel.Render(r, "Admin/Nmt/Index", inertia.Props{"tests": tests, "enabled": enabled}, nil)
}

// Create — порожня форма.
func Create(r *web.Request) *web.Response {
	if err := panel.Authorize(r, panel.Viewer(r).CanManageNmt()); err != nil {
		return web.Fail(err)
	}
	topics, err := nmt.Topics(r)
	if err != nil {
		return web.Fail(err)
	}

	return panel.Render(r, "Admin/Nmt/Test", inertia.Props{"test": nil, "topics": topics, "bank": []any{}, "search": ""}, nil)
}

// Find — тест із {test}, якщо глядач керує розділом.
func Find(r *web.Request) (models.NmtTest, error) {
	if err := panel.Authorize(r, panel.Viewer(r).CanManageNmt()); err != nil {
		return models.NmtTest{}, err
	}

	return model.FromRoute[models.NmtTest](r, "test")
}

// Edit — опис, склад і задачі банку для додавання (?search=).
func Edit(r *web.Request) *web.Response {
	test, err := Find(r)
	if err != nil {
		return web.Fail(err)
	}
	detail, err := nmt.AdminShow(r, &test)
	if err != nil {
		return web.Fail(err)
	}
	topics, err := nmt.Topics(r)
	if err != nil {
		return web.Fail(err)
	}
	search := panel.Search(r)
	bank, err := nmt.Bank(r, models.CurrentUser(r).ID, search)
	if err != nil {
		return web.Fail(err)
	}

	return panel.Render(r, "Admin/Nmt/Test", inertia.Props{
		"test": detail, "topics": topics, "bank": bank, "search": search,
	}, nil)
}

// Form — опис тесту; зміна — повна заміна.
type Form struct {
	Title           string             `json:"title"`
	Year            *int16             `json:"year"`
	Kind            models.NmtTestKind `json:"kind"`
	TopicID         *int64             `json:"nmt_topic_id"`
	DurationMinutes *int16             `json:"duration_minutes"`
	IsOfficial      *bool              `json:"is_official"`
	Source          *string            `json:"source"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(120)),
		rule.Field(&f.Year, rule.Required, rule.Between[int16](nmt.MinYear, nmt.MaxYear)),
		rule.Field(&f.Kind, rule.Required, rule.In(models.NmtTestKinds...)),
		rule.Field(&f.DurationMinutes, rule.Required, rule.Between[int16](1, nmt.MaxDuration)),
		rule.Field(&f.IsOfficial, rule.Required, rule.Boolean),
		rule.Field(&f.Source, rule.Max(255)),
	)
}

func (f *Form) fields() nmt.Fields {
	return nmt.Fields{
		Title: f.Title, Year: *f.Year, Kind: f.Kind, TopicID: f.TopicID,
		DurationMinutes: *f.DurationMinutes, IsOfficial: *f.IsOfficial, Source: f.Source,
	}
}

// EditPath — адреса форми тесту.
func EditPath(id int64) string {
	return "/admin/nmt/tests/" + strconv.FormatInt(id, 10) + "/edit"
}

// Store — новий тест; далі форма, де додають задачі.
func Store(r *web.Request) *web.Response {
	if err := panel.Authorize(r, panel.Viewer(r).CanManageNmt()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	test, err := nmt.Create(r, models.CurrentUser(r).ID, form.fields())
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Тест створено. Додайте задачі.")

	return web.Redirect(EditPath(test.ID))
}

// Update — опис неопублікованого тесту.
func Update(r *web.Request) *web.Response {
	test, err := Find(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if err := nmt.Update(r, &test, form.fields()); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Зміни збережено")

	return web.Back()
}

// Destroy — неопублікований тест без спроб; задачі лишаються в банку.
func Destroy(r *web.Request) *web.Response {
	test, err := Find(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := nmt.Delete(r, &test); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Тест видалено")

	return web.Redirect("/admin/nmt")
}
