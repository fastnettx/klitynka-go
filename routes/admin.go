package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/routing"

	"app/accounts"
	adminbonuslessons "app/handlers/admin/bonuslessons"
	"app/handlers/admin/bonusthresholds"
	"app/handlers/admin/courseopenings"
	admincourses "app/handlers/admin/courses"
	adminfreelearning "app/handlers/admin/freelearning"
	admingradingscales "app/handlers/admin/gradingscales"
	admingroups "app/handlers/admin/groups"
	adminhome "app/handlers/admin/home"
	adminlessonrequests "app/handlers/admin/lessonrequests"
	"app/handlers/admin/lessonrequeststatuses"
	adminmessagereports "app/handlers/admin/messagereports"
	"app/handlers/admin/nmtcoefficients"
	"app/handlers/admin/nmtexports"
	"app/handlers/admin/nmtimports"
	"app/handlers/admin/nmtpublications"
	"app/handlers/admin/nmtscales"
	"app/handlers/admin/nmtsections"
	"app/handlers/admin/nmttestproblems"
	"app/handlers/admin/nmttests"
	"app/handlers/admin/nmttopics"
	"app/handlers/admin/panel"
	adminpermissions "app/handlers/admin/permissions"
	"app/handlers/admin/puzzlefigures"
	adminpuzzles "app/handlers/admin/puzzles"
	"app/handlers/admin/puzzlesections"
	"app/handlers/admin/puzzlestatuses"
	adminroles "app/handlers/admin/roles"
	adminapplications "app/handlers/admin/teacherapplications"
	"app/handlers/admin/teacherapprovals"
	"app/handlers/admin/teacherrejections"
	"app/handlers/admin/useractivations"
	adminusers "app/handlers/admin/users"
	"app/handlers/bonuslessonredemptions"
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
			route.Put("/courses/{course}/open", courseopenings.Update).Name("admin.courses.open")
			route.Get("/free-learning", adminfreelearning.Edit).Name("admin.free-learning")
			route.Put("/free-learning", adminfreelearning.Update).Name("admin.free-learning.update")
			route.Delete("/courses/{course}", admincourses.Destroy).Name("admin.courses.destroy")

			route.Get("/groups", admingroups.Index).Name("admin.groups")

			route.Get("/grading-scales", admingradingscales.Index).Name("admin.grading-scales")
			route.Get("/grading-scales/{scale}/edit", admingradingscales.Edit).Name("admin.grading-scales.edit")
			route.Put("/grading-scales/{scale}", admingradingscales.Update).Name("admin.grading-scales.update")

			// Головоломки й бонусні заняття (G10).
			route.Get("/puzzles", adminpuzzles.Index).Name("admin.puzzles")
			route.Put("/puzzles/section", puzzlesections.Update).Name("admin.puzzles.section")
			route.Get("/puzzles/create", adminpuzzles.Create).Name("admin.puzzles.create")
			route.Post("/puzzles", adminpuzzles.Store).Name("admin.puzzles.store")
			route.Get("/puzzles/{puzzle}/edit", adminpuzzles.Edit).Name("admin.puzzles.edit")
			route.Put("/puzzles/{puzzle}", adminpuzzles.Update).Name("admin.puzzles.update")
			route.Delete("/puzzles/{puzzle}", adminpuzzles.Destroy).Name("admin.puzzles.destroy")
			route.Put("/puzzles/{puzzle}/status", puzzlestatuses.Update).Name("admin.puzzles.status")
			route.Post("/puzzles/{puzzle}/figures", puzzlefigures.Store).Name("admin.puzzles.figures.store")
			route.Delete("/puzzles/{puzzle}/figures/{figure}", puzzlefigures.Destroy).Name("admin.puzzles.figures.destroy")

			// Підготовка до НМТ (G14).
			route.Get("/nmt", nmttests.Index).Name("admin.nmt")
			route.Put("/nmt/section", nmtsections.Update).Name("admin.nmt.section")
			route.Get("/nmt/topics", nmttopics.Index).Name("admin.nmt.topics")
			route.Post("/nmt/topics", nmttopics.Store).Name("admin.nmt.topics.store")
			route.Put("/nmt/topics/{topic}", nmttopics.Update).Name("admin.nmt.topics.update")
			route.Delete("/nmt/topics/{topic}", nmttopics.Destroy).Name("admin.nmt.topics.destroy")
			route.Get("/nmt/scales", nmtscales.Index).Name("admin.nmt.scales")
			route.Post("/nmt/scales", nmtscales.Store).Name("admin.nmt.scales.store")
			route.Delete("/nmt/scales/{scale}", nmtscales.Destroy).Name("admin.nmt.scales.destroy")
			route.Get("/nmt/coefficients", nmtcoefficients.Index).Name("admin.nmt.coefficients")
			route.Post("/nmt/coefficients", nmtcoefficients.Store).Name("admin.nmt.coefficients.store")
			route.Delete("/nmt/coefficients/{coefficients}", nmtcoefficients.Destroy).Name("admin.nmt.coefficients.destroy")
			route.Post("/nmt/imports", nmtimports.Store).Name("admin.nmt.imports.store")
			route.Get("/nmt/tests/create", nmttests.Create).Name("admin.nmt.tests.create")
			route.Post("/nmt/tests", nmttests.Store).Name("admin.nmt.tests.store")
			route.Get("/nmt/tests/{test}/edit", nmttests.Edit).Name("admin.nmt.tests.edit")
			route.Put("/nmt/tests/{test}", nmttests.Update).Name("admin.nmt.tests.update")
			route.Delete("/nmt/tests/{test}", nmttests.Destroy).Name("admin.nmt.tests.destroy")
			route.Put("/nmt/tests/{test}/problems", nmttestproblems.Update).Name("admin.nmt.tests.problems")
			route.Put("/nmt/tests/{test}/publication", nmtpublications.Update).Name("admin.nmt.tests.publication")
			route.Get("/nmt/tests/{test}/export", nmtexports.Show).Name("admin.nmt.tests.export")

			// Скарги на повідомлення в розмовах (G16).
			route.Get("/message-reports", adminmessagereports.Index).Name("admin.message-reports")
			route.Put("/message-reports/{report}", adminmessagereports.Update).Name("admin.message-reports.resolve")

			route.Get("/bonus-lessons", adminbonuslessons.Index).Name("admin.bonus-lessons")
			route.Put("/bonus-lessons/threshold", bonusthresholds.Update).Name("admin.bonus-lessons.threshold")
			// Той самий обробник, що й у викладача: адмін може не мати ролі в кабінеті.
			route.Post("/bonus-lessons/{bonus}/redemption", bonuslessonredemptions.Store).Name("admin.bonus-lessons.redeem")

			route.Get("/roles", adminroles.Index).Name("admin.roles")
			route.Get("/permissions", adminpermissions.Index).Name("admin.permissions")
		})
}
