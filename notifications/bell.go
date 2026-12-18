// Package notifications — сповіщення застосунку. Дзвіночок пише власний канал
// channels.InApp у таблицю notifications, як база PHP-версії: `type` — назва події,
// `data` — знімок назв курсу й завдання на момент події; текст складає фронтенд.
package notifications

import (
	"go.laravel.com/notification"

	"app/channels"
	"app/models"
)

// Bell — запис у дзвіночку. Лист іде окремо (actions/notify): дзвіночок пишеться
// одразу після коміту, а лист — через чергу, як у PHP-версії (viaConnections:
// database → sync).
type Bell struct {
	Event models.NotificationEvent
	Data  map[string]any
}

func (n Bell) Messages(*models.User) (notification.Messages, error) {
	return notification.Messages{
		Channels: []any{channels.InApp{Type: string(n.Event), Event: string(n.Event), Data: n.Data}},
	}, nil
}
