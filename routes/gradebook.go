package routes

import (
	"go.laravel.com/routing"

	"app/handlers/gradebookexports"
	"app/handlers/gradebooks"
	"app/handlers/gradingscales"
	"app/handlers/progress"
)

// gradebookRoutes — журнал курсу, CSV, шкала курсу й прогрес учня (G6). Прогрес учня
// для персоналу — на картці учня курсу (coursestudents.Show).
func gradebookRoutes(route *routing.Router) {
	route.Get("/courses/{course}/gradebook", gradebooks.Show).Name("gradebook.show")
	route.Get("/courses/{course}/gradebook/export", gradebookexports.Show).Name("gradebook.export")
	route.Put("/courses/{course}/grading-scale", gradingscales.Update).Name("courses.grading-scale.update")
	route.Get("/progress", progress.Show).Name("progress")
}
