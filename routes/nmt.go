package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/head"
	"go.laravel.com/routing"

	"app/accounts"
	"app/handlers/nmtattemptanswers"
	"app/handlers/nmtattemptfinishes"
	"app/handlers/nmtattempts"
	"app/handlers/nmtcalculators"
	"app/handlers/nmthistory"
	"app/handlers/nmttests"
	"app/limits"
)

// nmtRoutes — «Підготовка до НМТ» (G14). Відкриті гостю: тест проходять без реєстрації.
// У пошук ідуть список і сторінка тесту, а спроби — особисті (типове `noindex`).
func nmtRoutes(route *routing.Router, indexed head.Head) {
	route.Middleware(accounts.EnsureActive{}, nmttests.Enabled{}, nmttests.ClaimGuest{}).Group(func(route *routing.Router) {
		route.Get("/nmt", nmttests.Index).Name("nmt").WithHead(head.Head{
			Title:       "Підготовка до НМТ з математики — тести онлайн",
			Description: "Тести НМТ з математики у форматі іспиту: таймер, автоматична перевірка й бал за шкалою 100–200. Без реєстрації.",
			Robots:      indexed.Robots,
		})
		route.Get("/nmt/tests/{test}", nmttests.Show).Name("nmt.tests.show").WithHead(indexed)
		route.Get("/nmt/calculator", nmtcalculators.Show).Name("nmt.calculator").WithHead(indexed)
		route.Get("/nmt/history", nmthistory.Index).Name("nmt.history").Middleware(auth.Authenticate{})
		route.Post("/nmt/tests/{test}/attempts", nmtattempts.Store).Name("nmt.attempts.store").
			Middleware(limits.NmtAttempts())
		route.Get("/nmt/attempts/{attempt}", nmtattempts.Show).Name("nmt.attempts.show")
		route.Put("/nmt/attempts/{attempt}/answers/{problem}", nmtattemptanswers.Update).Name("nmt.answers.update").
			Middleware(limits.NmtAnswers())
		route.Post("/nmt/attempts/{attempt}/finish", nmtattemptfinishes.Store).Name("nmt.attempts.finish")
	})
}
