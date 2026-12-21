package routes

import (
	"go.laravel.com/routing"

	"app/handlers/bonuslessonredemptions"
	"app/handlers/leaderboards"
	"app/handlers/puzzleanswers"
	"app/handlers/puzzles"
	"app/limits"
)

// puzzleRoutes — «Цікаві задачі» (G10): головоломки, відповіді, рейтинг курсу й
// відмітка бонусного заняття викладачем.
func puzzleRoutes(route *routing.Router) {
	// Вимкнений розділ (налаштування адмінки) — 404 для сторінок головоломок.
	route.Middleware(puzzles.Enabled{}).Group(func(route *routing.Router) {
		route.Get("/puzzles", puzzles.Index).Name("puzzles")
		route.Get("/puzzles/{puzzle}", puzzles.Show).Name("puzzles.show")
		route.Post("/puzzles/{puzzle}/answers", puzzleanswers.Store).Name("puzzles.answers.store").
			Middleware(limits.PuzzleAnswers())
	})

	// Рейтинг при вимкненому розділі лишається тим, хто відмічає заняття проведеними
	// (перевірка — в обробнику): зароблене заняття має бути де закрити.
	route.Get("/courses/{course}/leaderboard", leaderboards.Show).Name("courses.leaderboard")
	route.Post("/bonus-lessons/{bonus}/redemption", bonuslessonredemptions.Store).Name("bonus-lessons.redeem")
}
