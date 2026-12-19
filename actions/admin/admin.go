// Package admin — списки й картки адмінки (заміна таблиць Filament). Тут лише читання;
// зміни роблять дії своїх доменів (users, courses, lessonrequests, gradebook).
package admin

import (
	"context"
	"strings"

	"go.laravel.com/model"

	"app/models"
)

// Option — пункт списку вибору.
type Option struct {
	Value any    `json:"value"`
	Label string `json:"label"`
}

// List — пошук і сортування списку з адреси. Column — ключ колонки, яку
// дозволив обробник; Desc — за спаданням.
type List struct {
	Search string
	Column string
	Desc   bool
}

func (l List) direction() string {
	if l.Desc {
		return "desc"
	}

	return "asc"
}

// order — «вираз напрям, id напрям»: однакові значення не перескакують між сторінками.
func (l List) order(expression string) string {
	return expression + " " + l.direction() + " nulls last, id " + l.direction()
}

func likePattern(search string) string {
	return "%" + strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(search) + "%"
}

// NewLessonRequestsCount — лічильник меню «Заявки на заняття».
func NewLessonRequestsCount(ctx context.Context) (int, error) {
	return model.Query[models.LessonRequest]().WhereEq("status", models.LessonRequestNew).Count(ctx)
}

// PendingApplicationsCount — лічильник меню «Заявки викладачів».
func PendingApplicationsCount(ctx context.Context) (int, error) {
	return model.Query[models.TeacherApplication]().WhereEq("status", models.ApplicationPending).Count(ctx)
}
