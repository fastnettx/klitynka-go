// Package teaching — відкрита сторінка «Стати викладачем» (G18): що отримує викладач,
// як долучитися, вимоги. Бачить і гість.
package teaching

import (
	"slices"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/access"
	"app/accounts"
	"app/actions/freelearning"
	"app/actions/openreviews"
	"app/models"
)

// Show — сторінка. waiting — скільки робіт відкритих курсів чекає перевірки (лише
// число), nil — розділ відкритих курсів вимкнено.
func Show(r *web.Request) *web.Response {
	viewer, err := viewerOf(r)
	if err != nil {
		return web.Fail(err)
	}
	enabled, err := freelearning.Enabled(r)
	if err != nil {
		return web.Fail(err)
	}
	var waiting *int
	if enabled {
		count, err := openreviews.WaitingCount(r)
		if err != nil {
			return web.Fail(err)
		}
		waiting = &count
	}

	return inertia.Render("Teaching/Show", inertia.Props{
		"viewer":  viewer,
		"waiting": waiting,
	})
}

// viewerOf: guest — гість; newcomer — увійшов, ролі ще немає; applicant — заявка на
// розгляді або відхилена (дата нової — на сторінці заявки); teacher — уже викладач;
// other — учень, батьки чи адміністратор: анкета їм закрита (одна роль на акаунт).
func viewerOf(r *web.Request) (string, error) {
	user := models.CurrentUser(r)
	if user == nil {
		return "guest", nil
	}
	account, err := accounts.Load(r, user.ID)
	if err != nil {
		return "", err
	}

	switch account.Stage() {
	case accounts.Onboarding:
		return "newcomer", nil
	case accounts.ApplicationPending, accounts.ApplicationRejected:
		return "applicant", nil
	}
	if slices.Contains(account.Roles, access.Teacher) {
		return "teacher", nil
	}

	return "other", nil
}
