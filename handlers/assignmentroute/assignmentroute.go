// Package assignmentroute — спільний крок обробників завдань: завдання з {assignment}
// (немає — 404), потім право (немає — 403), і лише тоді валідація.
package assignmentroute

import (
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

// Assignment — завдання з {assignment}, якщо право дозволяє, і права глядача в його курсі.
func Assignment(r *web.Request, ability func(*models.Assignment) auth.Ability[models.User]) (models.Assignment, *policies.CourseViewer, error) {
	assignment, err := model.FromRoute[models.Assignment](r, "assignment")
	if err != nil {
		return assignment, nil, err
	}
	if err := auth.Authorize(r, ability(&assignment)); err != nil {
		return assignment, nil, err
	}

	viewer, err := policies.LoadCourseViewer(r, assignment.CourseID, models.CurrentUser(r).ID)

	return assignment, viewer, err
}

// Path — адреса редактора завдання.
func Path(courseID, assignmentID int64) string {
	return fmt.Sprintf("/courses/%d/assignments/%d", courseID, assignmentID)
}

// PublishPath — редактор, який одразу відкриє підтвердження видачі: спершу зберегти,
// потім підтвердити (як state.publish у PHP-версії).
func PublishPath(courseID, assignmentID int64) string {
	return Path(courseID, assignmentID) + "?publish=1"
}
