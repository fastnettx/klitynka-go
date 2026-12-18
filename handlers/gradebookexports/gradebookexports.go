// Package gradebookexports — журнал курсу файлом CSV.
package gradebookexports

import (
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/actions/gradebook"
	"app/handlers/gradebooks"
)

// Show — CSV з тими самими рядками й колонками, що й журнал за тим самим фільтром.
// Звичайне посилання, не Inertia.
func Show(r *web.Request) *web.Response {
	course, _, book, _, err := gradebooks.Read(r)
	if err != nil {
		return web.Fail(err)
	}

	name := gradebook.ExportName(&course, date.Now(r).Format("2006-01-02"))

	return web.Attachment(name, strings.NewReader(book.CSV())).
		WithHeader("Content-Type", "text/csv; charset=UTF-8")
}
