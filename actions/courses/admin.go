package courses

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// AdminFields — форма курсу в адмінці (CourseResource::form): без кольору, зате з
// викладачем і станом.
type AdminFields struct {
	Title       string
	Subject     models.Subject
	GradeLevel  *int16
	Description *string
	TeacherID   int64
	Status      models.CourseStatus
}

// CreateByAdmin — CreateCourse у Filament: курс для обраного викладача, далі
// SyncCourseTeacher. Шкала, як і в застосунку, — системна, доки викладач не задасть свою.
func CreateByAdmin(ctx context.Context, fields AdminFields) (models.Course, error) {
	course := models.Course{
		Title:       fields.Title,
		Subject:     fields.Subject,
		GradeLevel:  fields.GradeLevel,
		Description: fields.Description,
		TeacherID:   fields.TeacherID,
		Status:      fields.Status,
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &course); err != nil {
			return err
		}

		return SyncTeacher(ctx, &course)
	})

	return course, err
}

// UpdateByAdmin — EditCourse: поля форми й викладач; попередній викладач лишається в
// курсі асистентом (SyncCourseTeacher). Курс блокується першим, як скрізь.
func UpdateByAdmin(ctx context.Context, courseID int64, fields AdminFields) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		course, err := model.Query[models.Course]().WhereEq("id", courseID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}

		if err := model.Update(ctx, &course, db.Values{
			"title":       fields.Title,
			"subject":     fields.Subject,
			"grade_level": fields.GradeLevel,
			"description": fields.Description,
			"teacher_id":  fields.TeacherID,
			"status":      fields.Status,
		}); err != nil {
			return err
		}

		return SyncTeacher(ctx, &course)
	})
}
