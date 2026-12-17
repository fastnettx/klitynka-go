package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/notification"
	"go.laravel.com/notificationtest"

	"app/database/factories"
	"app/notifications"
	"app/tests"
)

// Власний канал in_app пише рядок у notifications у форматі PHP-версії.
func TestInAppChannelWritesNotificationRow(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	if err := notification.Send(client.Context(), notifications.SubmissionGraded{SubmissionID: 7, Grade: 11}, &user); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("notifications", db.Values{
		"type":            "submission_graded",
		"notifiable_type": "user",
		"notifiable_id":   user.ID,
		"read_at":         nil,
	})
	client.AssertDatabaseHas("notifications", db.Values{"data": `{"event":"submission_graded","grade":11,"submission_id":7}`})
}

// Підробка бачить і власний канал — бізнес-тести не торкаються таблиці.
func TestInAppNotificationCanBeFaked(t *testing.T) {
	client := tests.New(t)
	sent := notificationtest.New(client)
	user := client.Create(factories.User)

	if err := notification.Send(client.Context(), notifications.SubmissionGraded{SubmissionID: 7, Grade: 11}, &user); err != nil {
		t.Fatal(err)
	}

	sent.AssertSentTo(&user, func(s notificationtest.Sent[notifications.SubmissionGraded]) bool {
		return s.Notification.Grade == 11
	})
	client.AssertDatabaseCount("notifications", 0)
}
