package routes

import (
	"go.laravel.com/routing"

	"app/handlers/opencourseenrollments"
	"app/handlers/openreviewclaims"
	"app/handlers/openreviews"
	"app/handlers/openreviewsettings"
	"app/limits"
)

// freeLearningRoutes — відкриті курси «Шкільної програми» (G17) для тих, хто увійшов: вступ у
// відкритий курс, спільна черга перевірки й згода перевіряти. Сама сторінка /school
// відкрита всім і стоїть у Web.
func freeLearningRoutes(route *routing.Router) {
	route.Post("/school/courses/{course}/enrollments", opencourseenrollments.Store).Name("school.enrollments.store")

	route.Get("/open-reviews", openreviews.Index).Name("open-reviews")
	route.Post("/open-reviews/{submission}/claim", openreviewclaims.Store).Name("open-reviews.claim").
		Middleware(limits.Sensitive("open-review-claim"))
	route.Delete("/open-reviews/{submission}/claim", openreviewclaims.Destroy).Name("open-reviews.release")
	route.Put("/profile/open-reviews", openreviewsettings.Update).Name("profile.open-reviews")
}
