package users

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// NotificationEvents — події з налаштуваннями листів, у порядку екрана профілю.
var NotificationEvents = []models.NotificationEvent{
	models.EventAssignmentIssued,
	models.EventDeadlineSoon,
	models.EventSubmissionReturned,
	models.EventSubmissionGraded,
	models.EventCommentAdded,
	models.EventMessageReceived,
	models.EventParentLinked,
	models.EventWeeklyDigest,
}

// EmailSettings — повна карта «подія → чи слати лист». Чого не вимикали — увімкнено.
func EmailSettings(user *models.User) map[models.NotificationEvent]bool {
	settings := make(map[models.NotificationEvent]bool, len(NotificationEvents))
	for _, event := range NotificationEvents {
		settings[event] = true
		if user.EmailNotifications != nil {
			if on, ok := user.EmailNotifications.V[string(event)]; ok {
				settings[event] = on
			}
		}
	}

	return settings
}

// UpdateEmailSettings зберігає лише вимкнені події; нічого не вимкнено — NULL. Так
// нова подія з часом стає ввімкненою для всіх, як у PHP-версії.
func UpdateEmailSettings(ctx context.Context, user *models.User, settings map[models.NotificationEvent]bool) error {
	off := map[string]bool{}
	for _, event := range NotificationEvents {
		if !settings[event] {
			off[string(event)] = false
		}
	}

	var value any
	if len(off) > 0 {
		value = db.JSON[map[string]bool]{V: off}
	}

	return model.Update(ctx, user, db.Values{"email_notifications": value})
}
