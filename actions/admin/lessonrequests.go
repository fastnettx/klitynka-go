package admin

import (
	"context"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"app/models"
)

// LessonRequestRow — рядок списку заявок на заняття.
type LessonRequestRow struct {
	ID          int64                      `json:"id"`
	Name        string                     `json:"name"`
	Contact     string                     `json:"contact"`
	Subject     *Option                    `json:"subject"`
	GradeLevel  *int16                     `json:"grade_level"`
	Comment     *string                    `json:"comment"`
	Status      models.LessonRequestStatus `json:"status"`
	StatusLabel string                     `json:"status_label"`
	StatusColor string                     `json:"status_color"`
	CreatedAt   time.Time                  `json:"created_at"`
	// Які статуси можна поставити зараз (кнопки «Звʼязалися», «Закрити»).
	CanContact bool `json:"can_contact"`
	CanClose   bool `json:"can_close"`
}

// LessonRequests — LessonRequestResource::table: пошук за іменем і контактом, фільтр
// статусу, найновіші першими.
func LessonRequests(ctx context.Context, list List, status *models.LessonRequestStatus, page pagination.Page, canSet func(*models.LessonRequest, models.LessonRequestStatus) bool) (*pagination.Paginator[LessonRequestRow], error) {
	query := model.Query[models.LessonRequest]()
	if list.Search != "" {
		pattern := likePattern(list.Search)
		query = query.WhereRaw("(name ilike ? escape '!' or contact ilike ? escape '!')", pattern, pattern)
	}
	if status != nil {
		query = query.WhereEq("status", *status)
	}

	requests, err := query.OrderByRaw(list.order("created_at")).Paginate(ctx, page)
	if err != nil {
		return nil, err
	}

	return requests.Map[LessonRequestRow](func(request models.LessonRequest) LessonRequestRow {
		row := LessonRequestRow{
			ID:          request.ID,
			Name:        request.Name,
			Contact:     request.Contact,
			GradeLevel:  request.GradeLevel,
			Comment:     request.Comment,
			Status:      request.Status,
			StatusLabel: request.Status.Label(),
			StatusColor: request.Status.Color(),
			CreatedAt:   request.CreatedAt,
			CanContact:  canSet(&request, models.LessonRequestContacted),
			CanClose:    canSet(&request, models.LessonRequestClosed),
		}
		if request.Subject != nil {
			row.Subject = &Option{Value: *request.Subject, Label: request.Subject.Label()}
		}

		return row
	}), nil
}

// LessonRequestStatusOptions — статуси для фільтра.
func LessonRequestStatusOptions() []Option {
	options := make([]Option, len(models.LessonRequestStatuses))
	for i, status := range models.LessonRequestStatuses {
		options[i] = Option{Value: status, Label: status.Label()}
	}

	return options
}
