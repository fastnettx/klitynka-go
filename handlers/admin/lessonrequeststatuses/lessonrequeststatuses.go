// Package lessonrequeststatuses — «Звʼязалися» й «Закрити» для заявки на заняття.
package lessonrequeststatuses

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/lessonrequests"
	"app/handlers/admin/panel"
	"app/models"
)

type Form struct {
	Status models.LessonRequestStatus `json:"status"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required, rule.In(models.LessonRequestContacted, models.LessonRequestClosed)))
}

// Update — новий статус. Як і видимість кнопок у Filament: заявку, що вже в цьому
// статусі чи закрита, змінити не можна (403).
func Update(r *web.Request) *web.Response {
	viewer := panel.Viewer(r)
	if err := panel.Authorize(r, viewer.CanUpdateLessonRequests()); err != nil {
		return web.Fail(err)
	}
	request, err := model.FromRoute[models.LessonRequest](r, "lessonRequest")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if err := panel.Authorize(r, viewer.CanSetLessonRequestStatus(&request, form.Status)); err != nil {
		return web.Fail(err)
	}

	if err := lessonrequests.SetStatus(r, &request, form.Status); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Статус: "+form.Status.Label())

	return web.Back()
}
