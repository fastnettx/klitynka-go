package routes

import (
	"go.laravel.com/routing"

	"app/handlers/children"
	"app/handlers/linkedparents"
	"app/handlers/parentcodes"
)

// parentRoutes — привʼязки батьків (G7). Учень — у профілі: код і відвʼязка; батьки —
// у своєму кабінеті на головній: привʼязати дитину кодом і прибрати її. Ліміт спроб
// коду (limits.ParentLinks) рахує обробник після перевірки ролі, як у PHP.
func parentRoutes(route *routing.Router) {
	route.Post("/profile/parent-code", parentcodes.Store).Name("profile.parent-code")
	route.Delete("/profile/parents/{parent}", linkedparents.Destroy).Name("profile.parents.destroy")
	route.Post("/children", children.Store).Name("children.store")
	route.Delete("/children/{child}", children.Destroy).Name("children.destroy")
}
