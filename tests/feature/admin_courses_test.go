package feature_test

import (
	"slices"
	"testing"

	"go.laravel.com/model"

	"app/access"
	"app/models"
	"app/tests"
)

// Порт CourseFilamentTest, StudyGroupFilamentTest і шкал оцінок з AdminFilamentTest.

func TestAdminCreatesACourseForATeacher(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, access.Admin)
	teacher := userWithRole(t, client, access.Teacher)
	student := userWithRole(t, client, access.Student)
	browser := as(client, admin).From("/admin/courses/create")

	browser.Get("/admin/courses/create").AssertOK().
		AssertPropCount("subjects", 3).
		AssertProp("course", nil)
	teachers := as(client, admin).Get("/admin/courses/create").Prop[[]map[string]any]("teachers")
	ids := []int64{}
	for _, option := range teachers {
		ids = append(ids, num(option["value"]))
	}
	if !slices.Contains(ids, teacher.ID) || !slices.Contains(ids, admin.ID) || slices.Contains(ids, student.ID) {
		t.Errorf("teacher options = %v", teachers)
	}

	post(browser, "/admin/courses", values{"title": "", "teacher_id": student.ID, "grade_level": 12}).
		AssertInvalid("title", "subject", "status", "teacher_id", "grade_level")

	res := post(browser, "/admin/courses", values{
		"title": "Геометрія 9 клас", "subject": "geometry", "grade_level": 9, "teacher_id": teacher.ID, "status": "active",
	}).AssertOK().AssertInertia("Admin/Courses/Form").AssertFlash("toast", "Створено")

	course, err := model.Query[models.Course]().WhereEq("title", "Геометрія 9 клас").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	res.AssertProp("course.id", course.ID).AssertProp("course.teacher_id", teacher.ID)
	if course.TeacherID != teacher.ID || course.GradingScaleID != nil {
		t.Errorf("course = %+v", course)
	}
	if role := enrollmentOf(t, client, course, teacher); role == nil || role.Role != models.EnrollmentTeacher {
		t.Errorf("teacher enrollment = %+v", role)
	}
}

// Попередній викладач не втрачає доступу до курсу, а стає асистентом.
func TestChangingTheTeacherKeepsThePreviousOneAsAssistant(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, access.Admin)
	first := userWithRole(t, client, access.Teacher)
	second := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, first)

	put(as(client, admin).From(pathf("/admin/courses/%d/edit", course.ID)), pathf("/admin/courses/%d", course.ID), values{
		"title": course.Title, "subject": course.Subject, "grade_level": 8, "teacher_id": second.ID, "status": "active",
	}).AssertOK().AssertFlash("toast", "Збережено").AssertProp("course.teacher_id", second.ID)

	if fresh := client.Find[models.Course](course.ID); fresh.TeacherID != second.ID {
		t.Fatalf("teacher = %d", fresh.TeacherID)
	}
	if e := enrollmentOf(t, client, course, second); e == nil || e.Role != models.EnrollmentTeacher {
		t.Errorf("second = %+v", e)
	}
	if e := enrollmentOf(t, client, course, first); e == nil || e.Role != models.EnrollmentAssistant {
		t.Errorf("first = %+v", e)
	}
	n, err := model.Query[models.Enrollment]().WhereEq("course_id", course.ID).WhereEq("role", models.EnrollmentTeacher).Count(client.Context())
	if err != nil || n != 1 {
		t.Errorf("teachers = %d (%v)", n, err)
	}
}

func TestOnlyAnArchivedCourseCanBeDeletedInThePanel(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, access.Admin)
	course := courseOf(t, client, userWithRole(t, client, access.Teacher))
	browser := as(client, admin)

	if row := rows(browser.Get("/admin/courses"))[0]; row["can_delete"] != false {
		t.Errorf("active course row = %v", row)
	}
	browser.Get(pathf("/admin/courses/%d/edit", course.ID)).AssertProp("can.delete", false)
	browser.From("/admin/courses").Delete(pathf("/admin/courses/%d", course.ID)).
		AssertFlash("error", "Курс не видалено. Спершу заархівуйте курс: видалення не скасувати.")
	client.AssertModelExists(&course)

	setCourseStatus(t, client, course, models.CourseArchived)

	if row := rows(browser.Get("/admin/courses"))[0]; row["can_delete"] != true || row["status_label"] != "В архіві" {
		t.Errorf("archived course row = %v", row)
	}
	browser.From("/admin/courses").Delete(pathf("/admin/courses/%d", course.ID)).
		AssertOK().AssertInertia("Admin/Courses/Index").AssertFlash("toast", "Видалено")
	client.AssertModelMissing(&course)
}

func TestListShowsCoursesWithCounts(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, access.Admin)
	teacher := userWithRole(t, client, access.Teacher, func(u *models.User) { u.Name = "Марія Коваль" })
	course := courseOf(t, client, teacher)
	other := courseOf(t, client, userWithRole(t, client, access.Teacher), "Геометрія 9")
	studentIn(t, client, course, nil)
	studentIn(t, client, course, nil)
	assistantIn(t, client, course)

	res := as(client, admin).Get("/admin/courses").AssertOK().AssertInertia("Admin/Courses/Index")
	assertListed(t, res, course.ID, other.ID)

	res = as(client, admin).Get("/admin/courses?search=Коваль")
	if got := rows(res); len(got) != 1 || num(got[0]["students_count"]) != 2 || dig(got[0], "teacher", "name") != "Марія Коваль" {
		t.Fatalf("rows = %v", got)
	}

	res = as(client, admin).Get("/admin/courses?sort=students_count&direction=desc")
	if ids := rowIDsOf(res); ids[0] != course.ID {
		t.Errorf("by students = %v", ids)
	}
}

func TestAdminSeesGroupsReadOnlyAndFiltersArchived(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, access.Admin)
	course := courseOf(t, client, userWithRole(t, client, access.Teacher))
	active := groupIn(t, client, course, "8-А", "AAAAAA", false)
	archived := groupIn(t, client, course, "8-Б", "BBBBBB", true)
	studentIn(t, client, course, &active)

	res := as(client, admin).Get("/admin/groups").AssertOK().AssertInertia("Admin/Groups/Index").
		AssertProp("can", map[string]any{}).
		AssertProp("sort", map[string]any{"column": "name", "direction": "asc"})
	if ids := rowIDsOf(res); !slices.Equal(ids, []int64{active.ID, archived.ID}) {
		t.Errorf("groups = %v", ids)
	}
	if row := rows(res)[0]; num(row["students_count"]) != 1 || dig(row, "course", "title") != course.Title {
		t.Errorf("row = %v", row)
	}

	res = as(client, admin).Get("/admin/groups?archived=0").AssertProp("filters.archived", false)
	assertListed(t, res, active.ID)
	assertNotListed(t, res, archived.ID)

	other := groupIn(t, client, courseOf(t, client, userWithRole(t, client, access.Teacher), "Інший"), "9-А", "CCCCCC", false)
	res = as(client, admin).Get(pathf("/admin/groups?course=%d", course.ID))
	assertNotListed(t, res, other.ID)
}

func TestGroupsAreClosedToTeachers(t *testing.T) {
	client := tests.New(t)

	as(client, userWithRole(t, client, access.Teacher)).Get("/admin/groups").AssertForbidden()
}

func TestChangingTheSystemScaleKeepsExistingCoursesOnTheOldThresholds(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, access.Admin)
	teacher := userWithRole(t, client, access.Teacher)
	existing := courseOf(t, client, teacher)
	system := systemScale(t, client)
	old := system.Thresholds.V
	if got := system.GradeFor(78); got != 9 {
		t.Fatalf("grade for 78%% = %d", got)
	}
	editPath := pathf("/admin/grading-scales/%d/edit", system.ID)

	res := as(client, admin).Get(editPath).AssertOK().AssertInertia("Admin/GradingScales/Edit")
	thresholds := res.Prop[[]models.GradeThreshold]("scale.thresholds")
	if thresholds[0] != (models.GradeThreshold{Grade: 12, Min: 96}) || thresholds[3] != (models.GradeThreshold{Grade: 9, Min: 76}) ||
		thresholds[11] != (models.GradeThreshold{Grade: 1, Min: 0}) {
		t.Fatalf("thresholds = %v", thresholds)
	}

	form := scaleForm(thresholds)
	form["min_9"] = 80
	put(as(client, admin).From(editPath), pathf("/admin/grading-scales/%d", system.ID), form).
		AssertOK().AssertValid().AssertFlash("toast", "Пороги збережено. Їх отримають нові курси.")

	system = client.Find[models.GradingScale](system.ID)
	if got := system.GradeFor(78); got != 8 {
		t.Errorf("new grade for 78%% = %d", got)
	}

	// Наявний курс отримав копію старої шкали: 78% — і далі 9.
	existing = client.Find[models.Course](existing.ID)
	if existing.GradingScaleID == nil {
		t.Fatal("existing course kept the live system scale")
	}
	copied := client.Find[models.GradingScale](*existing.GradingScaleID)
	if !slices.Equal(copied.Thresholds.V, old) || copied.OwnerID == nil || *copied.OwnerID != teacher.ID || copied.GradeFor(78) != 9 {
		t.Errorf("copy = %+v", copied)
	}

	// Новий курс рахує за новими порогами.
	fresh := courseOf(t, client, teacher, "Геометрія 9")
	if fresh.GradingScaleID != nil {
		t.Fatal("new course got its own scale")
	}
	scale := as(client, teacher).Get(coursePath(fresh, "?tab=settings")).Prop[any]("gradingScale")
	if row := findThreshold(scale, 9); row != int64(80) {
		t.Errorf("new course 9 from %v", row)
	}
}

func TestSystemScaleRulesMatchTheCourseScaleRules(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, access.Admin)
	courseOf(t, client, userWithRole(t, client, access.Teacher))
	system := systemScale(t, client)
	path := pathf("/admin/grading-scales/%d", system.ID)
	browser := as(client, admin).From(path + "/edit")

	form := scaleForm(system.Thresholds.V)
	form["min_9"] = 90
	// Помилка — біля оцінки, яка тепер не вища за попередню, а не вгорі форми.
	put(browser, path, form).
		AssertInvalidMessage("min_10", "Має бути більше, ніж поріг оцінки 9 (90%).").
		AssertValid("min_12", "min_9")

	form = scaleForm(system.Thresholds.V)
	form["min_5"] = 0
	delete(form, "min_2")
	put(browser, path, form).AssertInvalid("min_5", "min_2")

	if got := client.Find[models.GradingScale](system.ID).Thresholds.V; !slices.Equal(got, system.Thresholds.V) {
		t.Errorf("thresholds changed: %v", got)
	}
	client.AssertDatabaseCount("grading_scales", 1)
}

func TestCourseScalesAreReadOnlyInTheAdminPanel(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, access.Admin)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	system := systemScale(t, client)
	put(as(client, teacher).From(coursePath(course, "?tab=settings")), coursePath(course, "/grading-scale"),
		values{"thresholds": thresholdRows(system.Thresholds.V)}).AssertValid()
	scale, err := model.Query[models.GradingScale]().WhereNotNull("owner_id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	as(client, admin).Get(pathf("/admin/grading-scales/%d/edit", scale.ID)).AssertForbidden()
	put(as(client, admin), pathf("/admin/grading-scales/%d", scale.ID), scaleForm(system.Thresholds.V)).AssertForbidden()
	as(client, admin).Get(pathf("/admin/grading-scales/%d/edit", system.ID)).AssertOK()

	res := as(client, admin).Get("/admin/grading-scales").AssertOK().AssertInertia("Admin/GradingScales/Index")
	list := rows(res)
	if len(list) != 2 || list[0]["kind"] != "system" || list[0]["can_edit"] != true || list[1]["kind"] != "course" ||
		list[1]["can_edit"] != false || list[1]["course"] != course.Title || list[1]["owner"] != teacher.Name {
		t.Fatalf("scales = %v", list)
	}
	if summary, _ := list[0]["summary"].(string); len(summary) == 0 || summary[:len("12 — від 96%")] != "12 — від 96%" {
		t.Errorf("summary = %q", list[0]["summary"])
	}
	if got := rows(as(client, admin).Get("/admin/grading-scales?kind=course")); len(got) != 1 || num(got[0]["id"]) != scale.ID {
		t.Errorf("course scales = %v", got)
	}

	// Ще одна шкала без власника — не системна: форма зберігала б іншу.
	stray := models.GradingScale{Name: "Зайва", Thresholds: system.Thresholds}
	create(t, client, &stray)
	as(client, admin).Get(pathf("/admin/grading-scales/%d/edit", stray.ID)).AssertForbidden()
}

// scaleForm — поля min_12…min_2 форми системної шкали.
func scaleForm(thresholds []models.GradeThreshold) values {
	form := values{}
	for _, t := range thresholds {
		if t.Grade > 1 {
			form[pathf("min_%d", t.Grade)] = t.Min
		}
	}

	return form
}

func thresholdRows(thresholds []models.GradeThreshold) []values {
	out := make([]values, len(thresholds))
	for i, t := range thresholds {
		out[i] = values{"grade": t.Grade, "min": t.Min}
	}

	return out
}

func findThreshold(scale any, grade int) any {
	m, _ := scale.(map[string]any)
	list, _ := m["thresholds"].([]any)
	for _, item := range list {
		row, _ := item.(map[string]any)
		if num(row["grade"]) == int64(grade) {
			return num(row["min"])
		}
	}

	return nil
}
