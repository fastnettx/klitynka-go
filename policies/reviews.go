package policies

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/access"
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
		// Відкритий курс (G17): крім персоналу, роботу перевіряє той, хто взяв її з черги.
		return holdsOpenClaim(ctx, user, submission)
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

// OpenClaimTTL — на скільки робота відкритого курсу закріплена за тим, хто її взяв.
const OpenClaimTTL = 48 * time.Hour

// CanTakeOpenReviews — спільна черга відкритих курсів: активний акаунт із правом
// open-reviews.take (його має роль викладача — тобто заявку підтвердив адміністратор),
// який сам увімкнув у профілі «Перевіряю роботи відкритих курсів».
func CanTakeOpenReviews(ctx context.Context, user *models.User) (bool, error) {
	if user == nil || !user.IsActive || !user.ReviewsOpenCourses {
		return false, nil
	}

	return access.Can(ctx, user.ID, access.OpenReviewsTake)
}

// TakeOpenReviews — політика для маршрутів черги.
func TakeOpenReviews() auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		allowed, err := CanTakeOpenReviews(ctx, user)
		if err != nil {
			return err
		}

		return auth.Allow(allowed)
	}
}

// holdsOpenClaim — робота закріплена за цим перевіряльником. Поки вона чекає
// перевірки, закріплення живе OpenClaimTTL; перевірену ним роботу він бачить і далі
// (змінити оцінку, відповісти на коментар). Хто втратив право чи вимкнув згоду —
// втрачає й доступ.
func holdsOpenClaim(ctx context.Context, user *models.User, submission *models.Submission) (bool, error) {
	if submission.ClaimedBy == nil || *submission.ClaimedBy != user.ID || submission.ClaimedAt == nil {
		return false, nil
	}
	if submission.Status == models.SubmissionSubmitted {
		if date.Now(ctx).Sub(*submission.ClaimedAt) > OpenClaimTTL {
			return false, nil
		}
	} else if submission.GradedBy == nil || *submission.GradedBy != user.ID {
		// Роботу оцінив чи повернув хтось інший (викладач курсу) — закріплення не діє.
		return false, nil
	}

	return CanTakeOpenReviews(ctx, user)
}

// IsOpenReviewer — користувач перевіряє цю здачу як узяту з черги, а не як персонал
// курсу: йому не показуємо прізвища учня, групи й черги курсу.
func IsOpenReviewer(ctx context.Context, user *models.User, courseID int64) (bool, error) {
	viewer, err := LoadCourseViewer(ctx, courseID, user.ID)
	if err != nil {
		return false, err
	}

	return !viewer.CanReview(), nil
}

// TookWorkOf — користувач брав із черги роботу цього учня в цьому курсі (і вона досі
// за ним): для розмови з учнем відкритого курсу.
func TookWorkOf(ctx context.Context, courseID, studentID int64, user *models.User) (bool, error) {
	took, err := db.Table("submissions").
		Join("assignments", "assignments.id", "=", "submissions.assignment_id").
		WhereEq("assignments.course_id", courseID).
		WhereEq("submissions.student_id", studentID).
		WhereEq("submissions.claimed_by", user.ID).
		WhereRaw(`((submissions.status = 'submitted' and submissions.claimed_at >= ?)
			or (submissions.status <> 'submitted' and submissions.graded_by = submissions.claimed_by))`,
			date.Now(ctx).Add(-OpenClaimTTL)).
		Exists(ctx)
	if err != nil || !took {
		return false, err
	}

	return CanTakeOpenReviews(ctx, user)
}
