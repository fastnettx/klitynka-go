package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/routing"

	"app/accounts"
	admincourses "app/handlers/admin/courses"
	admingradingscales "app/handlers/admin/gradingscales"
	admingroups "app/handlers/admin/groups"
	adminhome "app/handlers/admin/home"
	adminlessonrequests "app/handlers/admin/lessonrequests"
	"app/handlers/admin/lessonrequeststatuses"
	"app/handlers/admin/panel"
	adminpermissions "app/handlers/admin/permissions"
	adminroles "app/handlers/admin/roles"
	adminapplications "app/handlers/admin/teacherapplications"
	"app/handlers/admin/teacherapprovals"
	"app/handlers/admin/teacherrejections"
	"app/handlers/admin/useractivations"
	adminusers "app/handlers/admin/users"
)

// adminRoutes — адмінка на Inertia замість Filament (G8). Підтвердження пошти й
// онбординг не потрібні, як і у Filament; доступ — panel.Access (User::canAccessPanel),
// кожна сторінка й дія перевіряє ще й своє право. «create» стоїть перед {id}.
func adminRoutes(route *routing.Router) {
	route.Prefix("/admin").Middleware(auth.Authenticate{}, accounts.EnsureActive{}, panel.Access{}).
		Group(func(route *routing.Router) {
			route.Get("/", adminhome.Show).Name("admin")

			route.Get("/users", adminusers.Index).Name("admin.users")
			route.Get("/users/create", adminusers.Create).Name("admin.users.create")
			route.Post("/users", adminusers.Store).Name("admin.users.store")
			route.Get("/users/{user}/edit", adminusers.Edit).Name("admin.users.edit")
			route.Put("/users/{user}", adminusers.Update).Name("admin.users.update")
			route.Delete("/users/{user}", adminusers.Destroy).Name("admin.users.destroy")
			route.Post("/users/{user}/activation", useractivations.Store).Name("admin.users.activation")

			route.Get("/teacher-applications", adminapplications.Index).Name("admin.teacher-applications")
			route.Get("/teacher-applications/{application}", adminapplications.Show).Name("admin.teacher-applications.show")
			route.Post("/teacher-applications/{application}/approval", teacherapprovals.Store).Name("admin.teacher-applications.approve")
			route.Post("/teacher-applications/{application}/rejection", teacherrejections.Store).Name("admin.teacher-applications.reject")

			route.Get("/lesson-requests", adminlessonrequests.Index).Name("admin.lesson-requests")
			route.Put("/lesson-requests/{lessonRequest}/status", lessonrequeststatuses.Update).Name("admin.lesson-requests.status")
			route.Delete("/lesson-requests/{lessonRequest}", adminlessonrequests.Destroy).Name("admin.lesson-requests.destroy")

			route.Get("/courses", admincourses.Index).Name("admin.courses")
			route.Get("/courses/create", admincourses.Create).Name("admin.courses.create")
			route.Post("/courses", admincourses.Store).Name("admin.courses.store")
			route.Get("/courses/{course}/edit", admincourses.Edit).Name("admin.courses.edit")
			route.Put("/courses/{course}", admincourses.Update).Name("admin.courses.update")
			route.Delete("/courses/{course}", admincourses.Destroy).Name("admin.courses.destroy")

			route.Get("/groups", admingroups.Index).Name("admin.groups")

			route.Get("/grading-scales", admingradingscales.Index).Name("admin.grading-scales")
			route.Get("/grading-scales/{scale}/edit", admingradingscales.Edit).Name("admin.grading-scales.edit")
			route.Put("/grading-scales/{scale}", admingradingscales.Update).Name("admin.grading-scales.update")

			route.Get("/roles", adminroles.Index).Name("admin.roles")
			route.Get("/permissions", adminpermissions.Index).Name("admin.permissions")
		})
}
