package bootstrap

import (
	"os"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/notification"
	"go.laravel.com/web"

	"app/access"
	"app/actions/notify"
	"app/actions/puzzles"
	"app/channels"
	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/mails"
	"app/models"
	"app/policies"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Proxies = trustedProxies()
			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,
		// Моделі, які може назвати attachable_type.
		Morphs: []any{models.Problem{}, models.Answer{}},

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),

		Configure:            configureDisks,
		NotificationChannels: []notification.Channel{channels.InAppChannel},
		Register: func(app *laravel.Registrar) error {
			env := app.Env()
			app.Mailer("smtp", mails.SMTP{
				Host:     env.String("MAIL_HOST"),
				Port:     env.Int("MAIL_PORT", 587),
				Username: env.String("MAIL_USERNAME"),
				Password: env.String("MAIL_PASSWORD"),
			})

			return nil
		},
	}
}

// share — props кожної сторінки. Ролі, права й лічильник дзвіночка читаються
// на кожен запит: три короткі запити, зате зміна ролі видна одразу. Лічильник —
// окремий ключ верхнього рівня `notifications_unread`: клієнт оновлює лише його
// (router.reload({only: ['notifications_unread']})), а `notifications` — prop
// сторінки сповіщень. `admin_access` — чи відкривається адмінка (User::canAccessPanel);
// `puzzles_enabled` — чи ввімкнено розділ «Цікаві задачі».
func share(r *web.Request) (inertia.Props, error) {
	props := inertia.Props{
		"name":                 config.From(r).App.Name,
		"status":               r.Session().Get("status"),
		"auth.user":            nil,
		"auth.roles":           []access.Role{},
		"auth.permissions":     []access.Permission{},
		"notifications_unread": 0,
		"admin_access":         false,
		"puzzles_enabled":      false,
	}

	user := models.CurrentUser(r)
	if user == nil {
		return props, nil
	}

	roles, err := access.RolesOf(r, user.ID)
	if err != nil {
		return nil, err
	}
	permissions, err := access.PermissionsOf(r, user.ID)
	if err != nil {
		return nil, err
	}
	unread, err := notify.UnreadCount(r, user.ID)
	if err != nil {
		return nil, err
	}

	props["auth.user"] = user
	props["auth.roles"] = roles
	props["auth.permissions"] = permissions
	props["notifications_unread"] = unread
	// Посилання «Адмінка» в меню — з уже прочитаних ролей і прав, без запиту.
	props["admin_access"] = policies.NewAdminViewer(user, roles, permissions).CanAccessPanel()
	// Пункт меню «Цікаві задачі» й кнопка рейтингу ховаються, коли розділ вимкнено.
	if props["puzzles_enabled"], err = puzzles.Enabled(r); err != nil {
		return nil, err
	}

	return props, nil
}

// trustedProxies — проксі, яким вірити в X-Forwarded-* (TRUSTED_PROXIES через кому).
// На сервері застосунок стоїть за Caddy, і без цього r.IP() давав би адресу Caddy
// (ліміти спрацьовували б на всіх разом), а посилання й кукі сесії — http замість
// https. Читається з оточення процесу: у контейнер його кладе Compose. Порожньо —
// нікому не віримо (локально проксі немає).
func trustedProxies() []string {
	var proxies []string
	for _, proxy := range strings.Split(os.Getenv("TRUSTED_PROXIES"), ",") {
		if proxy = strings.TrimSpace(proxy); proxy != "" {
			proxies = append(proxies, proxy)
		}
	}

	return proxies
}
