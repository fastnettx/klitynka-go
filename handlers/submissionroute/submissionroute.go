// Package submissionroute — спільний крок обробників здачі: здача з {submission}
// (немає — 404), задача з {problem} (немає — 404), потім право (немає — 403), і
// лише тоді валідація — той самий порядок, що й у PHP (прив'язка моделей → can: →
// FormRequest).
package submissionroute

import (
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Submission — здача з {submission}, якщо право дозволяє.
func Submission(r *web.Request, ability func(*models.Submission) auth.Ability[models.User]) (models.Submission, error) {
	submission, err := model.FromRoute[models.Submission](r, "submission")
	if err != nil {
		return submission, err
	}

	return submission, auth.Authorize(r, ability(&submission))
}

// WithProblem — здача з {submission} і будь-яка задача з {problem}: чи вона в цьому
// завданні, перевіряє дія (404).
func WithProblem(r *web.Request, ability func(*models.Submission) auth.Ability[models.User]) (models.Submission, models.Problem, error) {
	submission, err := model.FromRoute[models.Submission](r, "submission")
	if err != nil {
		return submission, models.Problem{}, err
	}
	problem, err := model.FromRoute[models.Problem](r, "problem")
	if err != nil {
		return submission, problem, err
	}

	return submission, problem, auth.Authorize(r, ability(&submission))
}

// Path — адреса екрана здачі.
func Path(submissionID int64) string {
	return "/submissions/" + strconv.FormatInt(submissionID, 10)
}
