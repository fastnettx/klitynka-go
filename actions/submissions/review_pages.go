package submissions

import (
	"cmp"
	"context"
	"encoding/json"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/attachments"
	"app/models"
)

// Props екрана перевірки замість ReviewSubmissionResource: умови, правильні
// відповіді, відповіді учня з фото, результат автоперевірки, бали й нотатки
// викладача та всі спроби. Лише для персоналу курсу (policies.ReviewSubmission).

type ReviewSubmission struct {
	ID          int64                   `json:"id"`
	Status      models.SubmissionStatus `json:"status"`
	Attempt     int16                   `json:"attempt"`
	IsLate      bool                    `json:"is_late"`
	SubmittedAt *time.Time              `json:"submitted_at"`
	GradedAt    *time.Time              `json:"graded_at"`
	Score       *float64                `json:"score"`
	MaxScore    *float64                `json:"max_score"`
	Percent     *float64                `json:"percent"`
	Grade12     *int16                  `json:"grade_12"`
	// GradeBlock і ReturnBlock — чому зараз не можна оцінити чи повернути; null — можна.
	GradeBlock  *string `json:"grade_block"`
	ReturnBlock *string `json:"return_block"`
	// AnswersSeen — учень уже бачить правильні відповіді: повернення дасть їх
	// переписати (діалог повернення попереджає).
	AnswersSeen bool                 `json:"answers_seen"`
	Student     ReviewStudent        `json:"student"`
	Assignment  ReviewAssignment     `json:"assignment"`
	Problems    []ReviewProblem      `json:"problems"`
	Attempts    []ReviewAttemptProps `json:"attempts"`
}

type ReviewAssignment struct {
	ID            int64                   `json:"id"`
	Title         string                  `json:"title"`
	Status        models.AssignmentStatus `json:"status"`
	DueAt         *time.Time              `json:"due_at"`
	AttemptsLimit int16                   `json:"attempts_limit"`
	Course        ReviewCourse            `json:"course"`
}

type ReviewCourse struct {
	ID     int64               `json:"id"`
	Title  string              `json:"title"`
	Status models.CourseStatus `json:"status"`
	// GradingScale — пороги від найвищої оцінки, для живого підсумку на екрані;
	// остаточну оцінку рахує сервер.
	GradingScale []ScaleThreshold `json:"grading_scale"`
}

type ScaleThreshold struct {
	Grade int     `json:"grade"`
	Min   float64 `json:"min"`
}

type ReviewProblem struct {
	ProblemID     int64               `json:"problem_id"`
	Position      int16               `json:"position"`
	Points        int16               `json:"points"`
	Title         *string             `json:"title"`
	Statement     string              `json:"statement"`
	Solution      *string             `json:"solution"`
	AnswerType    models.AnswerType   `json:"answer_type"`
	Options       *[]json.RawMessage  `json:"options"`
	Figures       []attachments.Props `json:"figures"`
	CorrectAnswer json.RawMessage     `json:"correct_answer"`
	Answer        ReviewAnswer        `json:"answer"`
}

type ReviewAnswer struct {
	Value         json.RawMessage      `json:"value"`
	Photos        []attachments.Props  `json:"photos"`
	AutoResult    *models.AnswerResult `json:"auto_result"`
	AutoPoints    *float64             `json:"auto_points"`
	TeacherPoints *float64             `json:"teacher_points"`
	TeacherNote   *string              `json:"teacher_note"`
	// Points — teacher_points ?? auto_points ?? 0.
	Points float64 `json:"points"`
}

// ReviewAttemptProps — спроба цього учня на це завдання, від першої.
type ReviewAttemptProps struct {
	ID          int64                   `json:"id"`
	Attempt     int16                   `json:"attempt"`
	Status      models.SubmissionStatus `json:"status"`
	SubmittedAt *time.Time              `json:"submitted_at"`
	Score       *float64                `json:"score"`
	MaxScore    *float64                `json:"max_score"`
	Grade12     *int16                  `json:"grade_12"`
}

// LoadForReview — ReviewService::loadForReview + ReviewSubmissionResource.
func LoadForReview(ctx context.Context, submissionID int64) (ReviewSubmission, error) {
	submission, err := model.Query[models.Submission]().
		With("student", "assignment.course").
		WhereEq("id", submissionID).
		First(ctx)
	if err != nil {
		return ReviewSubmission{}, err
	}
	assignment := submission.Assignment
	course := assignment.Course

	items, err := model.Query[models.AssignmentProblem]().
		With("problem").
		WhereEq("assignment_id", assignment.ID).
		OrderBy("position").
		Get(ctx)
	if err != nil {
		return ReviewSubmission{}, err
	}
	problemIDs := make([]int64, len(items))
	for i, item := range items {
		problemIDs[i] = item.ProblemID
	}
	figures, err := attachments.ListOf(ctx, model.MorphName[models.Problem](), problemIDs, models.CollectionFigures)
	if err != nil {
		return ReviewSubmission{}, err
	}
	answers, err := answersByProblem(ctx, submission.ID)
	if err != nil {
		return ReviewSubmission{}, err
	}
	answerIDs := make([]int64, 0, len(answers))
	for _, answer := range answers {
		answerIDs = append(answerIDs, answer.ID)
	}
	photos, err := attachments.ListOf(ctx, model.MorphName[models.Answer](), answerIDs, models.CollectionPhotos)
	if err != nil {
		return ReviewSubmission{}, err
	}

	groups, err := studentGroups(ctx, course.ID, []int64{submission.StudentID})
	if err != nil {
		return ReviewSubmission{}, err
	}
	scale, err := ResolveScale(ctx, course)
	if err != nil {
		return ReviewSubmission{}, err
	}
	gradeBlock, err := GradeBlockReason(ctx, &submission)
	if err != nil {
		return ReviewSubmission{}, err
	}
	returnBlock, err := ReturnBlockReason(ctx, &submission)
	if err != nil {
		return ReviewSubmission{}, err
	}
	latest, err := latestAttempt(ctx, &submission)
	if err != nil {
		return ReviewSubmission{}, err
	}
	attempts, err := model.Query[models.Submission]().
		WhereEq("assignment_id", submission.AssignmentID).
		WhereEq("student_id", submission.StudentID).
		OrderBy("attempt").
		Get(ctx)
	if err != nil {
		return ReviewSubmission{}, err
	}

	page := ReviewSubmission{
		ID:          submission.ID,
		Status:      submission.Status,
		Attempt:     submission.Attempt,
		IsLate:      submission.IsLate,
		SubmittedAt: submission.SubmittedAt,
		GradedAt:    submission.GradedAt,
		Score:       toFloat(submission.Score),
		MaxScore:    toFloat(submission.MaxScore),
		Percent:     toFloat(submission.Percent),
		Grade12:     submission.Grade12,
		GradeBlock:  orNull(gradeBlock),
		ReturnBlock: orNull(returnBlock),
		AnswersSeen: StateOf(&submission, date.Now(ctx)).AnswersVisible(latest),
		Student:     reviewStudent(submission.Student, groups),
		Assignment: ReviewAssignment{
			ID:            assignment.ID,
			Title:         assignment.Title,
			Status:        assignment.Status,
			DueAt:         assignment.DueAt,
			AttemptsLimit: assignment.AttemptsLimit,
			Course: ReviewCourse{
				ID: course.ID, Title: course.Title, Status: course.Status,
				GradingScale: thresholdsOf(scale),
			},
		},
		Problems: make([]ReviewProblem, 0, len(items)),
		Attempts: make([]ReviewAttemptProps, len(attempts)),
	}

	for _, item := range items {
		problem := item.Problem
		answer := answers[item.ProblemID]
		props := ReviewProblem{
			ProblemID:     problem.ID,
			Position:      item.Position,
			Points:        item.Points,
			Title:         problem.Title,
			Statement:     problem.Statement,
			Solution:      problem.Solution,
			AnswerType:    problem.AnswerType,
			Figures:       toProps(ctx, figures[problem.ID]),
			CorrectAnswer: problem.AnswerSpec.V,
			Answer: ReviewAnswer{
				Value:  storedValue(answer),
				Photos: []attachments.Props{},
				Points: answerPoints(answer).Float64(),
			},
		}
		if problem.AnswerType == models.AnswerChoice || problem.AnswerType == models.AnswerMultiChoice {
			options := optionsOf(problem.AnswerSpec.V)
			props.Options = &options
		}
		if answer != nil {
			props.Answer.Photos = toProps(ctx, photos[answer.ID])
			props.Answer.AutoResult = answer.AutoResult
			props.Answer.AutoPoints = toFloat(answer.AutoPoints)
			props.Answer.TeacherPoints = toFloat(answer.TeacherPoints)
			props.Answer.TeacherNote = answer.TeacherNote
		}
		page.Problems = append(page.Problems, props)
	}

	for i, attempt := range attempts {
		page.Attempts[i] = ReviewAttemptProps{
			ID: attempt.ID, Attempt: attempt.Attempt, Status: attempt.Status, SubmittedAt: attempt.SubmittedAt,
			Score: toFloat(attempt.Score), MaxScore: toFloat(attempt.MaxScore), Grade12: attempt.Grade12,
		}
	}

	return page, nil
}

// thresholdsOf — пороги шкали від найвищої оцінки.
func thresholdsOf(scale models.GradingScale) []ScaleThreshold {
	thresholds := make([]ScaleThreshold, len(scale.Thresholds.V))
	for i, threshold := range scale.Thresholds.V {
		thresholds[i] = ScaleThreshold{Grade: threshold.Grade, Min: float64(threshold.Min)}
	}
	slices.SortStableFunc(thresholds, func(a, b ScaleThreshold) int { return cmp.Compare(b.Grade, a.Grade) })

	return thresholds
}

func orNull(reason string) *string {
	if reason == "" {
		return nil
	}

	return &reason
}
