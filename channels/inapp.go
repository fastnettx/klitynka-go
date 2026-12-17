package channels

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/notification"
)

// Прототип G0, крок 14: каналу `database` у Laravel Go немає, тож пишемо свій —
// дзвіночок у застосунку читає таблицю notifications, як у PHP-версії.

// InAppNotifiable — отримувач сповіщень у застосунку (користувач).
type InAppNotifiable interface {
	InAppRoute() InAppRoute
}

// InAppRoute — куди писати: notifiable_type/notifiable_id, як morphs у PHP.
type InAppRoute struct {
	Type string `json:"type"`
	ID   int64  `json:"id"`
}

// InApp — одне сповіщення. Event і Data лягають у колонку data так само, як у PHP:
// {"event": "...", ...payload}.
type InApp struct {
	Type  string         `json:"type"`
	Event string         `json:"event"`
	Data  map[string]any `json:"data"`
}

func (m InApp) Validate() error {
	if m.Type == "" || m.Event == "" {
		return errors.New("in-app notification needs a type and an event")
	}
	return nil
}

var InAppChannel = notification.NewChannel("in_app", InAppNotifiable.InAppRoute, sendInApp)

func sendInApp(ctx context.Context, route InAppRoute, message InApp) error {
	if route.ID == 0 {
		return nil
	}

	payload := map[string]any{"event": message.Event}
	for k, v := range message.Data {
		payload[k] = v
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	now := date.Now(ctx)
	return db.Table("notifications").Insert(ctx, db.Values{
		"id":              uuid.Must(uuid.NewV7()).String(),
		"type":            message.Type,
		"notifiable_type": route.Type,
		"notifiable_id":   route.ID,
		"data":            string(data),
		"created_at":      now,
		"updated_at":      now,
	})
}
