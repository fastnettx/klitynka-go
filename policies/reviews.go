package policies

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Перевірка робіт — CoursePolicy::review і SubmissionPolicy::review/comment/viewComments
// у PHP. Перевіряє персонал курсу: викладач, асистенти (обмежений групами — лише
// учнів своїх груп) та адміністратор. Що дозволено зараз (здана робота, ліміт
// спроб, архів), вирішують дії. Відмова — завжди 403.

// CanReview — черга перевірки курсу: персонал курсу. Обмеженого асистента далі
// звужує сама черга (лише учні його груп).
func (v *CourseViewer) CanReview() bool { return v.isStaff() }

// ReviewCourse — черга перевірки курсу.
func ReviewCourse(course *models.Course) auth.Ability[models.User] {
	return Course(course.ID, (*CourseViewer).CanReview)
}

// ReviewSubmission — переглянути, оцінити й повернути здачу.
func ReviewSubmission(submission *models.Submission) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		allowed, err := CanReviewSubmission(ctx, user, submission)
		if err != nil {
			return err
		}

		return auth.Allow(allowed)
	}
}

// CommentSubmission — розмова про здачу: сам учень і той, хто її перевіряє.
func CommentSubmission(submission *models.Submission) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		allowed, err := canComment(ctx, user, submission)
		if err != nil {
			return err
		}

		return auth.Allow(allowed)
	}
}

// ViewSubmissionComments — читати розмову можуть ще й батьки учня (G7); писати — ні.
func ViewSubmissionComments(submission *models.Submission) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		allowed, err := CanViewSubmissionComments(ctx, user, submission)
		if err != nil {
			return err
		}

		return auth.Allow(allowed)
	}
}

// CanViewSubmissionComments — для props: учень, той, хто перевіряє, або батьки.
func CanViewSubmissionComments(ctx context.Context, user *models.User, submission *models.Submission) (bool, error) {
	allowed, err := canComment(ctx, user, submission)
	if err != nil || allowed {
		return allowed, err
	}

	return isParentsView(ctx, user, submission)
}

func canComment(ctx context.Context, user *models.User, submission *models.Submission) (bool, error) {
	own, err := isOwnSubmission(ctx, user, submission)
	if err != nil || own {
		return own, err
	}

	return CanReviewSubmission(ctx, user, submission)
}

// CanReviewSubmission — персонал курсу здачі; асистент, обмежений групами, — лише
// якщо учень досі в курсі й у його групі (індивідуальних він не бачить).
func CanReviewSubmission(ctx context.Context, user *models.User, submission *models.Submission) (bool, error) {
	if user == nil {
		return false, nil
	}
	courseID, err := db.Table("assignments").WhereEq("id", submission.AssignmentID).Value[int64](ctx, "course_id")
	if err != nil {
		return false, err
	}
	viewer, err := LoadCourseViewer(ctx, courseID, user.ID)
	if err != nil {
		return false, err
	}
	if !viewer.CanReview() {
		return false, nil
	}
	if viewer.SeesAllGroups() {
		return true, nil
	}

	enrollment, err := model.Query[models.Enrollment]().
		WhereEq("course_id", courseID).
		WhereEq("user_id", submission.StudentID).
		WhereEq("role", models.EnrollmentStudent).
		First(ctx)
	if db.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	return viewer.SeesStudentIn(enrollment.StudyGroupID), nil
}
