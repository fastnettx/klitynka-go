// Package groups — групи всіх курсів в адмінці, лише перегляд (StudyGroupResource).
package groups

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/admin"
	"app/handlers/admin/panel"
)

const perPage = 20

// Index — пошук за назвою групи й курсу, фільтри «в архіві» й курс, за назвою.
func Index(r *web.Request) *web.Response {
	viewer := panel.Viewer(r)
	if err := panel.Authorize(r, viewer.CanViewGroups()); err != nil {
		return web.Fail(err)
	}

	sort := panel.ParseSort(r, admin.GroupSortColumns, panel.Sort{Column: "name", Direction: "asc"})
	search := panel.Search(r)
	filter := admin.GroupFilter{Archived: panel.Ternary(r, "archived"), CourseID: panel.ID(r, "course")}

	page, err := admin.Groups(r, admin.List{Search: search, Column: sort.Column, Desc: sort.Desc()}, filter, r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}
	courses, err := admin.CourseOptions(r)
	if err != nil {
		return web.Fail(err)
	}

	return panel.Render(r, "Admin/Groups/Index", inertia.Props{
		"items": page.WithQueryString(),
		"filters": inertia.Props{
			"search":   panel.Nullable(search),
			"archived": filter.Archived,
			"course":   filter.CourseID,
		},
		"sort":    sort,
		"courses": courses,
	}, nil)
}
