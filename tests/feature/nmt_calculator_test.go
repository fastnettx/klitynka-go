package feature_test

import (
	"strings"
	"testing"

	"app/access"
)

// Калькулятор конкурсного бала (G14, етап Г), посилання на розділ і карта сайту.

const coefficientRow = "E7; Математика; 0,3; 0,5; 0,2; 0,3; 0,2; 0,4; 0,3; 0,2; 0,2; -; +"

func coefficients(overrides values) values {
	form := values{"year": 2026, "source": "Наказ № 373", "support_factor": 1.02, "rows": coefficientRow}
	for key, value := range overrides {
		form[key] = value
	}

	return form
}

func TestCalculatorUsesTheLatestCoefficients(t *testing.T) {
	w := newNmtTaking(t)
	guest := w.guest()

	// Без коефіцієнтів сторінки й посилання немає.
	guest.Get("/nmt/calculator").AssertNotFound()
	guest.Get("/nmt").AssertOK().AssertProp("calculator", false).AssertProp("nmt_enabled", true)

	post(w.http, "/admin/nmt/coefficients", coefficients(values{"year": 2025, "source": "Старий"})).AssertValid()
	post(w.http, "/admin/nmt/coefficients", coefficients(nil)).AssertValid()
	guest.Get("/nmt").AssertProp("calculator", true)
	guest.Get("/nmt/calculator").AssertOK().AssertInertia("Nmt/Calculator").
		AssertProp("year", 2026).AssertProp("source", "Наказ № 373").AssertProp("support_factor", 1.02).
		AssertPropCount("specialties", 1).AssertProp("specialties.0.math", 0.5).
		AssertProp("specialties.0.electives.physics", 0.4).AssertProp("specialties.0.supported", true)

	// Той самий рік — заміна, а не другий набір.
	post(w.http, "/admin/nmt/coefficients", coefficients(values{"rows": coefficientRow + "\n" + strings.Replace(coefficientRow, "E7", "E8", 1)})).AssertValid()
	w.client.AssertDatabaseCount("nmt_coefficients", 2)
	guest.Get("/nmt/calculator").AssertPropCount("specialties", 2)

	id := w.http.Get("/admin/nmt/coefficients").AssertInertia("Admin/Nmt/Coefficients").AssertPropCount("sets", 2).Prop[int64]("sets.0.id")
	w.http.Delete(pathf("/admin/nmt/coefficients/%d", id)).AssertValid()
	guest.Get("/nmt/calculator").AssertProp("year", 2025)
}

func TestCoefficientsAreValidatedAndOnlyForTheAdmin(t *testing.T) {
	w := newNmtWorld(t)
	for field, form := range map[string]values{
		"year": {"year": nil}, "source": {"source": ""}, "support_factor": {"support_factor": 2}, "rows": {"rows": "E7; Математика; 0,3"},
	} {
		post(w.http, "/admin/nmt/coefficients", coefficients(form)).AssertInvalid(field)
	}
	w.client.AssertDatabaseCount("nmt_coefficients", 0)

	post(w.http, "/admin/nmt/coefficients", coefficients(nil)).AssertValid()
	id := w.http.Get("/admin/nmt/coefficients").Prop[int64]("sets.0.id")
	for _, role := range []access.Role{access.Teacher, access.Student, access.Parent} {
		browser := as(w.client, userWithRole(t, w.client, role)).WithoutRedirects()
		browser.Get("/admin/nmt/coefficients").AssertForbidden()
		post(browser, "/admin/nmt/coefficients", coefficients(nil)).AssertForbidden()
		browser.Delete(pathf("/admin/nmt/coefficients/%d", id)).AssertForbidden()
	}
	w.client.NewBrowser().WithoutRedirects().Get("/admin/nmt/coefficients").AssertRedirect("/login")
	w.client.AssertDatabaseCount("nmt_coefficients", 1)
}

func TestNmtPagesInTheSitemapOnlyWhenTheSectionIsOn(t *testing.T) {
	w := newNmtTaking(t)
	hidden := w.test(values{"title": "Прихований"})
	sitemap := func() string { return w.guest().Get("/sitemap.xml").AssertOK().Body }
	exam := pathf("/nmt/tests/%d</loc>", w.exam.ID)

	body := sitemap()
	if !strings.Contains(body, "/nmt</loc>") || !strings.Contains(body, exam) {
		t.Errorf("у карті немає розділу чи тесту:\n%s", body)
	}
	if strings.Contains(body, "/nmt/calculator") || strings.Contains(body, pathf("/nmt/tests/%d</loc>", hidden.ID)) {
		t.Errorf("у карті зайве:\n%s", body)
	}
	post(w.http, "/admin/nmt/coefficients", coefficients(nil)).AssertValid()
	if !strings.Contains(sitemap(), "/nmt/calculator</loc>") {
		t.Error("у карті немає калькулятора")
	}

	put(w.http, "/admin/nmt/section", values{"enabled": false}).AssertValid()
	if strings.Contains(sitemap(), "/nmt") {
		t.Error("вимкнений розділ лишився в карті сайту")
	}
	w.guest().Get("/nmt/calculator").AssertNotFound()
	w.guest().Get("/").AssertProp("nmt_enabled", false)
}
