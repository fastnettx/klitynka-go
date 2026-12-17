package feature_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/access"
	"app/actions/courses"
	"app/models"
	"app/tests"
)

// Сценарії — з JoinApiTest PHP-версії. Вдалий вступ — редірект на сторінку курсу
// (201 Course у PHP), відмови — помилки під полем code.

// inviteFor — чинне запрошення на тиждень із наперед відомим кодом.
func inviteFor(t *testing.T, client *laraveltest.Client, course models.Course, code string, edit ...func(*models.CourseInvite)) models.CourseInvite {
	t.Helper()
	invite := models.CourseInvite{
		CourseID:  course.ID,
		Code:      code,
		CreatedBy: &course.TeacherID,
		ExpiresAt: client.Now().Add(7 * 24 * time.Hour),
	}
	for _, e := range edit {
		e(&invite)
	}
	create(t, client, &invite)

	return invite
}

func join(client *laraveltest.Client, user models.User, code string) *webtest.Response {
	return post(as(client, user), "/join", values{"code": code})
}

func TestStudentJoinsAGroupByItsCodeInAnyCaseAndWithSpaces(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	student := userWithRole(t, client, access.Student)
	group := groupIn(t, client, course, "8-А", "K7M2QX", false)

	join(client, student, " k7m-2qx ").
		AssertValid().
		AssertRedirect(coursePath(course)).
		AssertInertia("Courses/Show").
		AssertFlash("toast", "Ви в курсі «Алгебра 8 клас», група 8-А").
		AssertProp("course.id", course.ID).
		AssertProp("course.my_role", "student").
		AssertProp("course.my_group.name", "8-А").
		AssertPropMissing("course.students_count")

	if e := enrollmentOf(t, client, course, student); e == nil || e.StudyGroupID == nil || *e.StudyGroupID != group.ID {
		t.Fatalf("enrollment = %+v, want group %d", e, group.ID)
	}
}

func TestStudentJoinsIndividuallyByAnInviteAndUsesItUp(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	student := userWithRole(t, client, access.Student)
	invite := inviteFor(t, client, course, "KQ7MX2PA")

	join(client, student, invite.Code).
		AssertValid().
		AssertRedirect(coursePath(course)).
		AssertFlash("toast", "Ви в курсі «Алгебра 8 клас»").
		AssertProp("course.my_group", nil)

	client.Refresh(&invite)
	if e := enrollmentOf(t, client, course, student); e == nil || e.StudyGroupID != nil {
		t.Fatalf("enrollment = %+v, want individual", e)
	}
	if invite.UsedBy == nil || *invite.UsedBy != student.ID || invite.UsedAt == nil {
		t.Fatalf("invite used by %v at %v", invite.UsedBy, invite.UsedAt)
	}

	join(client, userWithRole(t, client, access.Student), invite.Code).
		AssertInvalidMessage("code", "This invite has already been used. Ask your teacher for a new one.")
}

func TestExpiredInviteDoesNotWork(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	student := userWithRole(t, client, access.Student)
	invite := inviteFor(t, client, course, "KQ7MX2PA", func(i *models.CourseInvite) {
		i.ExpiresAt = client.Now().Add(-time.Minute)
	})

	join(client, student, invite.Code).
		AssertInvalidMessage("code", "This invite has expired. Ask your teacher for a new one.")

	if e := enrollmentOf(t, client, course, student); e != nil {
		t.Fatalf("enrollment = %+v, want none", e)
	}
}

func TestInviteIssuedForAnEmailWorksOnlyForThatAccount(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	student := userWithRole(t, client, access.Student)
	invite := inviteFor(t, client, course, "KQ7MX2PA", func(i *models.CourseInvite) {
		i.Email = new(strings.ToUpper(student.Email))
	})

	join(client, userWithRole(t, client, access.Student), invite.Code).
		AssertInvalidMessage("code", "This invite was issued for another account.")

	join(client, student, invite.Code).AssertValid().AssertRedirect(coursePath(course))
}

// Невідомий код і код архівної групи — одна відповідь: перебором не дізнатися,
// які коди колись були.
func TestUnknownCodeAndArchivedGroupGetTheSameAnswer(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	student := userWithRole(t, client, access.Student)
	groupIn(t, client, course, "8-А", "AAAAAA", true)

	for _, code := range []string{"AAAAAA", "NOPE42"} {
		join(client, student, code).
			AssertInvalidMessage("code", "This code does not work. Check it with your teacher.")
	}
	client.AssertDatabaseMissing("enrollments", db.Values{"user_id": student.ID})
}

func TestOldGroupCodeStopsWorkingAfterARefresh(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	student := userWithRole(t, client, access.Student)
	group := groupIn(t, client, course, "8-А", "AAAAAA", false)

	post(as(client, teacher), fmt.Sprintf("/groups/%d/code", group.ID), nil).AssertValid()
	client.Refresh(&group)

	join(client, student, "AAAAAA").AssertInvalid("code")
	join(client, student, group.InviteCode).AssertValid().AssertRedirect(coursePath(course))
}

func TestCodesDoNotWorkInAnArchivedCourseUntilItIsRestored(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	student := userWithRole(t, client, access.Student)
	groupIn(t, client, course, "8-А", "AAAAAA", false)
	invite := inviteFor(t, client, course, "KQ7MX2PA")
	if err := model.Update(ctx, &course, db.Values{"status": models.CourseArchived}); err != nil {
		t.Fatal(err)
	}

	for _, code := range []string{"AAAAAA", invite.Code} {
		join(client, student, code).AssertInvalidMessage("code", "This course is archived. Ask your teacher.")
	}

	client.Refresh(&invite)
	if invite.UsedAt != nil {
		t.Fatal("a refused join must not use up the invite")
	}

	if err := model.Update(ctx, &course, db.Values{"status": models.CourseActive}); err != nil {
		t.Fatal(err)
	}
	join(client, student, "AAAAAA").AssertValid().AssertRedirect(coursePath(course))
}

func TestStudentAlreadyInTheCourseCannotJoinAgainOrSwitchGroup(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	student := userWithRole(t, client, access.Student)
	a := groupIn(t, client, course, "8-А", "AAAAAA", false)
	groupIn(t, client, course, "8-Б", "BBBBBB", false)
	invite := inviteFor(t, client, course, "KQ7MX2PA")
	studentIn(t, client, course, &a, student)

	for _, code := range []string{"AAAAAA", "BBBBBB", invite.Code} {
		join(client, student, code).AssertInvalidMessage("code", "You are already in this course.")
	}

	if e := enrollmentOf(t, client, course, student); e.StudyGroupID == nil || *e.StudyGroupID != a.ID {
		t.Fatalf("student group = %v, want %d", e.StudyGroupID, a.ID)
	}
	// Невдала спроба не «спалює» запрошення.
	client.Refresh(&invite)
	if invite.UsedAt != nil {
		t.Fatal("a refused join must not use up the invite")
	}
}

func TestOnlyStudentAccountsCanJoin(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	groupIn(t, client, course, "8-А", "AAAAAA", false)

	for _, role := range []access.Role{access.Teacher, access.Parent, access.Admin} {
		join(client, userWithRole(t, client, role), "AAAAAA").
			AssertInvalidMessage("code", "Only student accounts can join a course.")
	}

	// Викладач курсу, який водночас учень, у свій курс як учень не вступає.
	if err := access.Assign(client.Context(), teacher.ID, access.Student); err != nil {
		t.Fatal(err)
	}
	join(client, teacher, "AAAAAA").AssertInvalidMessage("code", "You are already in this course.")
}

func TestCodeIsRequiredAndGuestsAreRefused(t *testing.T) {
	client := tests.New(t)
	student := userWithRole(t, client, access.Student)

	post(as(client, student), "/join", nil).AssertInvalid("code")
	post(client.NewBrowser(), "/join", values{"code": "AAAAAA"}).AssertRedirect("/login")
}

// Рахуються й невдалі спроби. Одинадцята за хвилину — відмова під полем code (у
// PHP-версії — 429): форма вступу показує її біля поля.
func TestGuessingCodesIsThrottled(t *testing.T) {
	client := tests.New(t)
	student := as(client, userWithRole(t, client, access.Student))

	for i := range 10 {
		post(student, "/join", values{"code": fmt.Sprintf("WRONG%d", i)}).
			AssertInvalidMessage("code", "This code does not work. Check it with your teacher.")
	}

	post(student, "/join", values{"code": "WRONGX"}).AssertInvalidMessage("code", "Too Many Attempts.")
}

// Дві вкладки одночасно: обидві пройшли перевірку «ще не в курсі», друга вставка
// впирається в унікальний індекс — і відповідь та сама, що й при звичайному повторі,
// а вся спроба відкочується. Тригер вставляє «чужий» запис перед нашою вставкою; саму
// паралельність тест не відтворює (він іде в одній транзакції, що відкочується).
func TestAConcurrentSecondJoinGetsAValidationError(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	student := userWithRole(t, client, access.Student)
	groupIn(t, client, course, "8-А", "AAAAAA", false)
	duplicateEnrollmentOnInsert(t, client)

	_, err := courses.Join(ctx, &student, "AAAAAA")
	assertFieldError(t, err, "code", "You are already in this course.")

	if n, err := model.Query[models.Enrollment]().WhereEq("course_id", course.ID).WhereEq("user_id", student.ID).Count(ctx); err != nil || n != 0 {
		t.Fatalf("enrollments of the student: %d (%v)", n, err)
	}
}
