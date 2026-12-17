package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/attachments"
	"app/handlers/dashboard"
	"app/handlers/devui"
	"app/handlers/googlecallbacks"
	"app/handlers/googlelogins"
	"app/handlers/greetings"
	"app/handlers/home"
	"app/handlers/registrations"
	"app/handlers/sessions"
	"app/handlers/socialaccounts"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", home.Show).Name("home")
	route.Post("/prototype/greet", greetings.Store).Name("prototype.greet")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/register", registrations.Create).Name("register")
		route.Post("/register", registrations.Store)
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
		route.Get("/auth/google/redirect", googlelogins.Create).Name("google.redirect")
	})

	// Спільний для входу й привʼязки: Google знає одну адресу повернення.
	route.Get("/auth/google/callback", googlecallbacks.Show).Name("google.callback")

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/dashboard", dashboard.Show).Name("dashboard")
		route.Post("/prototype/attachments", attachments.Store).Name("prototype.attachments")
		route.Post("/logout", sessions.Destroy).Name("logout")
		route.Post("/me/social-accounts/google", socialaccounts.Store).Name("google.link")
		route.Delete("/me/social-accounts/google", socialaccounts.Destroy).Name("google.unlink")
	})

	// Вітрина компонентів — інструмент розробки, у продакшні її немає.
	if cfg.App.Env != config.Production {
		route.Get("/dev/ui", devui.Show).Name("dev.ui")
	}

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
