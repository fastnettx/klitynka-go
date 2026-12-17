package feature_test

import (
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/access"
	"app/actions/courses"
	"app/database/factories"
	"app/models"
	"app/tests"
)

// Сценарії — з CourseApiTest PHP-версії. JSON відповіді API тут — props сторінок
// Courses/Index і Courses/Show; 201/204 — редірект із флешем toast.

// createCourse створює курс через форму й повертає його id зі сторінки, куди привів редірект.
func createCourse(t *testing.T, client *laraveltest.Client, teacher models.User, title string) int64 {
	t.Helper()

	return post(as(client, teacher), "/courses", values{"title": title, "subject": "algebra", "grade_level": 8}).
		AssertOK().
		AssertInertia("Courses/Show").
		Prop[int64]("course.id")
}

func TestApprovedTeacherCreatesACourseAndBecomesItsTeacher(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)

	res := post(as(client, teacher), "/courses", values{
		"title":       "Алгебра 8 клас",
		"subject":     "algebra",
		"grade_level": 8,
		"description": "Підготовка до контрольних.",
	}).
		AssertOK().
		AssertInertia("Courses/Show").
		AssertFlash("toast", "Курс створено").
		AssertProp("course.title", "Алгебра 8 клас").
		AssertProp("course.subject", "algebra").
		AssertProp("course.grade_level", 8).
		AssertProp("course.status", "active").
		AssertProp("course.teacher.id", teacher.ID).
		AssertProp("course.my_role", "teacher").
		AssertProp("course.students_count", 0).
		AssertProp("course.topics_count", 0).
		AssertProp("topics", []any{})

	id := res.Prop[int64]("course.id")
	res.AssertRedirect(fmt.Sprintf("/courses/%d", id))
	client.AssertDatabaseHas("enrollments", db.Values{"course_id": id, "user_id": teacher.ID, "role": "teacher"})
}

// Учень бачить свого викладача, але не його пошту чи ролі.
func TestCourseShowsOnlyASummaryOfTheTeacher(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	student := studentIn(t, client, course, nil)

	for _, user := range []models.User{teacher, student} {
		as(client, user).Get(coursePath(course)).
			AssertOK().
			AssertProp("course.teacher.name", teacher.Name).
			AssertPropMissing("course.teacher.email").
			AssertPropMissing("course.teacher.roles")
	}
}

func TestCourseFieldsAreValidated(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)

	post(as(client, teacher), "/courses", values{"title": "", "subject": "physics", "grade_level": 12, "color": "red"}).
		AssertInvalid("title", "subject", "grade_level", "color")
	post(as(client, teacher), "/courses", values{"title": "Без предмета"}).AssertInvalid("subject")

	client.AssertDatabaseCount("courses", 0)
}

func TestTeacherCannotBeSetThroughTheApi(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	other := userWithRole(t, client, access.Teacher)

	id := post(as(client, teacher), "/courses", values{"title": "Алгебра", "subject": "algebra", "teacher_id": other.ID}).
		AssertProp("course.teacher.id", teacher.ID).
		Prop[int64]("course.id")

	client.AssertDatabaseHas("courses", db.Values{"id": id, "teacher_id": teacher.ID})
	client.AssertDatabaseMissing("enrollments", db.Values{"course_id": id, "user_id": other.ID})
}

func TestOnlyAnApprovedTeacherOrAdminCanCreateACourse(t *testing.T) {
	client := tests.New(t)
	payload := values{"title": "Алгебра", "subject": "algebra"}

	post(as(client, userWithRole(t, client, access.Student)), "/courses", payload).AssertForbidden()
	post(as(client, userWithRole(t, client, access.Parent)), "/courses", payload).AssertForbidden()
	// Без ролі — це, зокрема, викладач, чия заявка ще на розгляді: кабінету, а з ним
	// і курсів, у нього ще немає.
	post(as(client, client.Create(factories.User)), "/courses", payload).AssertRedirect("/onboarding")
	client.AssertDatabaseCount("courses", 0)

	post(as(client, userWithRole(t, client, access.Admin)), "/courses", payload).AssertOK().AssertInertia("Courses/Show")
	client.AssertDatabaseCount("courses", 1)
}

func TestUsersSeeOnlyCoursesTheyAreEnrolledIn(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	courseOf(t, client, userWithRole(t, client, access.Teacher), "Чужий курс")
	student := studentIn(t, client, course, nil)

	as(client, teacher).Get("/courses").
		AssertOK().
		AssertInertia("Courses/Index").
		AssertProp("canCreate", true).
		AssertPropCount("courses.data", 1).
		AssertProp("courses.data.0.id", course.ID).
		AssertProp("courses.data.0.my_role", "teacher").
		AssertProp("courses.data.0.students_count", 1)

	as(client, student).Get("/courses").
		AssertOK().
		AssertProp("canCreate", false).
		AssertProp("canJoin", true).
		AssertPropCount("courses.data", 1).
		AssertProp("courses.data.0.my_role", "student").
		AssertPropMissing("courses.data.0.students_count").
		AssertPropMissing("courses.data.0.groups_count")

	as(client, userWithRole(t, client, access.Parent)).Get("/courses").
		AssertOK().
		AssertPropCount("courses.data", 0)
}

func TestAdminSeesEveryCourseWithoutARoleInIt(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	courseOf(t, client, teacher, "Перший")
	courseOf(t, client, userWithRole(t, client, access.Teacher), "Другий")

	as(client, userWithRole(t, client, access.Admin)).Get("/courses").
		AssertOK().
		AssertPropCount("courses.data", 2).
		AssertProp("courses.data.0.my_role", nil).
		AssertProp("courses.data.0.students_count", 0)
}

// У PHP-версії per_page задавав клієнт; сторінка курсів показує по 15.
func TestCoursesArePaginated(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	for i := range 16 {
		courseOf(t, client, teacher, fmt.Sprintf("Курс %d", i+1))
	}

	as(client, teacher).Get("/courses").
		AssertOK().
		AssertPropCount("courses.data", 15).
		AssertProp("courses.total", 16).
		AssertProp("courses.last_page", 2)
	as(client, teacher).Get("/courses?page=2").AssertOK().AssertPropCount("courses.data", 1)
}

// Теми курсу — на його сторінці, окремого списку тем немає.
func TestOutsiderCannotOpenACourse(t *testing.T) {
	client := tests.New(t)
	course := courseOf(t, client, userWithRole(t, client, access.Teacher))

	as(client, userWithRole(t, client, access.Teacher)).Get(coursePath(course)).AssertForbidden()
	as(client, userWithRole(t, client, access.Student)).Get(coursePath(course, "?tab=overview")).AssertForbidden()
	as(client, userWithRole(t, client, access.Student)).Get("/courses/999999999").AssertNotFound()
}

func TestOnlyTheTeacherEditsTheCourse(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	payload := values{"title": "Алгебра 9 клас", "subject": "algebra", "grade_level": 9}

	put(as(client, assistantIn(t, client, course)), coursePath(course), payload).AssertForbidden()
	put(as(client, studentIn(t, client, course, nil)), coursePath(course), payload).AssertForbidden()

	put(as(client, teacher).From(coursePath(course, "?tab=settings")), coursePath(course), payload).
		AssertValid().
		AssertRedirect(coursePath(course, "?tab=settings")).
		AssertFlash("toast", "Зміни збережено").
		AssertProp("course.title", "Алгебра 9 клас").
		AssertProp("course.grade_level", 9)
	client.AssertDatabaseHas("courses", db.Values{"id": course.ID, "title": "Алгебра 9 клас", "grade_level": 9})
}

func TestTeacherArchivesAndRestoresACourse(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	status := coursePath(course, "/status")

	put(as(client, assistantIn(t, client, course)), status, values{"status": "archived"}).AssertForbidden()

	put(as(client, teacher).From(coursePath(course)), status, values{"status": "archived"}).
		AssertFlash("toast", "Курс перенесено в архів").
		AssertProp("course.status", "archived")
	client.AssertDatabaseHas("courses", db.Values{"id": course.ID, "status": "archived"})

	put(as(client, teacher).From(coursePath(course)), status, values{"status": "active"}).
		AssertFlash("toast", "Курс повернуто з архіву").
		AssertProp("course.status", "active")
	client.AssertDatabaseHas("courses", db.Values{"id": course.ID, "status": "active"})
}

func TestActiveCourseCannotBeDeleted(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)

	as(client, teacher).Delete(coursePath(course)).AssertInvalidMessage("status", "Archive the course before deleting it.")

	client.AssertDatabaseHas("courses", db.Values{"id": course.ID})
}

func TestArchivedCourseIsDeletedWithItsTopicsEnrollmentsAndAssignments(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	student := studentIn(t, client, course, nil)

	post(as(client, teacher), coursePath(course, "/topics"), values{"title": "Тема"}).AssertValid()
	assignment := models.Assignment{
		CourseID: course.ID, Title: "Домашня", Kind: models.AssignmentHomework, Status: models.AssignmentDraft,
		AttemptsLimit: 1, ShowAnswersAfter: models.ShowAnswersAfterGrade,
	}
	create(t, client, &assignment)
	create(t, client, &models.Submission{AssignmentID: assignment.ID, StudentID: student.ID, Status: models.SubmissionAssigned, Attempt: 1})

	as(client, student).Delete(coursePath(course)).AssertForbidden()

	put(as(client, teacher), coursePath(course, "/status"), values{"status": "archived"}).AssertValid()
	as(client, teacher).Delete(coursePath(course)).
		AssertRedirect("/courses").
		AssertInertia("Courses/Index").
		AssertFlash("toast", "Курс видалено")

	client.AssertDatabaseMissing("courses", db.Values{"id": course.ID})
	client.AssertDatabaseMissing("topics", db.Values{"course_id": course.ID})
	client.AssertDatabaseMissing("assignments", db.Values{"course_id": course.ID})
	client.AssertDatabaseMissing("submissions", db.Values{"assignment_id": assignment.ID})
	client.AssertDatabaseMissing("enrollments", db.Values{"course_id": course.ID})
}

func TestTeacherAddsAnAssistantByEmailAndDuplicatesAreRefused(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	assistant := userWithRole(t, client, access.Teacher)
	staff := coursePath(course, "?tab=staff")

	post(as(client, teacher).From(staff), coursePath(course, "/members"), values{"email": assistant.Email}).
		AssertValid().
		AssertFlash("toast", assistant.Name+" — асистент курсу").
		AssertProp("members.1.user.id", assistant.ID).
		AssertProp("members.1.role", "assistant").
		AssertProp("members.1.group_ids", []any{})

	post(as(client, teacher), coursePath(course, "/members"), values{"email": assistant.Email}).
		AssertInvalidMessage("email", "This person is already a member of the course.")
}

// Пошти в базі — малими літерами, а Postgres порівнює з урахуванням регістру.
func TestAssistantEmailIsFoundRegardlessOfCase(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	assistant := userWithRole(t, client, access.Teacher)

	post(as(client, teacher), coursePath(course, "/members"), values{"email": "  " + strings.ToUpper(assistant.Email) + " "}).
		AssertValid()

	client.AssertDatabaseHas("enrollments", db.Values{"course_id": course.ID, "user_id": assistant.ID, "role": "assistant"})
}

// Учні вступають за кодом. Поле role не приймається: навіть із student викладач
// стає асистентом, а не учнем.
func TestMembersEndpointNeverEnrollsAStudent(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	user := userWithRole(t, client, access.Teacher)

	post(as(client, teacher), coursePath(course, "/members"), values{"email": user.Email, "role": "student"}).AssertValid()

	client.AssertDatabaseHas("enrollments", db.Values{"course_id": course.ID, "user_id": user.ID, "role": "assistant"})
	client.AssertDatabaseMissing("enrollments", db.Values{"course_id": course.ID, "role": "student"})
}

// Асистент бачить імена й пошти учнів, тож учень-асистент бачив би однокласників.
// Асистентом стає лише підтверджений викладач.
func TestOnlyAConfirmedTeacherCanBecomeAnAssistant(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)

	for _, user := range []models.User{
		userWithRole(t, client, access.Student),
		userWithRole(t, client, access.Parent),
		client.Create(factories.User),
	} {
		post(as(client, teacher), coursePath(course, "/members"), values{"email": user.Email}).
			AssertInvalidMessage("email", "Only a confirmed teacher account can be an assistant.")
		client.AssertDatabaseMissing("enrollments", db.Values{"course_id": course.ID, "user_id": user.ID})
	}
}

func TestMembersAreAddedOnlyByEmailAndShownWithoutAccountDetails(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	assistant := userWithRole(t, client, access.Teacher)

	post(as(client, teacher), coursePath(course, "/members"), values{"user_id": assistant.ID}).AssertInvalid("email")
	post(as(client, teacher), coursePath(course, "/members"), values{"email": "nobody@example.com"}).
		AssertInvalidMessage("email", "Nobody with this email is registered yet.")

	post(as(client, teacher).From(coursePath(course, "?tab=staff")), coursePath(course, "/members"), values{"email": assistant.Email}).
		AssertValid().
		AssertProp("members.1.user.email", assistant.Email).
		AssertPropMissing("members.1.user.is_active").
		AssertPropMissing("members.1.user.email_verified_at").
		AssertPropMissing("members.1.user.roles")
}

// Гонку двох одночасних запитів через HTTP не відтворити: дія викликається напряму.
// Уже записаного ловить перевірка, а того, кого друга вкладка записала між перевіркою
// й вставкою, — унікальний індекс; відповідь однакова. Саму паралельність тест не
// відтворює: він іде в одній транзакції, що відкочується.
func TestAConcurrentDuplicateMemberGetsAValidationError(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	enrolled := assistantIn(t, client, course)

	_, err := courses.AddAssistant(ctx, &course, enrolled.Email)
	assertFieldError(t, err, "email", "This person is already a member of the course.")
	if n, _ := model.Query[models.Enrollment]().WhereEq("user_id", enrolled.ID).Count(ctx); n != 1 {
		t.Fatalf("enrollments of the assistant: %d", n)
	}

	racer := userWithRole(t, client, access.Teacher)
	duplicateEnrollmentOnInsert(t, client)
	_, err = courses.AddAssistant(ctx, &course, racer.Email)
	assertFieldError(t, err, "email", "This person is already a member of the course.")
	if n, _ := model.Query[models.Enrollment]().WhereEq("user_id", racer.ID).Count(ctx); n != 0 {
		t.Fatalf("the refused insert must roll back, enrollments: %d", n)
	}
}

func TestCourseTeacherCannotBeLimitedOrRemoved(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	member := coursePath(course, fmt.Sprintf("/members/%d", teacher.ID))

	put(as(client, teacher), member, values{"study_group_ids": []int64{}}).
		AssertInvalidMessage("study_group_ids", "The course teacher cannot be changed or removed here.")
	as(client, teacher).Delete(member).
		AssertInvalidMessage("member", "The course teacher cannot be changed or removed here.")

	client.AssertDatabaseHas("enrollments", db.Values{"course_id": course.ID, "user_id": teacher.ID, "role": "teacher"})
}

func TestOnlyAnAssistantCanBeLimitedToGroups(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	student := studentIn(t, client, course, nil)

	put(as(client, teacher), coursePath(course, fmt.Sprintf("/members/%d", student.ID)), values{"study_group_ids": []int64{}}).
		AssertInvalidMessage("study_group_ids", "Only an assistant can be limited to groups.")
}

func TestTeacherLimitsAnAssistantToGroupsOfThisCourseOnly(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	other := courseOf(t, client, teacher, "Геометрія")
	assistant := assistantIn(t, client, course)
	group := groupIn(t, client, course, "8-А", "AAAAAA", false)
	foreign := groupIn(t, client, other, "9-А", "BBBBBB", false)
	member := coursePath(course, fmt.Sprintf("/members/%d", assistant.ID))
	staff := coursePath(course, "?tab=staff")

	put(as(client, teacher), member, values{"study_group_ids": []int64{foreign.ID}}).
		AssertInvalidMessage("study_group_ids", "Choose groups of this course.")

	put(as(client, teacher).From(staff), member, values{"study_group_ids": []int64{group.ID}}).
		AssertValid().
		AssertFlash("toast", "Доступ асистента змінено").
		AssertProp("members.1.group_ids", []int64{group.ID})

	as(client, assistant).Get(coursePath(course)).
		AssertOK().
		AssertProp("course.my_role", "assistant").
		AssertProp("course.my_group_ids", []int64{group.ID})

	put(as(client, teacher).From(staff), member, values{"study_group_ids": []int64{}}).
		AssertValid().
		AssertProp("members.1.group_ids", []any{})
	as(client, assistant).Get(coursePath(course)).AssertProp("course.my_group_ids", []any{})
}

func TestTeacherRemovesAStudentFromTheCourse(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	student := studentIn(t, client, course, nil)

	as(client, teacher).Delete(coursePath(course, fmt.Sprintf("/members/%d", student.ID))).
		AssertRedirect(coursePath(course, "?tab=groups")).
		AssertFlash("toast", student.Name+" більше не в курсі")

	client.AssertDatabaseMissing("enrollments", db.Values{"course_id": course.ID, "user_id": student.ID})
}

// Учень не отримує списку однокласників ні з якої сторінки. Персонал курсу — це
// викладач і асистенти, учнів у списку немає. Недоступна вкладка — це «Огляд» без
// даних інших вкладок.
func TestStudentCannotListMembersAndMembersListHasOnlyStaff(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	student := studentIn(t, client, course, nil)
	assistant := assistantIn(t, client, course)

	as(client, student).Get(coursePath(course, "?tab=staff")).
		AssertOK().
		AssertProp("tab", "overview").
		AssertProp("tabs", []string{"overview"}).
		AssertProp("can.viewMembers", false).
		AssertPropMissing("members")

	as(client, assistant).Get(coursePath(course, "?tab=staff")).
		AssertOK().
		AssertProp("tab", "staff").
		AssertPropCount("members", 2).
		AssertProp("members.0.role", "teacher").
		AssertProp("members.1.role", "assistant")

	post(as(client, assistant), coursePath(course, "/members"), values{"email": userWithRole(t, client, access.Teacher).Email}).
		AssertForbidden()
}
