package submissions

import (
	"context"
	"encoding/json"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/answercheck"
	"app/models"
)

// SaveAnswer — SaveAnswerService. Чернетка відповіді: зберігається при кожній
// зміні (автозбереження). Перша збережена відповідь (навіть порожня) переводить
// здачу з «призначено» в «в роботі». value — сирий JSON із запиту.
func SaveAnswer(ctx context.Context, submissionID int64, problem *models.Problem, value json.RawMessage) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		submission, err := lock(ctx, submissionID)
		if err != nil {
			return err
		}
		if err := assertOpen(ctx, &submission); err != nil {
			return err
		}
		if err := assertProblemInAssignment(ctx, &submission, problem.ID); err != nil {
			return err
		}

		normalized, err := answercheck.NormalizeAnswerValue(problem.AnswerType, problem.AnswerSpec.V, value)
		if err != nil {
			return err
		}

		// Під замком здачі другої вставки тієї самої відповіді не буде.
		answer, err := findAnswer(ctx, submission.ID, problem.ID)
		if err != nil {
			return err
		}
		if answer == nil {
			created := models.Answer{SubmissionID: submission.ID, ProblemID: problem.ID, Value: jsonValue(normalized)}
			if err := model.Create(ctx, &created); err != nil {
				return err
			}
		} else if err := model.Update(ctx, answer, db.Values{"value": columnValue(normalized)}); err != nil {
			return err
		}

		return startWork(ctx, &submission)
	})
}

// startWork — «призначено» → «в роботі».
func startWork(ctx context.Context, submission *models.Submission) error {
	if submission.Status != models.SubmissionAssigned {
		return nil
	}

	return model.Update(ctx, submission, db.Values{"status": models.SubmissionInProgress})
}

// findAnswer — відповідь здачі на задачу або nil.
func findAnswer(ctx context.Context, submissionID, problemID int64) (*models.Answer, error) {
	answer, err := model.Query[models.Answer]().
		WhereEq("submission_id", submissionID).
		WhereEq("problem_id", problemID).
		First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &answer, nil
}

// jsonValue — значення для колонки answers.value: nil — SQL NULL.
func jsonValue(value json.RawMessage) *db.JSON[json.RawMessage] {
	if value == nil {
		return nil
	}

	return &db.JSON[json.RawMessage]{V: value}
}

func columnValue(value json.RawMessage) any {
	if value == nil {
		return nil
	}

	return db.JSON[json.RawMessage]{V: value}
}

// storedValue — збережене значення відповіді (nil — немає).
func storedValue(answer *models.Answer) json.RawMessage {
	if answer == nil || answer.Value == nil {
		return nil
	}

	return answer.Value.V
}
