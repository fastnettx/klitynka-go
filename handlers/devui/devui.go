// Package devui — вітрина компонентів дизайн-системи. Лише поза продакшном.
package devui

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	return inertia.Render("Dev/Ui", nil)
}
