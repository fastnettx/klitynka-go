package feature_test

import (
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/access"
	"app/database/factories"
	"app/models"
	"app/tests"
)

// Порт користувачів з AdminFilamentTest, UserApiTest і UserFilamentTest.

func TestAdminPanelSpeaksUkrainian(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, access.Admin)

	res := as(client, admin).Get("/admin/users").AssertOK()
	res.AssertProp("admin.nav.2.label", "Користувачі").
		AssertProp("roles.0", map[string]any{"value": "admin", "label": "Адміністратор"})
}

func TestUsersAreFilteredByRoleVerifiedEmailAndActivity(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, access.Admin)
	teacher := userWithRole(t, client, access.Teacher)
	student := userWithRole(t, client, access.Student)
	unverified := client.Create(factories.User.State(factories.Unverified))
	inactive := client.Create(factories.User)
	deactivate(t, client, inactive)
	browser := as(client, admin)

	res := browser.Get("/admin/users?role=teacher").AssertOK().AssertProp("filters.role", "teacher")
	assertListed(t, res, teacher.ID)
	assertNotListed(t, res, student.ID, unverified.ID)
	if row := rows(res)[0]; !slices.Equal(anyStrings(row["roles"]), []string{"teacher"}) || row["email_verified"] != true {
		t.Errorf("teacher row = %v", row)
	}

	res = browser.Get("/admin/users?verified=0").AssertProp("filters.verified", false)
	assertListed(t, res, unverified.ID)
	assertNotListed(t, res, teacher.ID, student.ID)

	res = browser.Get("/admin/users?active=0")
	assertListed(t, res, inactive.ID)
	assertNotListed(t, res, teacher.ID, student.ID)

	// Невідомі значення фільтрів і сортування — як без них.
	res = browser.Get("/admin/users?role=manager&verified=maybe&sort=password").
		AssertProp("filters.role", nil).
		AssertProp("sort", map[string]any{"column": "created_at", "direction": "desc"})
	assertListed(t, res, teacher.ID, student.ID, unverified.ID, inactive.ID)
}

func TestUsersAreSearchedAndSorted(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, access.Admin, func(u *models.User) { u.Name = "Ярина Адмін" })
	olena := client.Create(factories.User, func(u *models.User) { u.Name = "Олена Петренко"; u.Email = "olena@example.com" })
	petro := client.Create(factories.User, func(u *models.User) { u.Name = "Петро Іваненко"; u.Email = "p@school.ua" })

	res := as(client, admin).Get("/admin/users?search=school")
	assertListed(t, res, petro.ID)
	assertNotListed(t, res, olena.ID, admin.ID)

	res = as(client, admin).Get("/admin/users?sort=name&direction=asc").AssertProp("sort.column", "name")
	if ids := rowIDsOf(res); !slices.Equal(ids, []int64{olena.ID, petro.ID, admin.ID}) {
		t.Errorf("by name = %v", ids)
	}
}

// Вимкнений користувач виходить на наступному запиті; свій акаунт вимкнути не можна.
func TestDeactivationSignsTheUserOutAndCannotTargetYourself(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, access.Admin)
	student := userWithRole(t, client, access.Student)
	device := client.NewBrowser()
	logIn(t, device, student)

	post(as(client, admin).From("/admin/users"), userPath(student, "/activation"), values{"is_active": false}).
		AssertOK().AssertFlash("toast", "Акаунт вимкнено")
	if client.Find[models.User](student.ID).IsActive {
		t.Fatal("student is still active")
	}
	device.Get("/dashboard").AssertRedirect("/login").AssertGuest()

	post(as(client, admin).From("/admin/users"), userPath(student, "/activation"), values{"is_active": true}).
		AssertFlash("toast", "Акаунт увімкнено")
	if !client.Find[models.User](student.ID).IsActive {
		t.Fatal("student is still inactive")
	}
	logIn(t, device, student)

	post(as(client, admin).From("/admin/users"), userPath(admin, "/activation"), values{"is_active": false}).
		AssertOK().AssertFlash("error", "Свій акаунт вимкнути не можна")
	if !client.Find[models.User](admin.ID).IsActive {
		t.Fatal("admin deactivated themselves")
	}

	post(as(client, admin).From("/admin/users"), userPath(student, "/activation"), values{}).AssertInvalid("is_active")
}

func TestAdminRenamesAUserWithoutTouchingSessions(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, access.Admin)
	user := userWithRole(t, client, access.Student)
	device := client.NewBrowser()
	logIn(t, device, user)

	put(as(client, admin).From(userPath(user, "/edit")), userPath(user), values{"name": "Олена", "email": user.Email}).
		AssertOK().AssertProp("user.name", "Олена")

	if fresh := client.Find[models.User](user.ID); fresh.EmailVerifiedAt == nil {
		t.Error("verification was dropped")
	}
	device.Get("/dashboard").AssertOK()
}

func TestNewPasswordFromAdminSignsTheUserOutEverywhere(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, access.Admin)
	user := userWithRole(t, client, access.Student)
	phone, laptop := client.NewBrowser(), client.NewBrowser()
	logIn(t, phone, user)
	logIn(t, laptop, user)

	put(as(client, admin).From(userPath(user, "/edit")), userPath(user), values{
		"name": user.Name, "email": user.Email, "password": "NewPassword123!",
	}).AssertOK().AssertValid()

	assertPassword(t, client, user, "NewPassword123!")
	phone.Get("/dashboard").AssertRedirect("/login").AssertGuest()
	laptop.Get("/dashboard").AssertRedirect("/login").AssertGuest()
}

func TestAdminChangingOwnPasswordKeepsTheCurrentSession(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, access.Admin)
	other := client.NewBrowser()
	logIn(t, other, admin)
	current := client.NewBrowser()
	logIn(t, current, admin)

	put(current.From(userPath(admin, "/edit")), userPath(admin), values{
		"name": admin.Name, "email": admin.Email, "password": "NewPassword123!",
	}).AssertOK().AssertFlash("toast", "Збережено")

	assertPassword(t, client, admin, "NewPassword123!")
	current.Get("/admin/users").AssertOK().AssertAuthenticatedAs(&admin)
	other.Get("/admin/users").AssertRedirect("/login")
}

// UserApiTest test_new_email_from_admin_must_be_confirmed_by_letter — правило API.
// Форма адмінки (як EditUser у Filament) має власне поле «Пошту підтверджено»: адмін
// сам вирішує, чи підтверджена нова адреса, тож листа немає, а пошта нормалізується.
func TestNewEmailFromAdminFollowsTheVerifiedField(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, access.Admin)
	user := userWithRole(t, client, access.Student)

	put(as(client, admin).From(userPath(user, "/edit")), userPath(user), values{
		"name": user.Name, "email": "  New.Mail@Example.com", "email_verified_at": nil,
	}).AssertOK().AssertProp("user.email", "new.mail@example.com")

	fresh := client.Find[models.User](user.ID)
	if fresh.Email != "new.mail@example.com" || fresh.EmailVerifiedAt != nil {
		t.Errorf("user = %s, verified %v", fresh.Email, fresh.EmailVerifiedAt)
	}

	// Без поля дата підтвердження лишається як є.
	put(as(client, admin).From(userPath(user, "/edit")), userPath(user), values{
		"name": user.Name, "email": "new.mail@example.com", "email_verified_at": "2026-12-01T10:00:00+02:00",
	}).AssertOK()
	put(as(client, admin).From(userPath(user, "/edit")), userPath(user), values{"name": user.Name, "email": "new.mail@example.com"}).AssertOK()
	if got := client.Find[models.User](user.ID).EmailVerifiedAt; got == nil || got.UTC().Format("2006-01-02 15:04") != "2026-12-01 08:00" {
		t.Errorf("verified at = %v", got)
	}
}

func TestAdminChangingOwnEmailStaysConfirmedAndSignedIn(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, access.Admin)
	logIn(t, client, admin)

	put(client.From(userPath(admin, "/edit")), userPath(admin), values{"name": admin.Name, "email": "boss@example.com"}).
		AssertOK().AssertProp("user.email", "boss@example.com")

	if fresh := client.Find[models.User](admin.ID); fresh.EmailVerifiedAt == nil {
		t.Error("own email lost its verification")
	}
	client.Get("/admin/users").AssertOK()
}

func TestEmailOfAnotherUserIsRefused(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, access.Admin)
	user := userWithRole(t, client, access.Student)
	other := userWithRole(t, client, access.Student)

	put(as(client, admin).From(userPath(user, "/edit")), userPath(user), values{"name": user.Name, "email": other.Email}).
		AssertInvalidMessage("email", "Ця пошта вже зайнята іншим користувачем.")
}

// Пошта зберігається в нижньому регістрі, тож `Olena@` — та сама адреса.
func TestEmailInAnotherCaseIsReportedAsTaken(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, access.Admin)
	client.Create(factories.User, func(u *models.User) { u.Email = "olena@example.com" })
	user := client.Create(factories.User, func(u *models.User) { u.Email = "petro@example.com" })
	browser := as(client, admin).From(userPath(user, "/edit"))

	put(browser, userPath(user), values{"name": user.Name, "email": "Olena@Example.com"}).
		AssertInvalidMessage("email", "Ця пошта вже зайнята іншим користувачем.")

	put(browser, userPath(user), values{"name": user.Name, "email": "Petro@Example.com"}).AssertValid()
	if got := client.Find[models.User](user.ID).Email; got != "petro@example.com" {
		t.Errorf("email = %s", got)
	}
}

func TestOnlyAdminsManageUsers(t *testing.T) {
	client := tests.New(t)
	user := userWithRole(t, client, access.Student)

	for _, role := range []access.Role{access.Teacher, access.Student, access.Parent} {
		actor := as(client, userWithRole(t, client, role)).WithoutRedirects()
		put(actor, userPath(user), values{"name": "X", "email": user.Email}).AssertForbidden()
		post(actor, userPath(user, "/activation"), values{"is_active": false}).AssertForbidden()
		actor.Delete(userPath(user)).AssertForbidden()
	}

	client.AssertModelExists(&user)
	if fresh := client.Find[models.User](user.ID); fresh.Name != user.Name || !fresh.IsActive {
		t.Errorf("user changed: %+v", fresh)
	}
}

func TestEmptyPasswordKeepsTheCurrentOne(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, access.Admin)
	user := userWithRole(t, client, access.Student, func(u *models.User) { u.Name = "Петро" })
	device := client.NewBrowser()
	logIn(t, device, user)
	browser := as(client, admin).From(userPath(user, "/edit"))

	put(browser, userPath(user), values{"name": "Петро Іваненко", "email": user.Email, "password": ""}).AssertValid()

	fresh := client.Find[models.User](user.ID)
	if fresh.Name != "Петро Іваненко" || *fresh.Password != *user.Password {
		t.Errorf("name %q, password changed: %v", fresh.Name, *fresh.Password != *user.Password)
	}
	device.Get("/dashboard").AssertOK()

	put(browser, userPath(user), values{"name": fresh.Name, "email": user.Email, "password": "short"}).AssertInvalid("password")

	put(browser, userPath(user), values{"name": fresh.Name, "email": user.Email, "password": "new-password-1"}).AssertValid()
	assertPassword(t, client, user, "new-password-1")
	// Новий пароль виводить людину з усіх пристроїв.
	device.Get("/dashboard").AssertRedirect("/login")
}

func TestAdminCannotChangeOwnRoles(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, access.Admin)

	as(client, admin).Get(userPath(admin, "/edit")).AssertOK().
		AssertProp("user.is_self", true).
		AssertProp("user.roles", []any{"admin"})

	put(as(client, admin).From(userPath(admin, "/edit")), userPath(admin), values{
		"name": admin.Name, "email": admin.Email, "roles": []string{},
	}).AssertOK()

	if roles := rolesOf(t, client, admin); !slices.Equal(roles, []access.Role{access.Admin}) {
		t.Fatalf("roles = %v", roles)
	}
}

func TestRolesOnlyManagerCannotChangeTheProfile(t *testing.T) {
	client := tests.New(t)
	manager := userWithRole(t, client, access.Teacher)
	grant(t, client, access.Teacher, access.UsersView, access.UsersRolesUpdate)
	user := client.Create(factories.User, func(u *models.User) { u.Name = "Олена"; u.Email = "olena@example.com" })

	as(client, manager).Get(userPath(user, "/edit")).AssertOK().
		AssertProp("can.profile", false).
		AssertProp("can.roles", true).
		AssertProp("can.delete", false)

	put(as(client, manager).From(userPath(user, "/edit")), userPath(user), values{
		"name": "Інша", "email": "", "password": "new-password-1", "roles": []string{"student"},
	}).AssertOK().AssertValid()

	fresh := client.Find[models.User](user.ID)
	if fresh.Name != "Олена" || *fresh.Password != *user.Password {
		t.Errorf("profile changed: %q", fresh.Name)
	}
	if roles := rolesOf(t, client, user); !slices.Equal(roles, []access.Role{access.Student}) {
		t.Errorf("roles = %v", roles)
	}
}

func TestRoleChangeInThePanelDropsTheParentLinksOfTheLostRole(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, access.Admin)
	child := userWithRole(t, client, access.Student)
	parent := userWithRole(t, client, access.Parent)
	create(t, client, &models.ParentLink{ParentID: &parent.ID, StudentID: child.ID, ConfirmedAt: new(client.Now())})

	put(as(client, admin).From(userPath(child, "/edit")), userPath(child), values{
		"name": child.Name, "email": child.Email, "roles": []string{"teacher"},
	}).AssertValid()

	client.AssertDatabaseCount("parent_links", 0)
}

func TestAdminCreatesAServiceAccount(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, access.Admin)
	client.Create(factories.User, func(u *models.User) { u.Email = "taken@example.com" })
	browser := as(client, admin).From("/admin/users/create")

	post(browser, "/admin/users", values{"name": "", "email": "Taken@Example.com", "password": "short"}).
		AssertInvalid("name", "password").
		AssertInvalidMessage("email", "Ця пошта вже зайнята іншим користувачем.")

	res := post(browser, "/admin/users", values{
		"name": "Служба", "email": " Service@Example.com ", "password": "service-pass-1", "roles": []string{"teacher"},
	}).AssertOK().AssertFlash("toast", "Створено").AssertInertia("Admin/Users/Form")

	created, err := model.Query[models.User]().WhereEq("email", "service@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	res.AssertProp("user.id", created.ID)
	if created.EmailVerifiedAt == nil {
		t.Error("a service account must be verified")
	}
	assertPassword(t, client, created, "service-pass-1")
	if roles := rolesOf(t, client, created); !slices.Equal(roles, []access.Role{access.Teacher}) {
		t.Errorf("roles = %v", roles)
	}
}

func TestCreatorWithoutRolesPermissionCannotAssignRoles(t *testing.T) {
	client := tests.New(t)
	creator := userWithRole(t, client, access.Parent)
	grant(t, client, access.Parent, access.UsersView, access.UsersCreate)

	as(client, creator).Get("/admin/users/create").AssertOK().AssertProp("can.roles", false)
	post(as(client, creator).From("/admin/users/create"), "/admin/users", values{
		"name": "Служба", "email": "service@example.com", "password": "service-pass-1", "roles": []string{"admin"},
	}).AssertValid()

	created, err := model.Query[models.User]().WhereEq("email", "service@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if roles := rolesOf(t, client, created); len(roles) != 0 {
		t.Errorf("roles = %v", roles)
	}
}

func TestAdminDeletesAUserFromTheEditPage(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, access.Admin)
	user := client.Create(factories.User)

	as(client, admin).From(userPath(user, "/edit")).Delete(userPath(user)).
		AssertOK().AssertInertia("Admin/Users/Index").AssertFlash("toast", "Видалено")

	client.AssertModelMissing(&user)
}

// Адмінка йде через правила DeleteUserService, як і API.
func TestAdminCannotDeleteOwnAccountFromTheEditPage(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, access.Admin)

	as(client, admin).From(userPath(admin, "/edit")).Delete(userPath(admin)).
		AssertOK().AssertFlash("error", "Користувача не видалено. Свій акаунт видалити не можна.")

	client.AssertModelExists(&admin)
}

// Курси викладача зникли б каскадом разом зі здачами учнів.
func TestTeacherOfAnActiveCourseCannotBeDeleted(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, access.Admin)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	studentIn(t, client, course, nil)

	as(client, admin).From(userPath(teacher, "/edit")).Delete(userPath(teacher)).
		AssertFlash("error", "Користувача не видалено. Цей користувач викладає в активних курсах. Перенесіть їх в архів або вимкніть акаунт.")

	client.AssertModelExists(&teacher).AssertModelExists(&course)
}

func TestAuthorOfProblemsInIssuedAssignmentsCannotBeDeleted(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, access.Admin)
	author := userWithRole(t, client, access.Teacher)
	other := userWithRole(t, client, access.Teacher)
	problem := problemOf(t, client, author)
	assignmentWith(t, client, courseOf(t, client, other), models.AssignmentPublished, problem)

	as(client, admin).From(userPath(author, "/edit")).Delete(userPath(author)).
		AssertFlash("error", "Користувача не видалено. Задачі цього користувача є у виданих завданнях. Замість видалення вимкніть акаунт.")

	client.AssertModelExists(&author).AssertModelExists(&problem)
}

// Каскад забирає курси в архіві, здачі й задачі, а рядки фото й рисунків (без
// зовнішнього ключа) і сповіщення прибирає сама дія. Файли йдуть після коміту — у
// тестах транзакція не комітиться, тож дивимося на рядки.
func TestTeacherWhoseCoursesAreArchivedCanBeDeletedWithTheirFiles(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, access.Admin)
	teacher := userWithRole(t, client, access.Teacher)
	other := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	setCourseStatus(t, client, course, models.CourseArchived)
	student := studentIn(t, client, course, nil)
	photo := answerPhoto(t, client, course, student, problemOf(t, client, other))
	own := problemOf(t, client, teacher)
	figure := attachmentOf(t, client, model.MorphName[models.Problem](), own.ID, models.CollectionFigures)
	insertNotification(t, client.Context(), teacher.ID, false)
	insertNotification(t, client.Context(), student.ID, false)

	as(client, admin).From(userPath(teacher, "/edit")).Delete(userPath(teacher)).AssertFlash("toast", "Видалено")

	client.AssertModelMissing(&teacher).AssertModelMissing(&course).AssertModelMissing(&own).
		AssertModelMissing(&photo).AssertModelMissing(&figure).
		AssertModelExists(&student).
		AssertDatabaseMissing("notifications", db.Values{"notifiable_type": "user", "notifiable_id": teacher.ID}).
		AssertDatabaseHas("notifications", db.Values{"notifiable_type": "user", "notifiable_id": student.ID})
}

func TestStudentIsDeletedWithTheirAnswerPhotos(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, access.Admin)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	student := studentIn(t, client, course, nil)
	other := studentIn(t, client, course, nil)
	problem := problemOf(t, client, teacher)
	photo := answerPhoto(t, client, course, student, problem)
	kept := answerPhoto(t, client, course, other, problem)

	as(client, admin).From(userPath(student, "/edit")).Delete(userPath(student)).AssertFlash("toast", "Видалено")

	client.AssertModelMissing(&student).AssertModelMissing(&photo).
		AssertModelExists(&course).AssertModelExists(&kept)
}

func assertPassword(t *testing.T, client *laraveltest.Client, user models.User, password string) {
	t.Helper()
	fresh := client.Find[models.User](user.ID)
	if fresh.Password == nil || !hash.Check(password, *fresh.Password) {
		t.Fatalf("password %q does not match", password)
	}
}

func setCourseStatus(t *testing.T, client *laraveltest.Client, course models.Course, status models.CourseStatus) {
	t.Helper()
	if _, err := model.Query[models.Course]().WhereEq("id", course.ID).Update(client.Context(), db.Values{"status": status}); err != nil {
		t.Fatal(err)
	}
}

// answerPhoto — фото відповіді учня в опублікованому завданні курсу.
func answerPhoto(t *testing.T, client *laraveltest.Client, course models.Course, student models.User, problem models.Problem) models.Attachment {
	t.Helper()
	assignment := assignmentWith(t, client, course, models.AssignmentPublished, problem)
	submission := models.Submission{AssignmentID: assignment.ID, StudentID: student.ID, Status: models.SubmissionSubmitted, Attempt: 1}
	create(t, client, &submission)
	answer := models.Answer{SubmissionID: submission.ID, ProblemID: problem.ID}
	create(t, client, &answer)

	return attachmentOf(t, client, model.MorphName[models.Answer](), answer.ID, models.CollectionPhotos)
}

func attachmentOf(t *testing.T, client *laraveltest.Client, ownerType string, ownerID int64, collection string) models.Attachment {
	t.Helper()
	attachment := models.Attachment{
		AttachableType: ownerType, AttachableID: ownerID, Collection: collection, Disk: "media",
		Path: collection + "/" + client.Faker().Unique().Alphanumeric(16) + ".png", OriginalName: "photo.png",
		MimeType: "image/png", Size: 1000,
	}
	create(t, client, &attachment)

	return attachment
}
