package submissions

import (
	"context"

	"go.laravel.com/db"

	"app/input"
	"app/models"
)

// Причини з ReviewRules і відмови сервісів перевірки — англійською, як і в інших
// порушеннях правил (фронтенд перекладає). Тексти — дослівно з PHP.
const (
	reviewCourseArchived   = "The course is archived. Its work can no longer be reviewed."
	notHandedIn            = "Only handed-in work can be reviewed."
	studentLeftCourse      = "The student is no longer in the course."
	returnAssignmentClosed = "The assignment is closed. The work cannot be returned."
	noAttemptsLeft         = "No attempts left. The work cannot be returned."
	needsTeacherPoints     = "Give points for every problem that needs review."
	problemNotInAssignment = "The problem is not in this assignment."
	pointsAboveProblem     = "Points cannot exceed the points for the problem."
	commentsClosed         = "The course is archived. Comments are closed."
)

// GradeBlockReason — ReviewRules::gradeBlockReason: оцінити можна здану чи оцінену
// роботу учня, який досі в курсі (вибулий учень оцінки й коментаря вже не побачить),
// в активному курсі. "" — можна. Здача — з Assignment і Assignment.Course.
func GradeBlockReason(ctx context.Context, submission *models.Submission) (string, error) {
	switch {
	case submission.Assignment.Course.Status != models.CourseActive:
		return reviewCourseArchived, nil
	case !isHandedIn(submission):
		return notHandedIn, nil
	}

	left, err := studentLeft(ctx, submission)
	if err != nil || !left {
		return "", err
	}

	return studentLeftCourse, nil
}

// ReturnBlockReason — ReviewRules::returnBlockReason: повернути можна, поки завдання
// відкрите й спроб менше за ліміт (рішення замовника, розділ 8). Якщо учень уже бачив
// правильні відповіді, повернути теж можна — екран лише попереджає (answers_seen).
func ReturnBlockReason(ctx context.Context, submission *models.Submission) (string, error) {
	reason, err := GradeBlockReason(ctx, submission)
	if err != nil || reason != "" {
		return reason, err
	}

	assignment := submission.Assignment
	switch {
	case assignment.Status != models.AssignmentPublished:
		return returnAssignmentClosed, nil
	case submission.Attempt >= assignment.AttemptsLimit:
		return noAttemptsLeft, nil
	}

	return "", nil
}

// assertReviewAllowed — AssertReviewAllowedService: причина → помилка під `submission`.
func assertReviewAllowed(reason string, err error) error {
	if err != nil {
		return err
	}
	if reason != "" {
		return input.Invalid("submission", reason)
	}

	return nil
}

// studentLeft — учня вже немає серед учнів курсу.
func studentLeft(ctx context.Context, submission *models.Submission) (bool, error) {
	enrolled, err := db.Table("enrollments").
		WhereEq("course_id", submission.Assignment.CourseID).
		WhereEq("user_id", submission.StudentID).
		WhereEq("role", models.EnrollmentStudent).
		Exists(ctx)

	return !enrolled, err
}

// isHandedIn — робота вже в учителя: здана чи оцінена, і її можна перевіряти.
func isHandedIn(submission *models.Submission) bool {
	return submission.Status == models.SubmissionSubmitted || submission.Status == models.SubmissionGraded
}
