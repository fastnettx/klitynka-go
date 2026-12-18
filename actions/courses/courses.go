package courses

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/attachments"
	"app/input"
	"app/models"
)

// Fields — поля курсу з форми створення й зміни.
type Fields struct {
	Title       string
	Subject     models.Subject
	GradeLevel  *int16
	Description *string
	Color       *string
}

// Create — новий курс; автор стає його викладачем.
func Create(ctx context.Context, teacherID int64, fields Fields) (models.Course, error) {
	course := models.Course{
		Title:       fields.Title,
		Subject:     fields.Subject,
		GradeLevel:  fields.GradeLevel,
		Description: fields.Description,
		Color:       fields.Color,
		TeacherID:   teacherID,
		Status:      models.CourseActive,
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &course); err != nil {
			return err
		}

		return SyncTeacher(ctx, &course)
	})

	return course, err
}

// Update замінює поля курсу повністю: незаповнений опис, клас чи колір стають порожніми.
func Update(ctx context.Context, course *models.Course, fields Fields) error {
	return model.Update(ctx, course, db.Values{
		"title":       fields.Title,
		"subject":     fields.Subject,
		"grade_level": fields.GradeLevel,
		"description": fields.Description,
		"color":       fields.Color,
	})
}

// SetStatus переносить курс в архів або повертає з нього.
func SetStatus(ctx context.Context, course *models.Course, status models.CourseStatus) error {
	return model.Update(ctx, course, db.Values{"status": status})
}

// Delete видаляє курс разом з усім, що в ньому (каскад у базі). Лише з архіву, щоб
// не стерти живий курс одним кліком.
func Delete(ctx context.Context, course *models.Course) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		fresh, err := model.Query[models.Course]().WhereEq("id", course.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if fresh.Status != models.CourseArchived {
			return input.Invalid("status", "Archive the course before deleting it.")
		}

		// Відповіді підуть каскадом у базі, а їхні фото в attachments — ні: прибираємо
		// рядки зараз, файли після коміту (як DeleteAnswerPhotosService у PHP).
		answers := db.Table("answers").Select("answers.id").
			Join("submissions", "submissions.id", "=", "answers.submission_id").
			Join("assignments", "assignments.id", "=", "submissions.assignment_id").
			WhereEq("assignments.course_id", fresh.ID)
		if err := attachments.DeleteOf(ctx, model.MorphName[models.Answer](), answers); err != nil {
			return err
		}

		return model.Delete(ctx, &fresh)
	})
}

// SyncTeacher робить course.TeacherID єдиним викладачем курсу: інші викладачі стають
// асистентами, а запис нового викладача — викладацьким (без групи й обмежень асистента).
// Викликається при створенні курсу й при передачі курсу з адмінки (G8).
func SyncTeacher(ctx context.Context, course *models.Course) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := model.Query[models.Enrollment]().
			WhereEq("course_id", course.ID).
			WhereEq("role", models.EnrollmentTeacher).
			WhereNe("user_id", course.TeacherID).
			Update(ctx, db.Values{"role": models.EnrollmentAssistant}); err != nil {
			return err
		}

		if course.GradingScaleID != nil {
			if _, err := db.Table("grading_scales").
				WhereEq("id", *course.GradingScaleID).
				WhereNotNull("owner_id").
				Update(ctx, db.Values{"owner_id": course.TeacherID}); err != nil {
				return err
			}
		}

		enrollment, err := model.Query[models.Enrollment]().
			WhereEq("course_id", course.ID).
			WhereEq("user_id", course.TeacherID).
			LockForUpdate().
			First(ctx)
		if db.IsNotFound(err) {
			return model.Create(ctx, &models.Enrollment{
				CourseID: course.ID,
				UserID:   course.TeacherID,
				Role:     models.EnrollmentTeacher,
				JoinedAt: date.Now(ctx),
			})
		}
		if err != nil {
			return err
		}
		if enrollment.Role == models.EnrollmentTeacher {
			return nil
		}

		if _, err := db.Table("assistant_groups").WhereEq("enrollment_id", enrollment.ID).Delete(ctx); err != nil {
			return err
		}

		return model.Update(ctx, &enrollment, db.Values{"role": models.EnrollmentTeacher, "study_group_id": nil})
	})
}

// lockRoster блокує склад курсу так, як його блокують видача й зміна завдань (G5):
// FOR NO KEY UPDATE не конфліктує з KEY SHARE, який уже тримає вставка запису в курс,
// тож два учні, що вступають одночасно, не заблокують один одного.
func lockRoster(ctx context.Context, courseID int64) error {
	_, err := db.Select[int64](ctx, `select id from courses where id = ? for no key update`, courseID)

	return err
}

// grantOpenAssignments видає новому чи переведеному учневі відкриті завдання курсу
// і його групи. Завдань ще немає (G5): поки що лише блокування складу курсу, щоб
// порядок блокувань був той самий, коли видача зʼявиться.
func grantOpenAssignments(ctx context.Context, enrollment *models.Enrollment) error {
	if enrollment.Role != models.EnrollmentStudent {
		return nil
	}

	return lockRoster(ctx, enrollment.CourseID)
}
