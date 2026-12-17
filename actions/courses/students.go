package courses

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/input"
	"app/models"
)

// MoveStudent переводить учня в активну групу курсу або в індивідуальні (groupID == nil).
// Блокування: цільова група → запис учня, як в архівуванні групи.
func MoveStudent(ctx context.Context, course *models.Course, userID int64, groupID *int64) (*models.StudyGroup, error) {
	var group *models.StudyGroup

	err := db.Transaction(ctx, func(ctx context.Context) error {
		if groupID != nil {
			target, err := model.Query[models.StudyGroup]().
				WhereEq("id", *groupID).
				WhereEq("course_id", course.ID).
				LockForUpdate().
				First(ctx)
			if db.IsNotFound(err) || err == nil && target.IsArchived {
				return input.Invalid("study_group_id", "Choose an active group of this course.")
			}
			if err != nil {
				return err
			}
			group = &target
		}

		enrollment, err := model.Query[models.Enrollment]().
			WhereEq("course_id", course.ID).
			WhereEq("user_id", userID).
			WhereEq("role", models.EnrollmentStudent).
			LockForUpdate().
			First(ctx)
		if err != nil {
			return err
		}

		changed := !sameGroup(enrollment.StudyGroupID, groupID)
		if err := model.Update(ctx, &enrollment, db.Values{"study_group_id": groupID}); err != nil {
			return err
		}
		if changed {
			return grantOpenAssignments(ctx, &enrollment)
		}

		return nil
	})

	return group, err
}

func sameGroup(a, b *int64) bool {
	return a == nil && b == nil || a != nil && b != nil && *a == *b
}

// AddNote — нотатка викладача про учня курсу.
func AddNote(ctx context.Context, course *models.Course, studentID, authorID int64, body string) (models.StudentNote, error) {
	note := models.StudentNote{AuthorID: &authorID, Body: body}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		enrollment, err := studentEnrollment(ctx, course.ID, studentID)
		if err != nil {
			return err
		}
		note.EnrollmentID = enrollment.ID

		return model.Create(ctx, &note)
	})

	return note, err
}

// DeleteNote видаляє нотатку (право перевіряє політика).
func DeleteNote(ctx context.Context, note *models.StudentNote) error {
	return model.Delete(ctx, note)
}

// studentEnrollment — запис учня в курсі; не учень (асистент, чужий) — 404.
func studentEnrollment(ctx context.Context, courseID, userID int64) (models.Enrollment, error) {
	return model.Query[models.Enrollment]().
		WhereEq("course_id", courseID).
		WhereEq("user_id", userID).
		WhereEq("role", models.EnrollmentStudent).
		First(ctx)
}
