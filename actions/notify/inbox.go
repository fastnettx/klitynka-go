package notify

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"app/models"
)

// notifiableType — notifiable_type рядків користувача (channels.InAppRoute).
const notifiableType = "user"

// Item — NotificationResource: id, подія, знімок даних (без дубля event), коли
// прочитано й коли надійшло. Текст складає фронтенд.
type Item struct {
	ID        string          `json:"id"`
	Event     string          `json:"event"`
	Data      json.RawMessage `json:"data"`
	ReadAt    *time.Time      `json:"read_at"`
	CreatedAt time.Time       `json:"created_at"`
}

func own(userID int64) *model.Builder[models.Notification] {
	return model.Query[models.Notification]().
		WhereEq("notifiable_type", notifiableType).
		WhereEq("notifiable_id", userID)
}

// Page — сповіщення користувача, найновіші першими; unreadOnly — лише непрочитані.
func Page(ctx context.Context, userID int64, unreadOnly bool, page pagination.Page) (*pagination.Paginator[Item], error) {
	query := own(userID)
	if unreadOnly {
		query = query.WhereNull("read_at")
	}

	notifications, err := query.OrderByDesc("created_at").OrderByDesc("id").Paginate(ctx, page)
	if err != nil {
		return nil, err
	}

	return notifications.Map[Item](toItem), nil
}

func toItem(n models.Notification) Item {
	data := map[string]json.RawMessage{}
	if err := json.Unmarshal([]byte(n.Data), &data); err != nil || data == nil {
		data = map[string]json.RawMessage{}
	}
	delete(data, "event")
	encoded, _ := json.Marshal(data)

	return Item{ID: n.ID.String(), Event: n.Type, Data: encoded, ReadAt: n.ReadAt, CreatedAt: n.CreatedAt}
}

// UnreadCount — скільки непрочитаних (лічильник дзвіночка).
func UnreadCount(ctx context.Context, userID int64) (int, error) {
	return own(userID).WhereNull("read_at").Count(ctx)
}

// MarkRead — позначити прочитаним одне сповіщення. Шукається серед сповіщень самого
// користувача: чуже id дає 404, а не чуже сповіщення (MarkNotificationReadService).
func MarkRead(ctx context.Context, userID int64, id string) error {
	parsed, err := uuid.Parse(id)
	if err != nil {
		return &db.NotFoundError{}
	}

	notification, err := own(userID).WhereEq("id", parsed).First(ctx)
	if err != nil {
		return err
	}
	if notification.ReadAt != nil {
		return nil
	}

	return model.Update(ctx, &notification, db.Values{"read_at": date.Now(ctx)})
}

// MarkAllRead — усі непрочитані сповіщення користувача.
func MarkAllRead(ctx context.Context, userID int64) error {
	_, err := own(userID).WhereNull("read_at").Update(ctx, db.Values{"read_at": date.Now(ctx)})

	return err
}

// DeleteAllOf — усі сповіщення користувача (перед видаленням акаунта: у таблиці
// поліморфний звʼязок без зовнішнього ключа, каскаду немає).
func DeleteAllOf(ctx context.Context, userID int64) error {
	_, err := own(userID).Delete(ctx)

	return err
}
