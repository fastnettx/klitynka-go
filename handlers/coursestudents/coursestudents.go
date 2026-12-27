// Package coursestudents — картка учня курсу.
package coursestudents

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/courses"
	"app/actions/gradebook"
	"app/actions/nmt"
	"app/handlers/courseroute"
	"app/policies"
)

// Show — картка учня. Нотатки — лише викладачу курсу, перевід — викладачу й адміністратору.
// Учень, якого глядач не бачить (чужа група асистента, не учень курсу), — 404.
func Show(r *web.Request) *web.Response {
	course, viewer, err := courseroute.CourseFor(r, (*policies.CourseViewer).CanViewStudents)
	if err != nil {
		return web.Fail(err)
	}
	user, err := courseroute.User(r)
	if err != nil {
		return web.Fail(err)
	}

	student, err := courses.Student(r, course.ID, user.ID, viewer)
	if err != nil {
		return web.Fail(err)
	}

	props := inertia.Props{
		"course":  map[string]any{"id": course.ID, "title": course.Title},
		"student": student,
		"can": map[string]bool{
			"manageStudents": viewer.CanManageStudents(),
			"manageNotes":    viewer.CanManageNotes(),
			// Сторінку бачить лише той, хто бачить учня; розмову веде запис у курсі,
			// а не адміністратор.
			"message": viewer.CanMessageStudents(),
		},
	}
	if viewer.CanManageStudents() {
		groups, err := courses.ActiveGroups(r, course.ID)
		if err != nil {
			return web.Fail(err)
		}
		props["groups"] = groups
	}
	if viewer.CanManageNotes() {
		notes, err := courses.Notes(r, student.ID, viewer.UserID)
		if err != nil {
			return web.Fail(err)
		}
		props["notes"] = notes
	}

	// Прогрес — тим, хто бачить групу учня (CoursePolicy::viewProgress); клітинки
	// ведуть на екран перевірки здачі.
	canProgress, err := policies.CanViewProgress(r, viewer, course.ID, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if canProgress {
		progress, err := gradebook.StudentProgress(r, &course, &user)
		if err != nil {
			return web.Fail(err)
		}
		props["progress"] = progress

		// Спроби НМТ видно за тим самим правилом, що й прогрес.
		attempts, err := nmt.RecentOf(r, user.ID)
		if err != nil {
			return web.Fail(err)
		}
		props["nmt"] = attempts
	}

	return inertia.Render("Courses/Student", props)
}
