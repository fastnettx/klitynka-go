package notifications

import (
	"go.laravel.com/notification"

	"app/channels"
	"app/models"
)

// SubmissionGraded — приклад для G0: оцінку виставлено, сповіщення в застосунку.
type SubmissionGraded struct {
	SubmissionID int64
	Grade        int
}

func (n SubmissionGraded) Messages(user *models.User) (notification.Messages, error) {
	return notification.Messages{
		Channels: []any{channels.InApp{
			Type:  "submission_graded",
			Event: "submission_graded",
			Data:  map[string]any{"submission_id": n.SubmissionID, "grade": n.Grade},
		}},
	}, nil
}
