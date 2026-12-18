package routes

import (
	"go.laravel.com/routing"

	"app/handlers/assignmentclosures"
	"app/handlers/assignmentpublications"
	"app/handlers/assignments"
)

// assignmentRoutes — завдання курсу (G5): складає й видає персонал курсу, обмежений
// асистент — у межах своїх груп. /assignments/new стоїть перед /{assignment}, щоб
// «new» не сприйняло за id.
func assignmentRoutes(route *routing.Router) {
	route.Get("/courses/{course}/assignments/new", assignments.Create).Name("assignments.create")
	route.Get("/courses/{course}/assignments/{assignment}", assignments.Show).Name("assignments.show")
	route.Post("/courses/{course}/assignments", assignments.Store).Name("assignments.store")
	route.Put("/assignments/{assignment}", assignments.Update).Name("assignments.update")
	route.Delete("/assignments/{assignment}", assignments.Destroy).Name("assignments.destroy")
	route.Post("/assignments/{assignment}/publish", assignmentpublications.Store).Name("assignments.publish")
	route.Post("/assignments/{assignment}/close", assignmentclosures.Store).Name("assignments.close")
}
