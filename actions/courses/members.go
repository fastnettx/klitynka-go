package courses

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/access"
	"app/input"
	"app/models"
)

const alreadyMember = "This person is already a member of the course."

// AddAssistant додає асистента за поштою. Учні приходять лише за кодом, тож через
// персонал курсу учня не додати; асистентом стає тільки підтверджений викладач.
func AddAssistant(ctx context.Context, course *models.Course, email string) (models.User, error) {
	user, err := model.Query[models.User]().WhereEq("email", email).First(ctx)
	if db.IsNotFound(err) {
		return user, input.Invalid("email", "Nobody with this email is registered yet.")
	}
	if err != nil {
		return user, err
	}

	teacher, err := access.HasRole(ctx, user.ID, access.Teacher)
	if err != nil {
		return user, err
	}
	if !teacher {
		return user, input.Invalid("email", "Only a confirmed teacher account can be an assistant.")
	}

	member, err := model.Query[models.Enrollment]().
		WhereEq("course_id", course.ID).
		WhereEq("user_id", user.ID).
		Exists(ctx)
	if err != nil {
		return user, err
	}
	if member {
		return user, input.Invalid("email", alreadyMember)
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		return model.Create(ctx, &models.Enrollment{
			CourseID: course.ID,
			UserID:   user.ID,
			Role:     models.EnrollmentAssistant,
			JoinedAt: date.Now(ctx),
		})
	})
	if db.IsUniqueViolation(err) {
		return user, input.Invalid("email", alreadyMember)
	}

	return user, err
}

const teacherIsFixed = "The course teacher cannot be changed or removed here."

// editableMember блокує запис учасника; викладача курсу тут не змінити.
func editableMember(ctx context.Context, courseID, userID int64, field string) (models.Enrollment, error) {
	enrollment, err := model.Query[models.Enrollment]().
		WhereEq("course_id", courseID).
		WhereEq("user_id", userID).
		LockForUpdate().
		First(ctx)
	if err != nil {
		return enrollment, err
	}
	if enrollment.Role == models.EnrollmentTeacher {
		return enrollment, input.Invalid(field, teacherIsFixed)
	}

	return enrollment, nil
}

// LimitAssistant обмежує асистента групами курсу; порожній список знімає обмеження.
// Архівні групи курсу теж можна обрати.
func LimitAssistant(ctx context.Context, course *models.Course, userID int64, groupIDs []int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		enrollment, err := editableMember(ctx, course.ID, userID, "study_group_ids")
		if err != nil {
			return err
		}
		if enrollment.Role != models.EnrollmentAssistant {
			return input.Invalid("study_group_ids", "Only an assistant can be limited to groups.")
		}

		if len(groupIDs) > 0 {
			found, err := model.Query[models.StudyGroup]().
				WhereEq("course_id", course.ID).
				WhereIn("id", groupIDs).
				Count(ctx)
			if err != nil {
				return err
			}
			if int(found) != len(groupIDs) {
				return input.Invalid("study_group_ids", "Choose groups of this course.")
			}
		}

		_, err = model.Sync(ctx, &enrollment, "assistant_groups", groupIDs)

		return err
	})
}

// RemoveMember вилучає асистента або учня. Нотатки про учня зникають разом із записом,
// його здачі лишаються: вони привʼязані до користувача, а не до запису в курсі.
func RemoveMember(ctx context.Context, course *models.Course, userID int64) (models.Enrollment, error) {
	var removed models.Enrollment

	err := db.Transaction(ctx, func(ctx context.Context) error {
		enrollment, err := editableMember(ctx, course.ID, userID, "member")
		if err != nil {
			return err
		}
		removed = enrollment

		return model.Delete(ctx, &enrollment)
	})

	return removed, err
}
