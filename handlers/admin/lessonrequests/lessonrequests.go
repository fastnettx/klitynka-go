// Package lessonrequests — заявки на пробне заняття в адмінці: список і видалення.
package lessonrequests

import (
	"slices"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/admin"
	requests "app/actions/lessonrequests"
	"app/handlers/admin/panel"
	"app/models"
)

const perPage = 20

// Index — пошук за іменем і контактом, фільтр статусу, найновіші першими.
func Index(r *web.Request) *web.Response {
	viewer := panel.Viewer(r)
	if err := panel.Authorize(r, viewer.CanViewLessonRequests()); err != nil {
		return web.Fail(err)
	}

	var status *models.LessonRequestStatus
	if s := models.LessonRequestStatus(r.URL.Query().Get("status")); slices.Contains(models.LessonRequestStatuses, s) {
		status = &s
	}
	sort := panel.ParseSort(r, []string{"created_at"}, panel.Sort{Column: "created_at", Direction: "desc"})
	search := panel.Search(r)

	page, err := admin.LessonRequests(r, admin.List{Search: search, Column: sort.Column, Desc: sort.Desc()}, status,
		r.Page(perPage), viewer.CanSetLessonRequestStatus)
	if err != nil {
		return web.Fail(err)
	}

	return panel.Render(r, "Admin/LessonRequests/Index", inertia.Props{
		"items":    page.WithQueryString(),
		"filters":  inertia.Props{"search": panel.Nullable(search), "status": status},
		"sort":     sort,
		"statuses": admin.LessonRequestStatusOptions(),
	}, map[string]bool{
		"update": viewer.CanUpdateLessonRequests(),
		"delete": viewer.CanUpdateLessonRequests(),
	})
}

// Destroy — імʼя й контакт людини видаляються назавжди.
func Destroy(r *web.Request) *web.Response {
	viewer := panel.Viewer(r)
	if err := panel.Authorize(r, viewer.CanUpdateLessonRequests()); err != nil {
		return web.Fail(err)
	}
	request, err := model.FromRoute[models.LessonRequest](r, "lessonRequest")
	if err != nil {
		return web.Fail(err)
	}

	if err := requests.Delete(r, &request); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Видалено")

	return web.Back()
}
