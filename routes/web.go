package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/head"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/accounts"
	"app/handlers/courseinvites"
	"app/handlers/coursemembers"
	"app/handlers/courses"
	"app/handlers/coursestatuses"
	"app/handlers/coursestudents"
	"app/handlers/dashboard"
	"app/handlers/devui"
	"app/handlers/emailverifications"
	"app/handlers/freelearning"
	"app/handlers/googlecallbacks"
	"app/handlers/googlelogins"
	"app/handlers/grouparchives"
	"app/handlers/groupcodes"
	"app/handlers/home"
	"app/handlers/joins"
	"app/handlers/legal"
	"app/handlers/lessonrequests"
	"app/handlers/nmttests"
	"app/handlers/onboardings"
	"app/handlers/passwords"
	"app/handlers/problemarchives"
	"app/handlers/problemcopies"
	"app/handlers/problemfigures"
	"app/handlers/problems"
	"app/handlers/profilepasswords"
	"app/handlers/profiles"
	"app/handlers/puzzles"
	"app/handlers/registrations"
	"app/handlers/robots"
	"app/handlers/sessions"
	"app/handlers/sitemaps"
	"app/handlers/socialaccounts"
	"app/handlers/studentgroups"
	"app/handlers/studentnotes"
	"app/handlers/studygroups"
	"app/handlers/teacherapplications"
	"app/handlers/teaching"
	"app/handlers/topicorders"
	"app/handlers/topics"
	"app/handlers/verifiedemails"
	"app/limits"
)

func Web(route *routing.Router, cfg *config.Config) {
	// Відкриті сторінки — єдині, що потрапляють у пошук: решта сайту за замовчуванням
	// `noindex` (bootstrap, Head.Defaults).
	indexed := head.Head{Robots: "index, follow"}

	// Лендінг: гість бачить його, хто увійшов — іде на свій домашній екран.
	route.Get("/", home.Show).Name("home").WithHead(head.Head{
		Title:         "Клітинка — репетитор з математики, алгебри й геометрії онлайн",
		TitleTemplate: "%s",
		Robots:        indexed.Robots,
	})
	route.Post("/lesson-requests", lessonrequests.Store).Name("lesson-requests.store")
	route.Get("/terms", legal.Show).Name("terms").WithHead(head.Head{
		Title:       "Умови користування",
		Description: "Умови користування платформою «Клітинка» для учнів, батьків і викладачів.",
		Robots:      indexed.Robots,
	})
	route.Get("/privacy", legal.Show).Name("privacy").WithHead(head.Head{
		Title:       "Політика конфіденційності",
		Description: "Які дані збирає «Клітинка», навіщо й як ними керувати.",
		Robots:      indexed.Robots,
	})
	route.Get("/robots.txt", robots.Show).Name("robots")
	route.Get("/sitemap.xml", sitemaps.Show).Name("sitemap")

	// «Шкільна програма» (G17) — відкриті курси, теж відкрита сторінка. Стара адреса
	// /free веде сюди.
	route.Get("/school", freelearning.Show).Name("school").WithHead(head.Head{
		Title:       "Шкільна програма — математика, алгебра, геометрія",
		Description: "Відкриті курси «Клітинки» за шкільною програмою: задачі з автоперевіркою без обмежень і кілька робіт на місяць, які перевіряє викладач. Далі — підготовка до НМТ.",
		Robots:      indexed.Robots,
	})
	route.Get("/free", func(*web.Request) *web.Response { return web.Redirect("/school") }).Name("free")

	// «Стати викладачем» (G18).
	route.Get("/teach", teaching.Show).Name("teach").WithHead(head.Head{
		Title:       "Стати викладачем математики онлайн",
		Description: "Ведіть курси й групи з математики, алгебри й геометрії в «Клітинці»: банк задач з автоперевіркою, перевірка фото із зошита, журнал і звіт батькам.",
		Robots:      indexed.Robots,
	})

	// «Цікаві задачі» відкриті й гостю (G11).
	publicPuzzleRoutes(route.WithHead(indexed))
	nmtRoutes(route, indexed)

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/register", registrations.Create).Name("register")
		route.Post("/register", registrations.Store).Middleware(limits.Auth("register"))
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store).Middleware(limits.Auth("login"))
		route.Get("/forgot-password", passwords.Create).Name("password.request")
		route.Post("/forgot-password", passwords.Store).Middleware(limits.Auth("forgot-password"))
		route.Get("/auth/google/redirect", googlelogins.Create).Name("google.redirect").
			Middleware(limits.Browser("google-redirect"))
	})

	// Відкриті всім: посилання з листів часто відкривають на іншому пристрої.
	route.Get("/reset-password/{token}", passwords.Edit).Name("password.reset")
	route.Post("/reset-password", passwords.Update).Name("password.update").
		Middleware(limits.Auth("reset-password"))
	route.Get("/email/verify/{id}/{hash}", emailverifications.Show).Name("verification.verify").
		Middleware(limits.Browser("verify"))
	route.Post("/email/verification-notification", emailverifications.Store).Name("verification.send").
		Middleware(limits.Auth("verification-resend"))
	route.Get("/email/verified", verifiedemails.Show).Name("verification.result")

	// Спільний для входу й привʼязки: Google знає одну адресу повернення.
	route.Get("/auth/google/callback", googlecallbacks.Show).Name("google.callback").
		Middleware(limits.Browser("google-callback"))

	route.Middleware(auth.Authenticate{}, accounts.EnsureActive{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")

		// Акаунт без ролі: «Хто ви?», анкета викладача, статус заявки. «Увійти як учень»
		// доступне й зі сторінки статусу заявки.
		route.Middleware(accounts.RequireStage{Stages: []accounts.Stage{
			accounts.Onboarding, accounts.ApplicationPending, accounts.ApplicationRejected,
		}}).Group(func(route *routing.Router) {
			route.Post("/onboarding", onboardings.Store).Name("onboarding.store")
		})
		route.Middleware(accounts.RequireStage{Stages: []accounts.Stage{accounts.Onboarding}}).
			Get("/onboarding", onboardings.Create).Name("onboarding")
		route.Middleware(accounts.RequireStage{Stages: []accounts.Stage{
			accounts.Onboarding, accounts.ApplicationRejected,
		}}).Group(func(route *routing.Router) {
			route.Get("/onboarding/teacher", teacherapplications.Create).Name("teacher-application.create")
			route.Post("/teacher-application", teacherapplications.Store).Name("teacher-application.store").
				Middleware(limits.Sensitive("teacher-application"))
		})
		route.Middleware(accounts.RequireStage{Stages: []accounts.Stage{
			accounts.ApplicationPending, accounts.ApplicationRejected,
		}}).Group(func(route *routing.Router) {
			route.Get("/application", teacherapplications.Show).Name("teacher-application")
			route.Delete("/teacher-application", teacherapplications.Destroy).Name("teacher-application.destroy")
		})

		// Кабінет — лише для акаунта з роллю.
		route.Middleware(accounts.RequireStage{Stages: []accounts.Stage{accounts.Ready}}, puzzles.ClaimGuest{}, nmttests.ClaimGuest{}).Group(func(route *routing.Router) {
			route.Get("/dashboard", dashboard.Show).Name("dashboard")
			route.Get("/profile", profiles.Show).Name("profile")
			route.Put("/profile", profiles.Update).Name("profile.update")
			route.Put("/profile/password", profilepasswords.Update).Name("profile.password").
				Middleware(limits.Sensitive("password"))
			route.Post("/me/social-accounts/google", socialaccounts.Store).Name("google.link").
				Middleware(limits.Sensitive("google-link"))
			route.Delete("/me/social-accounts/google", socialaccounts.Destroy).Name("google.unlink")

			courseRoutes(route)
			problemRoutes(route)
			assignmentRoutes(route)
			submissionRoutes(route)
			reviewRoutes(route)
			gradebookRoutes(route)
			parentRoutes(route)
			notificationRoutes(route)
			messageRoutes(route)
			freeLearningRoutes(route)
			puzzleRoutes(route)
		})
	})

	adminRoutes(route)

	// Вітрина компонентів — інструмент розробки, у продакшні її немає.
	if cfg.App.Env != config.Production {
		route.Get("/dev/ui", devui.Show).Name("dev.ui")
	}

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}

// problemRoutes — банк задач і рисунки (G4). /problems/create стоїть перед
// /problems/{problem}, щоб «create» не сприйняло за id.
func problemRoutes(route *routing.Router) {
	route.Get("/problems", problems.Index).Name("problems")
	route.Get("/problems/create", problems.Create).Name("problems.create")
	route.Post("/problems", problems.Store).Name("problems.store")
	route.Get("/problems/{problem}", problems.Show).Name("problems.show")
	route.Put("/problems/{problem}", problems.Update).Name("problems.update")
	route.Delete("/problems/{problem}", problems.Destroy).Name("problems.destroy")
	route.Post("/problems/{problem}/copies", problemcopies.Store).Name("problems.copies.store")
	route.Post("/problems/{problem}/archive", problemarchives.Store).Name("problems.archive")
	route.Delete("/problems/{problem}/archive", problemarchives.Destroy).Name("problems.restore")
	route.Post("/problems/{problem}/figures", problemfigures.Store).Name("problems.figures.store")
	route.Delete("/problems/{problem}/figures/{figure}", problemfigures.Destroy).Name("problems.figures.destroy")
}

// courseRoutes — курси, теми, групи, запрошення, вступ, учні й нотатки (G3).
func courseRoutes(route *routing.Router) {
	route.Get("/courses", courses.Index).Name("courses")
	route.Post("/courses", courses.Store).Name("courses.store")
	route.Get("/courses/{course}", courses.Show).Name("courses.show")
	route.Put("/courses/{course}", courses.Update).Name("courses.update")
	route.Delete("/courses/{course}", courses.Destroy).Name("courses.destroy")
	route.Put("/courses/{course}/status", coursestatuses.Update).Name("courses.status")

	route.Post("/courses/{course}/members", coursemembers.Store).Name("courses.members.store")
	route.Put("/courses/{course}/members/{user}", coursemembers.Update).Name("courses.members.update")
	route.Delete("/courses/{course}/members/{user}", coursemembers.Destroy).Name("courses.members.destroy")

	route.Post("/courses/{course}/topics", topics.Store).Name("topics.store")
	route.Put("/courses/{course}/topic-order", topicorders.Update).Name("topics.order")
	route.Put("/topics/{topic}", topics.Update).Name("topics.update")
	route.Delete("/topics/{topic}", topics.Destroy).Name("topics.destroy")

	route.Post("/courses/{course}/groups", studygroups.Store).Name("groups.store")
	route.Put("/groups/{group}", studygroups.Update).Name("groups.update")
	route.Delete("/groups/{group}", studygroups.Destroy).Name("groups.destroy")
	route.Post("/groups/{group}/code", groupcodes.Store).Name("groups.code")
	route.Post("/groups/{group}/archive", grouparchives.Store).Name("groups.archive")
	route.Delete("/groups/{group}/archive", grouparchives.Destroy).Name("groups.restore")

	route.Post("/courses/{course}/invites", courseinvites.Store).Name("invites.store")
	route.Delete("/invites/{invite}", courseinvites.Destroy).Name("invites.destroy")

	route.Get("/join", joins.Create).Name("join")
	route.Post("/join", joins.Store).Name("join.store")

	route.Get("/courses/{course}/students/{user}", coursestudents.Show).Name("courses.students.show")
	route.Put("/courses/{course}/students/{user}/group", studentgroups.Update).Name("courses.students.group")
	route.Post("/courses/{course}/students/{user}/notes", studentnotes.Store).Name("courses.students.notes.store")
	route.Delete("/student-notes/{note}", studentnotes.Destroy).Name("student-notes.destroy")
}
