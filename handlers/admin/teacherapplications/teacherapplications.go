// Package teacherapplications — заявки викладачів в адмінці: черга й картка.
package teacherapplications

import (
	"slices"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/admin"
	"app/handlers/admin/panel"
	"app/models"
)

const perPage = 20

// Index — за замовчуванням лише заявки на розгляді; ?status= (порожній) чи all — усі.
func Index(r *web.Request) *web.Response {
	viewer := panel.Viewer(r)
	if err := panel.Authorize(r, viewer.CanViewTeacherApplications()); err != nil {
		return web.Fail(err)
	}

	pending := models.ApplicationPending
	status := &pending
	if values, sent := r.URL.Query()["status"]; sent {
		status = nil
		if s := models.TeacherApplicationStatus(values[0]); slices.Contains(models.TeacherApplicationStatuses, s) {
			status = &s
		}
	}

	sort := panel.ParseSort(r, []string{"created_at"}, panel.Sort{Column: "created_at", Direction: "desc"})
	search := panel.Search(r)
	page, err := admin.Applications(r, admin.List{Search: search, Column: sort.Column, Desc: sort.Desc()}, status,
		r.Page(perPage), viewer.CanReviewTeacherApplication)
	if err != nil {
		return web.Fail(err)
	}

	return panel.Render(r, "Admin/TeacherApplications/Index", inertia.Props{
		"items":    page.WithQueryString(),
		"filters":  inertia.Props{"search": panel.Nullable(search), "status": status},
		"sort":     sort,
		"statuses": admin.ApplicationStatusOptions(),
	}, map[string]bool{"review": viewer.CanReviewTeacherApplications()})
}

// Show — картка заявки з рішенням.
func Show(r *web.Request) *web.Response {
	viewer := panel.Viewer(r)
	if err := panel.Authorize(r, viewer.CanViewTeacherApplications()); err != nil {
		return web.Fail(err)
	}
	application, err := model.FromRoute[models.TeacherApplication](r, "application")
	if err != nil {
		return web.Fail(err)
	}

	card, err := admin.Application(r, &application, viewer.CanReviewTeacherApplication(&application))
	if err != nil {
		return web.Fail(err)
	}

	return panel.Render(r, "Admin/TeacherApplications/Show", inertia.Props{
		"application": card,
	}, map[string]bool{"review": card.CanReview})
}
