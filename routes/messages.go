package routes

import (
	"go.laravel.com/routing"

	"app/handlers/conversationmessages"
	"app/handlers/conversations"
	"app/handlers/messagereports"
	"app/limits"
)

// messageRoutes — розмови учня з викладачами курсу (G16).
func messageRoutes(route *routing.Router) {
	route.Get("/messages", conversations.Index).Name("messages")
	route.Post("/messages", conversations.Store).Name("messages.open")
	route.Get("/messages/{conversation}", conversations.Show).Name("messages.show")
	route.Post("/messages/{conversation}/messages", conversationmessages.Store).Name("messages.send").
		Middleware(limits.Messages())
	route.Delete("/messages/{conversation}/messages/{message}", conversationmessages.Destroy).Name("messages.remove")
	route.Post("/messages/{conversation}/messages/{message}/reports", messagereports.Store).Name("messages.report").
		Middleware(limits.Sensitive("message-report"))
}
