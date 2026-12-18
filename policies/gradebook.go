package policies

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Журнал, прогрес і шкала курсу — як CoursePolicy::viewGradebook, viewProgress і
// manageGradingScale у PHP. Журнал бачить персонал курсу (обмежений асистент — лише
// свої групи, це фільтрує дія), шкалу змінює викладач курсу чи адміністратор.

// CanViewGradebook — викладач, будь-який асистент, адміністратор.
func (v *CourseViewer) CanViewGradebook() bool { return v.isStaff() }

// CanManageGradingScale — викладач курсу або адміністратор, не асистент.
func (v *CourseViewer) CanManageGradingScale() bool { return v.actsAsTeacher() }

func ViewGradebook(course *models.Course) auth.Ability[models.User] {
	return Course(course.ID, (*CourseViewer).CanViewGradebook)
}

func ManageGradingScale(course *models.Course) auth.Ability[models.User] {
	return Course(course.ID, (*CourseViewer).CanManageGradingScale)
}

// CanViewProgress — прогрес учня в курсі: сам учень, його батьки або персонал, який
// бачить його групу. Той, хто не учень курсу (зокрема сам викладач), прогресу не має.
func CanViewProgress(ctx context.Context, viewer *CourseViewer, courseID, studentID int64) (bool, error) {
	enrollment, err := model.Query[models.Enrollment]().
		WhereEq("course_id", courseID).
		WhereEq("user_id", studentID).
		WhereEq("role", models.EnrollmentStudent).
		First(ctx)
	if db.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	if viewer.UserID == studentID {
		return true, nil
	}
	parent, err := IsParentOf(ctx, viewer.UserID, studentID)
	if err != nil || parent {
		return parent, err
	}

	return viewer.SeesStudentIn(enrollment.StudyGroupID), nil
}

// ViewProgress — правило для auth.Authorize.
func ViewProgress(courseID, studentID int64) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		viewer, err := LoadCourseViewer(ctx, courseID, user.ID)
		if err != nil {
			return err
		}
		can, err := CanViewProgress(ctx, viewer, courseID, studentID)
		if err != nil {
			return err
		}

		return auth.Allow(can)
	}
}
