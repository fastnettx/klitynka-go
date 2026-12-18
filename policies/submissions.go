package policies

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"

	"app/models"
)

// Здачі — як SubmissionPolicy у PHP. Свою здачу заповнює лише сам учень, і лише
// поки вчиться в курсі. Бачать її ще привʼязані батьки — лише для перегляду
// (рішення замовника, розділ 11). Чужих здач учень не бачить ніколи. Відмова —
// завжди 403. Перевірку персоналом (review) додає G6.

// ViewSubmission — екран здачі: сам учень або його батьки, поки учень вчиться в курсі.
func ViewSubmission(submission *models.Submission) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		own, err := isOwnSubmission(ctx, user, submission)
		if err != nil || own {
			return err
		}

		parent, err := isParentsView(ctx, user, submission)
		if err != nil {
			return err
		}

		return auth.Allow(parent)
	}
}

// WorkSubmission — зберегти відповідь, фото, здати. Що саме дозволено зараз
// (дедлайн, закрите завдання), вирішують дії.
func WorkSubmission(submission *models.Submission) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		own, err := isOwnSubmission(ctx, user, submission)
		if err != nil {
			return err
		}

		return auth.Allow(own)
	}
}

// IsOwnSubmission — для props: здача користувача, і він досі учень курсу.
func IsOwnSubmission(ctx context.Context, user *models.User, submission *models.Submission) (bool, error) {
	return isOwnSubmission(ctx, user, submission)
}

func isOwnSubmission(ctx context.Context, user *models.User, submission *models.Submission) (bool, error) {
	if user == nil || submission.StudentID != user.ID {
		return false, nil
	}

	return isStudentOfAssignmentCourse(ctx, user.ID, submission.AssignmentID)
}

// isParentsView — батьки бачать те саме, що й дитина: здачі курсів, де вона досі
// вчиться. Звʼязки батьків з дітьми (ParentLink, `User::isParentOf`) зʼявляться в
// G7; до того батьківської гілки немає.
func isParentsView(context.Context, *models.User, *models.Submission) (bool, error) {
	return false, nil
}

// isStudentOfAssignmentCourse — `$assignment->course->roleOf($user) === Student`;
// стан курсу (архів) тут не важить.
func isStudentOfAssignmentCourse(ctx context.Context, userID, assignmentID int64) (bool, error) {
	return db.Table("enrollments").
		WhereEq("user_id", userID).
		WhereEq("role", models.EnrollmentStudent).
		WhereIn("course_id", db.Table("assignments").Select("course_id").WhereEq("id", assignmentID)).
		Exists(ctx)
}
