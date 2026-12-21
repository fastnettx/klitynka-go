// Package leaderboards — рейтинг курсу за зірками головоломок.
package leaderboards

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/access"
	"app/actions/puzzles"
	"app/handlers/courseroute"
	"app/models"
	"app/policies"
)

// Show — учні курсу за зірками; бачать учасники курсу. Викладач курсу бачить ще й
// бонусні заняття своїх учнів і відмічає проведені.
func Show(r *web.Request) *web.Response {
	course, viewer, err := courseroute.CourseFor(r, (*policies.CourseViewer).CanView)
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)

	rows, err := puzzles.Leaderboard(r, course.ID)
	if err != nil {
		return web.Fail(err)
	}
	courses, err := puzzles.CoursesOf(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	canManage, err := access.Can(r, user.ID, access.BonusLessonsManage)
	if err != nil {
		return web.Fail(err)
	}
	canRedeem := canManage || viewer.Role() == models.EnrollmentTeacher

	// Вимкнений розділ ховає рейтинг від учнів. Той, хто відмічає заняття проведеними,
	// сторінку бачить: інакше вже зароблене заняття не було б де закрити.
	enabled, err := puzzles.Enabled(r)
	if err != nil {
		return web.Fail(err)
	}
	if !enabled && !canRedeem {
		return web.Fail(&web.Error{Status: http.StatusNotFound})
	}

	// Учневі списку занять немає навіть порожнього: там імена й пошта однокласників.
	var lessons any
	if canRedeem {
		if lessons, err = puzzles.CourseBonusLessons(r, course.ID); err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Puzzles/Leaderboard", inertia.Props{
		"course":        puzzles.CourseRef{ID: course.ID, Title: course.Title},
		"courses":       courses,
		"rows":          rows,
		"me":            user.ID,
		"bonus_lessons": lessons,
		"can":           map[string]bool{"redeem": canRedeem},
	})
}
