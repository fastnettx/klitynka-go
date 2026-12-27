// Package nmtattemptfinishes — «Завершити тест».
package nmtattemptfinishes

import (
	"go.laravel.com/web"

	"app/actions/nmt"
	"app/handlers/nmtattempts"
)

// Form — TimeUp ставить таймер сторінки, а не людина.
type Form struct {
	TimeUp bool `json:"time_up"`
}

// Store рахує результат; повторне натискання лише показує його. Таймеру сторінки на слово
// не віримо: годинник пристрою могли перевести вперед. Якщо час ще є, спроба триває, а
// сторінка приходить свіжою.
func Store(r *web.Request) *web.Response {
	attempt, err := nmtattempts.Find(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if form.TimeUp {
		up, err := nmt.TimeIsUp(r, &attempt)
		if err != nil {
			return web.Fail(err)
		}
		if !up {
			return web.Redirect(nmtattempts.Path(attempt.ID))
		}
	}
	if _, err := nmt.Finish(r, attempt.ID); err != nil {
		return web.Fail(err)
	}

	return web.Redirect(nmtattempts.Path(attempt.ID))
}
