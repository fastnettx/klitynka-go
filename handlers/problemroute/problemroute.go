// Package problemroute — спільний крок обробників банку задач: задача з {problem}
// (немає — 404), потім право (немає — 403), і лише тоді валідація.
package problemroute

import (
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Problem — задача з {problem}, якщо право дозволяє.
func Problem(r *web.Request, ability func(*models.Problem) auth.Ability[models.User]) (models.Problem, error) {
	problem, err := model.FromRoute[models.Problem](r, "problem")
	if err != nil {
		return problem, err
	}

	return problem, auth.Authorize(r, ability(&problem))
}

// Path — адреса редактора задачі.
func Path(problemID int64) string {
	return "/problems/" + strconv.FormatInt(problemID, 10)
}
