// Package nmtattempts — спроба пройти тест НМТ: почати й відкрити (проходження або
// результат).
package nmtattempts

import (
	"net/http"
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/nmt"
	"app/handlers/nmttests"
	"app/models"
)

// Form — з таймером чи без.
type Form struct {
	WithTimer bool `json:"with_timer"`
}

// Path — адреса спроби.
func Path(id int64) string { return "/nmt/attempts/" + strconv.FormatInt(id, 10) }

// Find — своя спроба з {attempt}; чужа — 404, ніби її немає.
func Find(r *web.Request) (models.NmtAttempt, error) {
	attempt, err := model.FromRoute[models.NmtAttempt](r, "attempt")
	if err != nil {
		return attempt, err
	}
	visitor, err := nmttests.VisitorOf(r)
	if err != nil {
		return attempt, err
	}
	if !visitor.Owns(&attempt) {
		return attempt, &web.Error{Status: http.StatusNotFound}
	}

	return attempt, nil
}

// Store починає спробу або повертає до незавершеної.
func Store(r *web.Request) *web.Response {
	test, visitor, err := nmttests.Find(r)
	if err != nil {
		return web.Fail(err)
	}
	if !visitor.CanTake {
		return web.Fail(&web.Error{Status: http.StatusForbidden})
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	visitor.EnsureKey()
	attempt, err := nmt.Start(r, visitor.Owner, test.ID, form.WithTimer)
	if err != nil {
		return web.Fail(err)
	}

	return visitor.Remember(web.Redirect(Path(attempt.ID)))
}

// Show — проходження, а після завершення — результат.
func Show(r *web.Request) *web.Response {
	attempt, err := Find(r)
	if err != nil {
		return web.Fail(err)
	}
	attempt, test, err := nmt.Current(r, attempt)
	if err != nil {
		return web.Fail(err)
	}

	guest := models.CurrentUser(r) == nil
	if attempt.FinishedAt != nil {
		result, figures, err := nmt.ShowResult(r, &attempt, &test)
		if err != nil {
			return web.Fail(err)
		}

		visitor, err := nmttests.VisitorOf(r)
		if err != nil {
			return web.Fail(err)
		}

		return inertia.Render("Nmt/Result", inertia.Props{
			"result": result, "figures": figures, "guest": guest,
			// Результат гостя видно й після входу без ролі учня, а історії тоді ще немає.
			"can": map[string]bool{"history": visitor.HasHistory()},
		})
	}

	page, figures, err := nmt.ShowOpen(r, &attempt, &test)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Nmt/Attempt", inertia.Props{"attempt": page, "figures": figures, "guest": guest})
}
