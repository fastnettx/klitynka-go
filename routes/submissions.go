package routes

import (
	"go.laravel.com/routing"

	"app/handlers/answerphotos"
	"app/handlers/submissionanswers"
	"app/handlers/submissions"
	"app/handlers/submissionsubmits"
	"app/limits"
)

// submissionRoutes — здача учня (G5). Автозбереження й фото — ендпоїнти для fetch
// (JSON), «Здати» — форма Inertia. Ліміти стоять перед перевіркою прав, як у PHP
// (throttle іде раніше за can:), тож рахуються й відмови 403/404.
func submissionRoutes(route *routing.Router) {
	route.Get("/submissions/{submission}", submissions.Show).Name("submissions.show")
	route.Put("/submissions/{submission}/answers/{problem}", submissionanswers.Update).
		Name("submissions.answers.update").Middleware(limits.Answers())
	route.Post("/submissions/{submission}/submit", submissionsubmits.Store).Name("submissions.submit")
	route.Post("/submissions/{submission}/answers/{problem}/photos", answerphotos.Store).
		Name("submissions.photos.store").Middleware(limits.AnswerPhotos())
	route.Delete("/submissions/{submission}/answers/{problem}/photos/{photo}", answerphotos.Destroy).
		Name("submissions.photos.destroy")
}
