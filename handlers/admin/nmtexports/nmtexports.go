// Package nmtexports — тест НМТ файлом для перенесення в іншу базу.
package nmtexports

import (
	"fmt"
	"io"

	"go.laravel.com/web"

	"app/actions/nmt"
	"app/handlers/admin/nmttests"
)

// Show віддає архів тесту. Архів збираємо до відповіді: помилка сховища має стати
// сторінкою помилки, а не обірваним файлом.
func Show(r *web.Request) *web.Response {
	test, err := nmttests.Find(r)
	if err != nil {
		return web.Fail(err)
	}
	archive, err := nmt.Export(r, test.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.StreamDownload(fmt.Sprintf("nmt-%d-%d.zip", test.Year, test.ID), func(w io.Writer) error {
		_, err := w.Write(archive)
		return err
	})
}
