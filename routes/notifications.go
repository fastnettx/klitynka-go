package routes

import (
	"go.laravel.com/routing"

	"app/handlers/notificationreads"
	"app/handlers/notifications"
	"app/handlers/notificationsettings"
)

// notificationRoutes — сторінка сповіщень, позначки «прочитано» й налаштування листів
// у профілі (G7).
func notificationRoutes(route *routing.Router) {
	route.Get("/notifications", notifications.Index).Name("notifications")
	route.Post("/notifications/read-all", notificationreads.Store).Name("notifications.read-all")
	route.Post("/notifications/{notification}/read", notificationreads.Update).Name("notifications.read")
	route.Put("/profile/email-notifications", notificationsettings.Update).Name("profile.notifications")
}
