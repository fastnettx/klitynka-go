// Package reviewqueues — черга перевірки курсу (сторінка Inertia). Фільтри — з
// адреси, щоб посилання на картки й «Назад» їх зберігали.
package reviewqueues

import (
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/submissions"
	"app/handlers/courseroute"
	"app/policies"
)

// Filters — ReviewQueueRequest: group — id групи або `individual` (учні без
// групи), student і assignment — id. Неправильне значення відкидається, як і
// інші фільтри GET-сторінок (у PHP-API — 422): сторінка відкривається без нього.
type Filters struct {
	Group      *string `json:"group"`
	Student    *int64  `json:"student"`
	Assignment *int64  `json:"assignment"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Group, rule.Regex(`^(\d+|individual)$`)),
	)
}

// ReadFilters читає фільтри черги з адреси.
func ReadFilters(r *web.Request) (Filters, submissions.QueueFilter, error) {
	var filters Filters
	if err := r.QueryInto(&filters); err != nil {
		return filters, submissions.QueueFilter{}, err
	}

	filter := submissions.QueueFilter{StudentID: filters.Student, AssignmentID: filters.Assignment}
	if filters.Group != nil {
		if *filters.Group == "individual" {
			filter.Individual = true
		} else if id, err := strconv.ParseInt(*filters.Group, 10, 64); err == nil {
			filter.GroupID = &id
		} else {
			filters.Group = nil
		}
	}

	return filters, filter, nil
}

// Show — черга карток (уже з фільтром) і варіанти фільтрів з усієї черги. Дошка чи
// список і ручний порядок карток — лише на клієнті.
func Show(r *web.Request) *web.Response {
	course, viewer, err := courseroute.CourseFor(r, (*policies.CourseViewer).CanReview)
	if err != nil {
		return web.Fail(err)
	}
	filters, filter, err := ReadFilters(r)
	if err != nil {
		return web.Fail(err)
	}

	all, err := submissions.Queue(r, course.ID, viewer, submissions.QueueFilter{})
	if err != nil {
		return web.Fail(err)
	}
	queue := all
	if filter != (submissions.QueueFilter{}) {
		if queue, err = submissions.Queue(r, course.ID, viewer, filter); err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Reviews/Queue", inertia.Props{
		"course":  map[string]any{"id": course.ID, "title": course.Title, "status": course.Status},
		"queue":   queue,
		"options": submissions.OptionsOf(all),
		"filters": filters,
	})
}
