package submissions

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/input"
	"app/models"
)

// Mark — ProblemMarkData: бал і нотатка викладача за одну задачу здачі.
// TeacherPoints = nil — лишити бал автоперевірки; TeacherNote = nil — без нотатки.
type Mark struct {
	ProblemID     int64
	TeacherPoints *numeric.Decimal
	TeacherNote   *string
}

// GradeByTeacher — GradeByTeacherService, «Оцінити»: бали й нотатки за задачі →
// перерахунок балів, відсотка й оцінки 1–12. Оцінену роботу можна переоцінити.
// Задачі, які автоперевірка лишила викладачу, мають отримати бал — інакше оцінка
// вийшла б випадково заниженою.
//
// Порядок замків — як скрізь у застосунку: курс (FOR SHARE) → завдання → здача →
// відповіді. Курс береться першим, бо оцінка читає шкалу курсу: зміна шкали тримає
// курс ексклюзивно, тож оцінка за старою шкалою не запишеться після перерахунку.
func GradeByTeacher(ctx context.Context, submissionID, graderID int64, marks []Mark) (models.Submission, error) {
	var submission models.Submission
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := lockCourseShared(ctx, submissionID); err != nil {
			return err
		}
		var err error
		if submission, err = lock(ctx, submissionID); err != nil {
			return err
		}
		if err := assertReviewAllowed(GradeBlockReason(ctx, &submission)); err != nil {
			return err
		}
		if err := applyMarks(ctx, &submission, marks); err != nil {
			return err
		}

		unchecked, err := db.Table("answers").
			WhereEq("submission_id", submission.ID).
			WhereEq("auto_result", models.AnswerNeedsReview).
			WhereNull("teacher_points").
			Exists(ctx)
		if err != nil {
			return err
		}
		if unchecked {
			return input.Invalid("submission", needsTeacherPoints)
		}

		if err := Grade(ctx, &submission, &graderID, models.SubmissionGraded); err != nil {
			return err
		}

		gradedID := submission.ID
		return db.AfterCommit(ctx, func(ctx context.Context) error {
			notifyGraded(ctx, gradedID)
			return nil
		})
	})

	return submission, err
}

// notifyGraded — місце сповіщення «Роботу оцінено» (SubmissionGradedNotification):
// учневі, після коміту; помилка сповіщення не відкочує оцінку.
//
// TODO(G7): дзвіночок і лист — разом із рештою сповіщень класу.
var notifyGraded = func(ctx context.Context, submissionID int64) {}

// applyMarks — ApplyTeacherMarksService: записує бали й нотатки викладача у
// відповіді. Бал — від 0 до балів задачі в завданні, зокрема частковий. Задачі,
// яких немає в marks, не чіпаються. Викликати в транзакції, із заблокованою здачею.
func applyMarks(ctx context.Context, submission *models.Submission, marks []Mark) error {
	if len(marks) == 0 {
		return nil
	}

	items, err := model.Query[models.AssignmentProblem]().WhereEq("assignment_id", submission.AssignmentID).Get(ctx)
	if err != nil {
		return err
	}
	points := make(map[int64]int16, len(items))
	for _, item := range items {
		points[item.ProblemID] = item.Points
	}
	answers, err := answersByProblem(ctx, submission.ID)
	if err != nil {
		return err
	}

	for i, mark := range marks {
		max, ok := points[mark.ProblemID]
		if !ok {
			return input.Invalid(fmt.Sprintf("problems.%d.problem_id", i), problemNotInAssignment)
		}
		if mark.TeacherPoints != nil && mark.TeacherPoints.Cmp(numeric.FromInt(int64(max))) > 0 {
			return input.Invalid(fmt.Sprintf("problems.%d.teacher_points", i), pointsAboveProblem)
		}

		answer := answers[mark.ProblemID]
		if answer == nil {
			created := models.Answer{
				SubmissionID: submission.ID, ProblemID: mark.ProblemID,
				TeacherPoints: mark.TeacherPoints, TeacherNote: mark.TeacherNote,
			}
			if err := model.Create(ctx, &created); err != nil {
				return err
			}
			answers[mark.ProblemID] = &created
			continue
		}

		values := db.Values{"teacher_points": nil, "teacher_note": nil}
		if mark.TeacherPoints != nil {
			values["teacher_points"] = *mark.TeacherPoints
		}
		if mark.TeacherNote != nil {
			values["teacher_note"] = *mark.TeacherNote
		}
		if err := model.Update(ctx, answer, values); err != nil {
			return err
		}
	}

	return nil
}
