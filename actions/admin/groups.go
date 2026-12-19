package admin

import (
	"context"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"app/models"
)

// GroupRow — рядок списку груп.
type GroupRow struct {
	ID            int64        `json:"id"`
	Name          string       `json:"name"`
	Course        *CourseProps `json:"course"`
	StudentsCount int          `json:"students_count"`
	IsArchived    bool         `json:"is_archived"`
	CreatedAt     time.Time    `json:"created_at"`
}

// CourseProps — курс групи.
type CourseProps struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

// GroupFilter — фільтри списку груп; nil — без фільтра.
type GroupFilter struct {
	Archived *bool
	CourseID *int64
}

// GroupSortColumns — sortable колонки StudyGroupResource.
var GroupSortColumns = []string{"name", "course", "students_count", "is_archived", "created_at"}

var groupSortExpressions = map[string]string{
	"name":           "name",
	"course":         "(select c.title from courses c where c.id = study_groups.course_id)",
	"students_count": "(select count(*) from enrollments e where e.study_group_id = study_groups.id and e.role = 'student')",
	"is_archived":    "is_archived",
	"created_at":     "created_at",
}

// Groups — StudyGroupResource::table: групи всіх курсів, лише перегляд.
func Groups(ctx context.Context, list List, filter GroupFilter, page pagination.Page) (*pagination.Paginator[GroupRow], error) {
	query := model.Query[models.StudyGroup]().
		With("course").
		WithCountWhere("enrollments", func(q *model.Builder[models.Enrollment]) *model.Builder[models.Enrollment] {
			return q.WhereEq("role", models.EnrollmentStudent)
		})
	if list.Search != "" {
		pattern := likePattern(list.Search)
		query = query.WhereRaw(`(name ilike ? escape '!' or exists (select 1 from courses c
			where c.id = study_groups.course_id and c.title ilike ? escape '!'))`, pattern, pattern)
	}
	if filter.Archived != nil {
		query = query.WhereEq("is_archived", *filter.Archived)
	}
	if filter.CourseID != nil {
		query = query.WhereEq("course_id", *filter.CourseID)
	}

	groups, err := query.OrderByRaw(list.order(groupSortExpressions[list.Column])).Paginate(ctx, page)
	if err != nil {
		return nil, err
	}

	return groups.Map[GroupRow](func(group models.StudyGroup) GroupRow {
		row := GroupRow{
			ID:            group.ID,
			Name:          group.Name,
			StudentsCount: deref(group.EnrollmentsCount),
			IsArchived:    group.IsArchived,
			CreatedAt:     group.CreatedAt,
		}
		if group.Course != nil {
			row.Course = &CourseProps{ID: group.Course.ID, Title: group.Course.Title}
		}

		return row
	}), nil
}
