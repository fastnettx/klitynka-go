// Package assignments — редактор завдання курсу: нове, відкрити, зберегти, видалити
// чернетку. Публікація й закриття — підресурси assignmentpublications і
// assignmentclosures.
package assignments

import (
	"context"
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/assignments"
	"app/handlers/assignmentroute"
	"app/handlers/courseroute"
	"app/models"
	"app/policies"
)

// bankPerPage — задач на сторінку у виборі «Задачі з банку».
const bankPerPage = 20

// Create — порожній редактор. ?topic= і ?group= підставляються, якщо вони з цього
// курсу й доступні глядачу.
func Create(r *web.Request) *web.Response {
	course, viewer, err := courseroute.CourseFor(r, (*policies.CourseViewer).CanManageAssignments)
	if err != nil {
		return web.Fail(err)
	}

	return editor(r, course, viewer, nil)
}

// Show — редактор завдання. Завдання з іншого курсу відкривається за своєю адресою.
func Show(r *web.Request) *web.Response {
	course, err := model.FromRoute[models.Course](r, "course")
	if err != nil {
		return web.Fail(err)
	}
	assignment, viewer, err := assignmentroute.Assignment(r, policies.ViewAssignment)
	if err != nil {
		return web.Fail(err)
	}
	if assignment.CourseID != course.ID {
		return web.Redirect(assignmentroute.Path(assignment.CourseID, assignment.ID))
	}

	detail, err := assignments.LoadForView(r, assignment.ID)
	if err != nil {
		return web.Fail(err)
	}

	return editor(r, course, viewer, &detail)
}

func editor(r *web.Request, course models.Course, viewer *policies.CourseViewer, assignment *assignments.Detail) *web.Response {
	topics, err := assignments.Topics(r, course.ID)
	if err != nil {
		return web.Fail(err)
	}
	groups, err := assignments.Groups(r, course.ID, viewer)
	if err != nil {
		return web.Fail(err)
	}

	// Окремих учнів (і весь курс) обирає лише той, хто бачить усіх.
	issueToAnyone := viewer.SeesAllGroups()
	// null, а не [] (json/v2 пише порожній зріз як []): фронтенд так знає, що списку немає.
	var students any
	if issueToAnyone {
		students, err = assignments.Students(r, course.ID)
		if err != nil {
			return web.Fail(err)
		}
	}

	query := r.URL.Query()
	defaults := map[string]*int64{"topic_id": nil, "group_id": nil}
	if id, err := strconv.ParseInt(query.Get("topic"), 10, 64); err == nil {
		for _, t := range topics {
			if t.ID == id {
				defaults["topic_id"] = &id
			}
		}
	}
	if id, err := strconv.ParseInt(query.Get("group"), 10, 64); err == nil {
		for _, g := range groups {
			if g.ID == id && !g.IsArchived {
				defaults["group_id"] = &id
			}
		}
	}

	userID := viewer.UserID
	bankSearch := query.Get("bank_search")
	bankPage := r.PageNamed("bank_page", bankPerPage)

	return inertia.Render("Assignments/Editor", inertia.Props{
		"course":     map[string]any{"id": course.ID, "title": course.Title},
		"assignment": assignment,
		"topics":     topics,
		"groups":     groups,
		"students":   students,
		"can": map[string]bool{
			"issueToAnyone": issueToAnyone,
			"update":        true,
			"delete":        assignment != nil,
		},
		"defaults": defaults,
		// Банк задач — лише на частковому перезавантаженні діалогу вибору.
		"bank": inertia.Optional(func(ctx context.Context) (any, error) {
			return assignments.Bank(ctx, userID, bankSearch, bankPage)
		}),
	})
}
