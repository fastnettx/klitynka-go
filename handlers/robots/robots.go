// Package robots — `robots.txt`: що пошуковику можна обходити.
package robots

import (
	"go.laravel.com/config"
	"go.laravel.com/web"
)

// closed — кабінет, адмінка й службові адреси: у пошуку їм не місце. Відкрите —
// лендінг, юридичні сторінки й головоломки.
var closed = []string{
	"/admin", "/dashboard", "/profile", "/courses", "/assignments", "/submissions",
	"/problems", "/reviews", "/gradebook", "/notifications", "/children", "/onboarding",
	"/application", "/login", "/register", "/forgot-password", "/reset-password",
	"/email", "/auth", "/join", "/bonus-lessons", "/lesson-requests", "/nmt/attempts", "/dev",
}

// Show віддає правила й адресу карти сайту.
func Show(r *web.Request) *web.Response {
	body := "User-agent: *\n"
	for _, path := range closed {
		body += "Disallow: " + path + "\n"
	}
	body += "\nSitemap: " + config.From(r).App.URL + "/sitemap.xml\n"

	return web.Text(body)
}
