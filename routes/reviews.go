package routes

import (
	"go.laravel.com/routing"

	"app/handlers/reviewqueues"
	"app/handlers/reviews"
	"app/handlers/submissioncomments"
	"app/handlers/submissiongrades"
	"app/handlers/submissionreturns"
	"app/limits"
)

// reviewRoutes — перевірка робіт (G6): черга курсу й екран перевірки — сторінки
// Inertia, «Оцінити» й «Повернути» — форми, коментар — ендпоїнт для fetch (JSON).
// Ліміт коментарів стоїть перед перевіркою прав, як у PHP (throttle раніше за can:).
func reviewRoutes(route *routing.Router) {
	route.Get("/courses/{course}/review", reviewqueues.Show).Name("courses.review")
	route.Get("/review/{submission}", reviews.Show).Name("review.show")
	route.Put("/submissions/{submission}/grade", submissiongrades.Update).Name("submissions.grade")
	route.Post("/submissions/{submission}/return", submissionreturns.Store).Name("submissions.return")
	route.Post("/submissions/{submission}/comments", submissioncomments.Store).
		Name("submissions.comments.store").Middleware(limits.Comments())
}
