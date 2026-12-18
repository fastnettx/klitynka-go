// Package gradebooks — журнал курсу: учні × завдання.
package gradebooks

import (
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/gradebook"
	"app/handlers/courseroute"
	"app/models"
	"app/policies"
)

// Query — GradebookRequest: `?group=` — номер групи або `individual` (учні без групи).
// Як і інші фільтри в адресі, хибне значення відкидається (r.Query): показуються всі.
type Query struct {
	Group string `json:"group"`
}

func (q *Query) Rules() validation.Rules {
	return validation.For(q, rule.Field(&q.Group, rule.Regex(`^(\d+|individual)$`)))
}

// Filter — фільтр для дії; group — як у адресі або nil (усі учні).
func (q *Query) Filter() (gradebook.Filter, *string) {
	switch q.Group {
	case "":
		return gradebook.Filter{}, nil
	case "individual":
		return gradebook.Filter{Individual: true}, &q.Group
	}
	id, err := strconv.ParseInt(q.Group, 10, 64)
	if err != nil {
		return gradebook.Filter{}, nil
	}

	return gradebook.Filter{GroupID: &id}, &q.Group
}

// Read — курс з {course} з правом на журнал і журнал за фільтром з адреси.
func Read(r *web.Request) (models.Course, *policies.CourseViewer, *gradebook.Book, *string, error) {
	course, viewer, err := courseroute.CourseFor(r, (*policies.CourseViewer).CanViewGradebook)
	if err != nil {
		return course, nil, nil, nil, err
	}
	query, err := r.Query[Query]()
	if err != nil {
		return course, nil, nil, nil, err
	}
	filter, group := query.Filter()

	book, err := gradebook.Read(r, &course, viewer, filter)

	return course, viewer, book, group, err
}

// Show — журнал. Обмежений асистент бачить лише рядки своїх груп.
func Show(r *web.Request) *web.Response {
	course, viewer, book, group, err := Read(r)
	if err != nil {
		return web.Fail(err)
	}
	groups, err := gradebook.Groups(r, course.ID, viewer)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Gradebook/Show", inertia.Props{
		"course":    map[string]any{"id": course.ID, "title": course.Title, "status": course.Status},
		"gradebook": book.Props(),
		"groups":    groups,
		"filters":   map[string]any{"group": group},
		"can": map[string]bool{
			"manageGradingScale": viewer.CanManageGradingScale(),
			// Пункт «Індивідуальні» в перемикачі — тому, хто бачить учнів без групи.
			"viewIndividuals": viewer.CanViewStudents() && viewer.SeesAllGroups(),
		},
	})
}
