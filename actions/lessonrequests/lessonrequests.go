// Package lessonrequests — заявка на пробне заняття з лендінгу.
package lessonrequests

import (
	"context"
	"log/slog"

	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/access"
	"app/mails"
	"app/models"
)

// Request — поля форми; порожні необовʼязкові — nil.
type Request struct {
	Name       string
	Contact    string
	Subject    *models.Subject
	GradeLevel *int16
	Comment    *string
}

// Create зберігає заявку й пише адміністраторам. Збій листа заявку не скасовує: вона
// вже в адмінці, тож людина бачить успіх, а помилку отримує журнал.
func Create(ctx context.Context, request Request, listURL string) error {
	lesson := models.LessonRequest{
		Name:       request.Name,
		Contact:    request.Contact,
		Subject:    request.Subject,
		GradeLevel: request.GradeLevel,
		Comment:    request.Comment,
		Status:     models.LessonRequestNew,
	}
	if err := model.Create(ctx, &lesson); err != nil {
		return err
	}

	recipients, err := access.ActiveUsersWith(ctx, access.LessonRequestsView)
	if err != nil {
		slog.ErrorContext(ctx, "lesson request: recipients", "error", err)
		return nil
	}

	message := mails.LessonRequestReceived{
		Name: lesson.Name, Contact: lesson.Contact, Subject: lesson.Subject,
		GradeLevel: lesson.GradeLevel, Comment: lesson.Comment, URL: listURL,
	}
	for _, recipient := range recipients {
		if err := mail.To(&recipient).Queue(ctx, message); err != nil {
			slog.ErrorContext(ctx, "lesson request: mail", "error", err, "lesson_request_id", lesson.ID)
		}
	}

	return nil
}

// SetStatus — UpdateLessonRequestStatusService: адмін звʼязався з людиною чи закрив заявку.
func SetStatus(ctx context.Context, request *models.LessonRequest, status models.LessonRequestStatus) error {
	return model.Update(ctx, request, db.Values{"status": status})
}

// Delete — дані заявки (імʼя й контакт людини) видаляються назавжди.
func Delete(ctx context.Context, request *models.LessonRequest) error {
	return model.Delete(ctx, request)
}
