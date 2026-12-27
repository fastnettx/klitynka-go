// Package nmtimports — імпорт тесту НМТ із файла.
package nmtimports

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/nmt"
	"app/handlers/admin/nmttests"
	"app/handlers/admin/panel"
	"app/models"
)

type Form struct {
	File *web.Upload `json:"file"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.File,
		rule.Bail,
		rule.Required,
		rule.Mimes("zip").Message("The file is damaged or is not a test exported from Klitynka."),
		rule.Max(nmt.MaxArchive>>10).Message("The file must be at most 12 MB."),
	))
}

// Store створює неопублікований тест і відкриває його.
func Store(r *web.Request) *web.Response {
	if err := panel.Authorize(r, panel.Viewer(r).CanManageNmt()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	imported, err := nmt.Import(r, models.CurrentUser(r).ID, form.File)
	if err != nil {
		return web.Fail(err)
	}

	message := fmt.Sprintf("Тест імпортовано. Нових задач: %d, уже були в банку: %d.", imported.Created, imported.Reused)
	if imported.ScaleAdded {
		message += " Шкалу року теж додано."
	}
	inertia.Flash(r, "toast", message)

	return web.Redirect(nmttests.EditPath(imported.TestID))
}
