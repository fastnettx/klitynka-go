package bootstrap

import (
	"os"
	"regexp"
	"slices"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/notification"
	"go.laravel.com/web"

	"app/access"
	"app/actions/conversations"
	"app/actions/freelearning"
	"app/actions/nmt"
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
		// Метадані сторінок. За замовчуванням сторінка в пошук не йде: відкриті
		// (лендінг, юридичні, головоломки) вмикають індексацію самі в routes/web.go.
		Head: head.Config{
			Defaults: head.Head{
				Description: "Онлайн-заняття з математики, алгебри й геометрії для 5–11 класів і підготовка до НМТ: завдання, перевірка з коментарями, оцінки й кабінет для батьків.",
				Canonical:   head.CurrentURL(),
				Robots:      "noindex, nofollow",
				Type:        "website",
				SiteName:    "Клітинка",
				TwitterCard: "summary_large_image",
				Images:      []head.Image{{URL: "/og.png", Alt: "Клітинка — математика зрозуміло", Width: 1200, Height: 630}},
				Meta:        map[string]string{"og:locale": "uk_UA"},
			},
		},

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
			// Лічильник Google Analytics; порожньо — аналітики немає.
			if id := env.String("GOOGLE_ANALYTICS_ID"); analyticsIDPattern.MatchString(id) {
				analyticsID = id
			}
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

// analyticsID — ідентифікатор лічильника Google Analytics із GOOGLE_ANALYTICS_ID.
var (
	analyticsID        string
	analyticsIDPattern = regexp.MustCompile(`^G-[A-Z0-9]{4,20}$`)
)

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
		"messages_unread":      0,
		"admin_access":         false,
		"puzzles_enabled":      false,
		"free_learning":        false,
		"nmt_enabled":          false,
		"open_reviews":         false,
		"analytics_id":         "",
	}

	// Розділ відкритий і гостю: посилання «Головоломки» в шапці лендінгу й пункт меню
	// кабінету ховаються, коли адміністратор його вимкнув.
	enabled, err := puzzles.Enabled(r)
	if err != nil {
		return nil, err
	}
	props["puzzles_enabled"] = enabled
	// «Шкільна програма» — посилання на лендінгу й пункт меню учня.
	free, err := freelearning.Enabled(r)
	if err != nil {
		return nil, err
	}
	props["free_learning"] = free
	// «Підготовка до НМТ» — посилання в шапці, підвалі, на лендінгу й у меню учня.
	exams, err := nmt.Enabled(r)
	if err != nil {
		return nil, err
	}
	props["nmt_enabled"] = exams

	user := models.CurrentUser(r)
	if user == nil {
		// Аналітика — лише на відкритих сторінках і лише після згоди відвідувача
		// (банер у GuestLayout); у кабінеті лічильника немає.
		props["analytics_id"] = analyticsID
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
	// Лічильник розмов із непрочитаним — у меню, як дзвіночок.
	messages, err := conversations.UnreadCount(r, user.ID)
	if err != nil {
		return nil, err
	}
	props["messages_unread"] = messages
	// Пункт меню «Черга відкритих курсів» — тим, хто погодився перевіряти (G17).
	props["open_reviews"] = user.IsActive && user.ReviewsOpenCourses && slices.Contains(permissions, access.OpenReviewsTake)
	// Посилання «Адмінка» в меню — з уже прочитаних ролей і прав, без запиту.
	props["admin_access"] = policies.NewAdminViewer(user, roles, permissions).CanAccessPanel()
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
