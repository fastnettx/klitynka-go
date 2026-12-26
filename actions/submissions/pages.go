package submissions

import (
	"context"
	"encoding/json"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/attachments"
	"app/models"
)

// Props учня замість StudentSubmissionSummaryResource і StudentSubmissionResource.
// Правильних відповідей (answer_spec, solution) тут немає, доки AnswersVisible не
// дозволить: correct_answer — єдине місце, де вони можуть зʼявитися.

type CourseRef struct {
	ID      int64               `json:"id"`
	Title   string              `json:"title"`
	Subject models.Subject      `json:"subject"`
	Status  models.CourseStatus `json:"status"`
}

type TopicRef struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

type SummaryAssignment struct {
	ID            int64                   `json:"id"`
	Title         string                  `json:"title"`
	Kind          models.AssignmentKind   `json:"kind"`
	Status        models.AssignmentStatus `json:"status"`
	DueAt         *time.Time              `json:"due_at"`
	AllowLate     bool                    `json:"allow_late"`
	ProblemsCount int                     `json:"problems_count"`
	Course        CourseRef               `json:"course"`
	Topic         *TopicRef               `json:"topic"`
}

// Summary — StudentSubmissionSummary: пункт кабінету «Сьогодні».
type Summary struct {
	ID       int64                   `json:"id"`
	Status   models.SubmissionStatus `json:"status"`
	Attempt  int16                   `json:"attempt"`
	IsLate   bool                    `json:"is_late"`
	IsMissed bool                    `json:"is_missed"`
	// Батьки дивляться ту саму здачу, але працювати в ній може лише учень.
	IsOwn       bool       `json:"is_own"`
	AcceptsWork bool       `json:"accepts_work"`
	SubmittedAt *time.Time `json:"submitted_at"`
	GradedAt    *time.Time `json:"graded_at"`
	Score       *float64   `json:"score"`
	MaxScore    *float64   `json:"max_score"`
	// Повернена без балів за розгорнуті задачі спроба відсотка й оцінки не має.
	Percent *float64 `json:"percent"`
	Grade12 *int16   `json:"grade_12"`
	// FreeReview — відкритий курс (G17): "counted" — роботу перевірить людина;
	// "skipped_limit" / "skipped_late" — задачі ручної перевірки не перевіряються.
	FreeReview *string           `json:"free_review"`
	Assignment SummaryAssignment `json:"assignment"`
}

// StudentSubmission — екран здачі: те саме, що Summary, плюс задачі й відповіді.
type StudentSubmission struct {
	Summary

	Instructions     *string                 `json:"instructions"`
	ShowAnswersAfter models.ShowAnswersAfter `json:"show_answers_after"`
	AnswersVisible   bool                    `json:"answers_visible"`
	PreviousAttempt  *PreviousAttempt        `json:"previous_attempt"`
	Problems         []ProblemProps          `json:"problems"`
}

type PreviousAttempt struct {
	ID       int64    `json:"id"`
	Attempt  int16    `json:"attempt"`
	Score    *float64 `json:"score"`
	MaxScore *float64 `json:"max_score"`
	Percent  *float64 `json:"percent"`
	Grade12  *int16   `json:"grade_12"`
}

type ProblemProps struct {
	ProblemID  int64               `json:"problem_id"`
	Position   int16               `json:"position"`
	Points     int16               `json:"points"`
	Title      *string             `json:"title"`
	Statement  string              `json:"statement"`
	AnswerType models.AnswerType   `json:"answer_type"`
	Options    *[]json.RawMessage  `json:"options"`
	Figures    []attachments.Props `json:"figures"`
	Answer     AnswerProps         `json:"answer"`
	// Що викладач сказав про цю задачу в поверненій спробі.
	Previous      *PreviousAnswer `json:"previous"`
	CorrectAnswer json.RawMessage `json:"correct_answer"`
}

type AnswerProps struct {
	Value       json.RawMessage      `json:"value"`
	Photos      []attachments.Props  `json:"photos"`
	Result      *models.AnswerResult `json:"result"`
	Points      *float64             `json:"points"`
	TeacherNote *string              `json:"teacher_note"`
}

type PreviousAnswer struct {
	Points      float64 `json:"points"`
	TeacherNote *string `json:"teacher_note"`
}

// LoadForStudent — SubmissionService::loadForStudent + StudentSubmissionResource.
// Для повторної спроби — ще й повернена попередня з балами й нотатками: учень
// бачить, що саме виправити. viewer — той, хто дивиться (учень чи батьки).
func LoadForStudent(ctx context.Context, submissionID int64, viewer *models.User) (StudentSubmission, error) {
	submission, err := model.Query[models.Submission]().
		With("assignment.course", "assignment.topic").
		WhereEq("id", submissionID).
		First(ctx)
	if err != nil {
		return StudentSubmission{}, err
	}
	assignment := submission.Assignment

	items, err := model.Query[models.AssignmentProblem]().
		With("problem").
		WhereEq("assignment_id", assignment.ID).
		OrderBy("position").
		Get(ctx)
	if err != nil {
		return StudentSubmission{}, err
	}
	problemIDs := make([]int64, len(items))
	for i, item := range items {
		problemIDs[i] = item.ProblemID
	}
	figures, err := attachments.ListOf(ctx, model.MorphName[models.Problem](), problemIDs, models.CollectionFigures)
	if err != nil {
		return StudentSubmission{}, err
	}

	answers, err := answersByProblem(ctx, submission.ID)
	if err != nil {
		return StudentSubmission{}, err
	}
	answerIDs := make([]int64, 0, len(answers))
	for _, answer := range answers {
		answerIDs = append(answerIDs, answer.ID)
	}
	photos, err := attachments.ListOf(ctx, model.MorphName[models.Answer](), answerIDs, models.CollectionPhotos)
	if err != nil {
		return StudentSubmission{}, err
	}

	var previous *models.Submission
	var previousAnswers map[int64]*models.Answer
	if isRework(&submission) {
		found, err := attempt(ctx, &submission, submission.Attempt-1)
		if err != nil {
			return StudentSubmission{}, err
		}
		if found != nil {
			previous = found
			if previousAnswers, err = answersByProblem(ctx, previous.ID); err != nil {
				return StudentSubmission{}, err
			}
		}
	}

	latest, err := latestAttempt(ctx, &submission)
	if err != nil {
		return StudentSubmission{}, err
	}

	now := date.Now(ctx)
	state := StateOf(&submission, now)
	answersVisible := state.AnswersVisible(latest)
	graded := isGraded(&submission)

	page := StudentSubmission{
		Summary:          summaryOf(&submission, len(items), viewer, now),
		Instructions:     assignment.Instructions,
		ShowAnswersAfter: assignment.ShowAnswersAfter,
		AnswersVisible:   answersVisible,
		Problems:         make([]ProblemProps, 0, len(items)),
	}
	if previous != nil {
		page.PreviousAttempt = &PreviousAttempt{
			ID: previous.ID, Attempt: previous.Attempt,
			Score: toFloat(previous.Score), MaxScore: toFloat(previous.MaxScore), Percent: toFloat(previous.Percent),
			Grade12: previous.Grade12,
		}
	}

	for _, item := range items {
		problem := item.Problem
		answer := answers[item.ProblemID]

		props := ProblemProps{
			ProblemID:  problem.ID,
			Position:   item.Position,
			Points:     item.Points,
			Title:      problem.Title,
			Statement:  problem.Statement,
			AnswerType: problem.AnswerType,
			Figures:    toProps(ctx, figures[problem.ID]),
			Answer:     AnswerProps{Value: storedValue(answer), Photos: []attachments.Props{}},
		}
		if problem.AnswerType == models.AnswerChoice || problem.AnswerType == models.AnswerMultiChoice {
			options := optionsOf(problem.AnswerSpec.V)
			props.Options = &options
		}
		if answer != nil {
			props.Answer.Photos = toProps(ctx, photos[answer.ID])
		}
		if graded {
			points := answerPoints(answer).Float64()
			props.Answer.Points = &points
			if answer != nil {
				props.Answer.Result = answer.AutoResult
				props.Answer.TeacherNote = answer.TeacherNote
			}
		}
		if previousAnswers != nil {
			before := previousAnswers[item.ProblemID]
			props.Previous = &PreviousAnswer{Points: answerPoints(before).Float64()}
			if before != nil {
				props.Previous.TeacherNote = before.TeacherNote
			}
		}
		if answersVisible {
			props.CorrectAnswer = problem.AnswerSpec.V
		}

		page.Problems = append(page.Problems, props)
	}

	return page, nil
}

// summaryOf — StudentSubmissionSummaryResource. Здача — з Assignment.Course і
// Assignment.Topic.
func summaryOf(submission *models.Submission, problemsCount int, viewer *models.User, now time.Time) Summary {
	assignment := submission.Assignment
	state := StateOf(submission, now)
	isOwn := viewer != nil && viewer.ID == submission.StudentID

	summary := Summary{
		ID:          submission.ID,
		Status:      submission.Status,
		Attempt:     submission.Attempt,
		IsLate:      submission.IsLate,
		IsMissed:    state.IsMissed(),
		IsOwn:       isOwn,
		AcceptsWork: isOwn && state.AcceptsWork(),
		SubmittedAt: submission.SubmittedAt,
		FreeReview:  submission.FreeReview,
		Assignment: SummaryAssignment{
			ID:            assignment.ID,
			Title:         assignment.Title,
			Kind:          assignment.Kind,
			Status:        assignment.Status,
			DueAt:         assignment.DueAt,
			AllowLate:     assignment.AllowLate,
			ProblemsCount: problemsCount,
			Course: CourseRef{
				ID: assignment.Course.ID, Title: assignment.Course.Title,
				Subject: assignment.Course.Subject, Status: assignment.Course.Status,
			},
		},
	}
	if assignment.Topic != nil {
		summary.Assignment.Topic = &TopicRef{ID: assignment.Topic.ID, Title: assignment.Topic.Title}
	}
	// Повернена спроба теж показує свої бали: учень бачить, за що повернули.
	if isGraded(submission) {
		summary.GradedAt = submission.GradedAt
		summary.Score = toFloat(submission.Score)
		summary.MaxScore = toFloat(submission.MaxScore)
		summary.Percent = toFloat(submission.Percent)
		summary.Grade12 = submission.Grade12
	}

	return summary
}

// attempt — спроба number того самого учня на те саме завдання або nil.
func attempt(ctx context.Context, submission *models.Submission, number int16) (*models.Submission, error) {
	found, err := model.Query[models.Submission]().
		WhereEq("assignment_id", submission.AssignmentID).
		WhereEq("student_id", submission.StudentID).
		WhereEq("attempt", number).
		First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &found, nil
}

// latestAttempt — остання спроба того самого завдання (може бути й ця сама).
func latestAttempt(ctx context.Context, submission *models.Submission) (*models.Submission, error) {
	found, err := model.Query[models.Submission]().
		WhereEq("assignment_id", submission.AssignmentID).
		WhereEq("student_id", submission.StudentID).
		OrderByDesc("attempt").
		First(ctx)
	if db.IsNotFound(err) {
		return submission, nil
	}
	if err != nil {
		return nil, err
	}

	return &found, nil
}

// optionsOf — `array_values($spec['options'] ?? [])`: лише тексти варіантів.
func optionsOf(spec json.RawMessage) []json.RawMessage {
	var fields struct {
		Options []json.RawMessage `json:"options"`
	}
	_ = json.Unmarshal(spec, &fields)
	if fields.Options == nil {
		return []json.RawMessage{}
	}

	return fields.Options
}

func toProps(ctx context.Context, files []models.Attachment) []attachments.Props {
	props := make([]attachments.Props, len(files))
	for i, file := range files {
		props[i] = attachments.ToProps(ctx, file)
	}

	return props
}

// toFloat — десяткові колонки як JSON-числа (`6`, `66.67`), а не рядки "6.00".
func toFloat(value *numeric.Decimal) *float64 {
	if value == nil {
		return nil
	}
	f := value.Float64()

	return &f
}
