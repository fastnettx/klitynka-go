// Package teacherapprovals — «Підтвердити» заявку викладача.
package teacherapprovals

import (
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/users"
	"app/handlers/admin/panel"
	"app/models"
)

// Store — ApproveTeacherApplicationService: роль викладача й лист заявнику. Уже
// вирішена заявка — сповіщення «Заявку вже розглянуто».
func Store(r *web.Request) *web.Response {
	viewer := panel.Viewer(r)
	if err := panel.Authorize(r, viewer.CanReviewTeacherApplications()); err != nil {
		return web.Fail(err)
	}
	application, err := model.FromRoute[models.TeacherApplication](r, "application")
	if err != nil {
		return web.Fail(err)
	}

	if err := users.Approve(r, application.ID, viewer.UserID, config.From(r).App.URL); err != nil {
		if _, ok := panel.RuleBroken(err); ok {
			return panel.Refuse(r, "Заявку вже розглянуто")
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Заявку підтверджено")

	return web.Back()
}
