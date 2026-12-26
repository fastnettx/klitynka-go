package routes

import (
	"go.laravel.com/head"
	"go.laravel.com/routing"

	"app/accounts"
	"app/handlers/bonuslessonredemptions"
	"app/handlers/leaderboards"
	"app/handlers/puzzleanswers"
	"app/handlers/puzzles"
	"app/limits"
)

// publicPuzzleRoutes — «Цікаві задачі» (G10, G11): список, головоломка й відповідь.
// Відкриті гостю: його прогрес живе в сесії й переноситься в акаунт після входу учнем.
func publicPuzzleRoutes(route *routing.Router) {
	// Вимкнений розділ (налаштування адмінки) — 404 для сторінок головоломок. Вимкнений
	// акаунт із живою сесією виводимо й тут: маршрути поза групою кабінету.
	route.Middleware(accounts.EnsureActive{}, puzzles.Enabled{}, puzzles.ClaimGuest{}).Group(func(route *routing.Router) {
		route.Get("/puzzles", puzzles.Index).Name("puzzles").WithHead(head.Head{
			Title:       "Цікаві задачі й головоломки з математики",
			Description: "Головоломки з математики для школярів: розвʼязуйте онлайн без реєстрації, перевіряйте відповідь одразу й збирайте зірки.",
		})
		route.Get("/puzzles/{puzzle}", puzzles.Show).Name("puzzles.show")
		route.Post("/puzzles/{puzzle}/answers", puzzleanswers.Store).Name("puzzles.answers.store").
			Middleware(limits.PuzzleAnswers())
	})
}

// puzzleRoutes — рейтинг курсу й відмітка бонусного заняття викладачем (кабінет).
func puzzleRoutes(route *routing.Router) {
	// Рейтинг при вимкненому розділі лишається тим, хто відмічає заняття проведеними
	// (перевірка — в обробнику): зароблене заняття має бути де закрити.
	route.Get("/courses/{course}/leaderboard", leaderboards.Show).Name("courses.leaderboard")
	route.Post("/bonus-lessons/{bonus}/redemption", bonuslessonredemptions.Store).Name("bonus-lessons.redeem")
}
