package feature_test

import (
	"slices"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/mailtest"

	"app/access"
	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

// Порт TeacherApplicationFilamentTest і заявок на заняття (LessonRequestResource).

func applicationPath(application models.TeacherApplication, suffix ...string) string {
	return pathf("/admin/teacher-applications/%d", application.ID) + strings.Join(suffix, "")
}

func TestListShowsPendingByDefaultAndACounter(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, access.Admin)
	pending := client.CreateMany(2, factories.TeacherApplication)
	rejected := client.Create(factories.TeacherApplication, func(a *models.TeacherApplication) {
		a.Status = models.ApplicationRejected
	})

	res := as(client, admin).Get("/admin/teacher-applications").AssertOK().
		AssertInertia("Admin/TeacherApplications/Index").
		AssertProp("filters.status", "pending")
	assertListed(t, res, pending[0].ID, pending[1].ID)
	assertNotListed(t, res, rejected.ID)
	if badge := res.Prop[any]("admin.nav.1.badge"); num(badge) != 2 {
		t.Errorf("badge = %v", badge)
	}
	row := rows(res)[0]
	if row["status_label"] != "На розгляді" || row["registered_via"] != "Пошта" || row["can_review"] != true ||
		dig(row, "subjects") == nil {
		t.Errorf("row = %v", row)
	}

	res = as(client, admin).Get("/admin/teacher-applications?status=").AssertProp("filters.status", nil)
	assertListed(t, res, pending[0].ID, rejected.ID)
	res = as(client, admin).Get("/admin/teacher-applications?status=rejected")
	assertListed(t, res, rejected.ID)
	assertNotListed(t, res, pending[0].ID)
}

func TestAdminApprovesFromTheList(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	admin := userWithRole(t, client, access.Admin)
	application := client.Create(factories.TeacherApplication)
	applicant := client.Find[models.User](application.UserID)
	if err := access.Assign(client.Context(), applicant.ID, access.Student); err != nil {
		t.Fatal(err)
	}

	post(as(client, admin).From("/admin/teacher-applications"), applicationPath(application, "/approval"), nil).
		AssertOK().AssertFlash("toast", "Заявку підтверджено")

	fresh := client.Find[models.TeacherApplication](application.ID)
	if fresh.Status != models.ApplicationApproved || fresh.ReviewedBy == nil || *fresh.ReviewedBy != admin.ID || fresh.ReviewedAt == nil {
		t.Errorf("application = %+v", fresh)
	}
	// Одна глобальна роль: учень, що став викладачем, — уже не учень.
	if roles := rolesOf(t, client, applicant); !slices.Equal(roles, []access.Role{access.Teacher}) {
		t.Errorf("roles = %v", roles)
	}
	if got := mailsTo[mails.TeacherApplicationApproved](emails, applicant); len(got) != 1 {
		t.Errorf("approved mails = %d", len(got))
	}

	// Вдруге — уже вирішена.
	post(as(client, admin).From("/admin/teacher-applications"), applicationPath(application, "/approval"), nil).
		AssertFlash("error", "Заявку вже розглянуто")
	if got := mailsTo[mails.TeacherApplicationApproved](emails, applicant); len(got) != 1 {
		t.Errorf("approved mails = %d", len(got))
	}
}

func TestAdminRejectsWithAReasonFromTheCard(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	admin := userWithRole(t, client, access.Admin)
	application := client.Create(factories.TeacherApplication)
	applicant := client.Find[models.User](application.UserID)
	card := as(client, admin).From(applicationPath(application))

	card.Get(applicationPath(application)).AssertOK().AssertInertia("Admin/TeacherApplications/Show").
		AssertProp("application.can_review", true).
		AssertProp("application.reviewer", nil).
		AssertProp("can.review", true)

	post(card, applicationPath(application, "/rejection"), values{"reason": ""}).AssertInvalid("reason")
	post(card, applicationPath(application, "/rejection"), values{"reason": strings.Repeat("я", 1001)}).AssertInvalid("reason")

	post(card, applicationPath(application, "/rejection"), values{"reason": "  Мало досвіду.  "}).
		AssertOK().AssertFlash("toast", "Заявку відхилено").
		AssertProp("application.status", "rejected").
		AssertProp("application.reject_reason", "Мало досвіду.").
		AssertProp("application.reviewer.name", admin.Name).
		AssertProp("application.can_review", false)

	fresh := client.Find[models.TeacherApplication](application.ID)
	if fresh.Status != models.ApplicationRejected || fresh.RejectReason == nil || *fresh.RejectReason != "Мало досвіду." {
		t.Errorf("application = %+v", fresh)
	}
	sent := mailsTo[mails.TeacherApplicationRejected](emails, applicant)
	if len(sent) != 1 || sent[0].Reason != "Мало досвіду." || sent[0].ReapplyFrom == "" {
		t.Errorf("rejected mails = %+v", sent)
	}
	if roles := rolesOf(t, client, applicant); len(roles) != 0 {
		t.Errorf("roles = %v", roles)
	}
}

func TestDecidedApplicationHasNoDecisionButtons(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, access.Admin)
	application := client.Create(factories.TeacherApplication, func(a *models.TeacherApplication) {
		a.Status = models.ApplicationRejected
	})

	as(client, admin).Get(applicationPath(application)).AssertOK().
		AssertProp("application.can_review", false).
		AssertProp("can.review", false)
	post(as(client, admin).From(applicationPath(application)), applicationPath(application, "/rejection"), values{"reason": "Ні"}).
		AssertFlash("error", "Заявку вже розглянуто")
}

func TestApplicationsAreClosedToNonAdmins(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	application := client.Create(factories.TeacherApplication)

	as(client, teacher).Get("/admin/teacher-applications").AssertForbidden()
	as(client, teacher).Get(applicationPath(application)).AssertForbidden()
	post(as(client, teacher).WithoutRedirects(), applicationPath(application, "/approval"), nil).AssertForbidden()
}

// Хто лише переглядає заявки, бачить чергу без кнопок рішення.
func TestApplicationViewerCannotDecide(t *testing.T) {
	client := tests.New(t)
	viewer := userWithRole(t, client, access.Parent)
	grant(t, client, access.Parent, access.TeacherApplicationsView)
	application := client.Create(factories.TeacherApplication)

	res := as(client, viewer).Get("/admin/teacher-applications").AssertOK().AssertProp("can.review", false)
	if row := rows(res)[0]; row["can_review"] != false {
		t.Errorf("row = %v", row)
	}
	post(as(client, viewer).WithoutRedirects(), applicationPath(application, "/rejection"), values{"reason": "Ні"}).AssertForbidden()
}

func TestRegisteredViaShowsHowTheApplicantSignsIn(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, access.Admin)
	both := client.Create(factories.TeacherApplication)
	client.Create(factories.SocialAccount, func(a *models.SocialAccount) { a.UserID = both.UserID })
	googleOnly := client.Create(factories.TeacherApplication)
	client.Create(factories.SocialAccount, func(a *models.SocialAccount) { a.UserID = googleOnly.UserID })
	if _, err := db.Table("users").WhereEq("id", googleOnly.UserID).Update(client.Context(), db.Values{"password": nil}); err != nil {
		t.Fatal(err)
	}

	via := map[int64]any{}
	for _, row := range rows(as(client, admin).Get("/admin/teacher-applications")) {
		via[num(row["id"])] = row["registered_via"]
	}
	if via[both.ID] != "Пошта + Google" || via[googleOnly.ID] != "Google" {
		t.Errorf("registered via = %v", via)
	}
}

func TestLessonRequestsAreListedFilteredAndCounted(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, access.Admin)
	fresh := client.Create(factories.LessonRequest, func(r *models.LessonRequest) {
		r.Name, r.Subject, r.GradeLevel = "Оксана", new(models.SubjectGeometry), new(int16(9))
	})
	closed := client.Create(factories.LessonRequest, func(r *models.LessonRequest) { r.Status = models.LessonRequestClosed })

	res := as(client, admin).Get("/admin/lesson-requests").AssertOK().AssertInertia("Admin/LessonRequests/Index").
		AssertProp("can.update", true)
	assertListed(t, res, fresh.ID, closed.ID)
	if badge := res.Prop[any]("admin.nav.0.badge"); num(badge) != 1 {
		t.Errorf("badge = %v", badge)
	}

	byID := map[int64]map[string]any{}
	for _, row := range rows(res) {
		byID[num(row["id"])] = row
	}
	if row := byID[fresh.ID]; row["status_label"] != "Нова" || row["status_color"] != "warning" ||
		dig(row, "subject", "label") != "Геометрія" || row["can_contact"] != true || row["can_close"] != true {
		t.Errorf("new row = %v", row)
	}
	if row := byID[closed.ID]; row["can_contact"] != false || row["can_close"] != false {
		t.Errorf("closed row = %v", row)
	}

	res = as(client, admin).Get("/admin/lesson-requests?status=closed")
	assertListed(t, res, closed.ID)
	assertNotListed(t, res, fresh.ID)
	res = as(client, admin).Get("/admin/lesson-requests?search=Оксана")
	assertListed(t, res, fresh.ID)
	assertNotListed(t, res, closed.ID)
}

func TestLessonRequestStatusAndDeletion(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, access.Admin)
	request := client.Create(factories.LessonRequest)
	path := pathf("/admin/lesson-requests/%d", request.ID)
	browser := as(client, admin).From("/admin/lesson-requests")

	put(browser, path+"/status", values{"status": "new"}).AssertInvalid("status")
	put(browser, path+"/status", values{"status": "contacted"}).AssertOK().AssertFlash("toast", "Статус: Звʼязалися")
	// Уже в цьому статусі — кнопки немає, прямий запит — 403.
	put(browser.WithoutRedirects(), path+"/status", values{"status": "contacted"}).AssertForbidden()
	put(browser, path+"/status", values{"status": "closed"}).AssertFlash("toast", "Статус: Закрита")
	put(browser.WithoutRedirects(), path+"/status", values{"status": "contacted"}).AssertForbidden()
	if got := client.Find[models.LessonRequest](request.ID).Status; got != models.LessonRequestClosed {
		t.Errorf("status = %s", got)
	}

	browser.Delete(path).AssertOK().AssertFlash("toast", "Видалено")
	client.AssertModelMissing(&request)
}

func TestLessonRequestViewerCannotChangeThem(t *testing.T) {
	client := tests.New(t)
	viewer := userWithRole(t, client, access.Parent)
	grant(t, client, access.Parent, access.LessonRequestsView)
	request := client.Create(factories.LessonRequest)

	as(client, viewer).Get("/admin/lesson-requests").AssertOK().AssertProp("can.update", false)
	put(as(client, viewer).WithoutRedirects(), pathf("/admin/lesson-requests/%d/status", request.ID), values{"status": "closed"}).AssertForbidden()
	as(client, viewer).WithoutRedirects().Delete(pathf("/admin/lesson-requests/%d", request.ID)).AssertForbidden()
	client.AssertModelExists(&request)
}
