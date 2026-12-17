package feature_test

import (
	"fmt"
	"regexp"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/access"
	"app/actions/courses"
	"app/models"
	"app/tests"
)

// Сценарії — з StudyGroupApiTest PHP-версії. Список груп — prop groups вкладки
// «Групи» сторінки курсу (?tab=groups).

var groupCode = regexp.MustCompile(`^[A-HJKMNP-Z2-9]{6}$`)

func groupPath(group models.StudyGroup, suffix ...string) string {
	path := fmt.Sprintf("/groups/%d", group.ID)
	for _, s := range suffix {
		path += s
	}

	return path
}

func TestTeacherCreatesAGroupWithItsOwnCode(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)

	res := post(as(client, teacher).From(coursePath(course, "?tab=groups")), coursePath(course, "/groups"), values{"name": " 8-А ", "color": "blue"}).
		AssertValid().
		AssertFlash("toast", "Групу «8-А» створено").
		AssertPropCount("groups", 1).
		AssertProp("groups.0.name", "8-А").
		AssertProp("groups.0.color", "blue").
		AssertProp("groups.0.is_archived", false).
		AssertProp("groups.0.students_count", 0)

	if code := res.Prop[string]("groups.0.invite_code"); !groupCode.MatchString(code) {
		t.Fatalf("invite code %q", code)
	}
	client.AssertDatabaseHas("study_groups", db.Values{"course_id": course.ID, "name": "8-А", "is_archived": false})
}

func TestGroupNameIsUniqueWithinACourseAndColourIsValidated(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	groupIn(t, client, course, "8-А", "AAAAAA", false)
	other := courseOf(t, client, teacher, "Геометрія")

	post(as(client, teacher), coursePath(course, "/groups"), values{"name": "8-А", "color": "blue"}).
		AssertInvalidMessage("name", "A group with this name already exists in the course.")
	post(as(client, teacher), coursePath(course, "/groups"), values{"name": "8-Б", "color": "#ff0000"}).AssertInvalid("color")

	post(as(client, teacher), coursePath(other, "/groups"), values{"name": "8-А", "color": "green"}).AssertValid()
	client.AssertDatabaseHas("study_groups", db.Values{"course_id": other.ID, "name": "8-А", "color": "green"})
}

func TestTeacherRenamesAGroup(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	group := groupIn(t, client, course, "8-А", "AAAAAA", false)
	groupIn(t, client, course, "8-Б", "BBBBBB", false)

	put(as(client, teacher), groupPath(group), values{"name": "8-Б", "color": "green"}).AssertInvalid("name")

	put(as(client, teacher).From(coursePath(course, "?tab=groups")), groupPath(group), values{"name": "8-А", "color": "green"}).
		AssertValid().
		AssertFlash("toast", "Зміни збережено").
		AssertProp("groups.0.color", "green")
}

func TestRegeneratedCodeReplacesTheOldOne(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	group := groupIn(t, client, course, "8-А", "AAAAAA", false)

	res := post(as(client, teacher).From(coursePath(course, "?tab=groups")), groupPath(group, "/code"), nil).AssertValid()

	client.Refresh(&group)
	if group.InviteCode == "AAAAAA" || !groupCode.MatchString(group.InviteCode) {
		t.Fatalf("new code %q", group.InviteCode)
	}
	res.AssertFlash("toast", "Новий код групи «8-А»: "+group.InviteCode+". Старий більше не працює.").
		AssertProp("groups.0.invite_code", group.InviteCode)
}

func TestArchivingMovesStudentsToAnotherGroupOrMakesThemIndividual(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	a := groupIn(t, client, course, "8-А", "AAAAAA", false)
	b := groupIn(t, client, course, "8-Б", "BBBBBB", false)
	c := groupIn(t, client, course, "8-В", "CCCCCC", false)
	student := studentIn(t, client, course, &a)
	other := studentIn(t, client, course, &c)

	// Активні спершу, архівні — в кінці: 8-Б, 8-В, потім 8-А.
	post(as(client, teacher).From(coursePath(course, "?tab=groups")), groupPath(a, "/archive"), values{"move_to_group_id": b.ID}).
		AssertValid().
		AssertFlash("toast", "Групу «8-А» перенесено в архів").
		AssertProp("groups.2.id", a.ID).
		AssertProp("groups.2.is_archived", true).
		AssertProp("groups.2.students_count", 0).
		AssertProp("groups.0.students_count", 1)

	if e := enrollmentOf(t, client, course, student); e.StudyGroupID == nil || *e.StudyGroupID != b.ID {
		t.Fatalf("student group = %v, want %d", e.StudyGroupID, b.ID)
	}

	post(as(client, teacher), groupPath(c, "/archive"), nil).AssertValid()

	if e := enrollmentOf(t, client, course, other); e.StudyGroupID != nil {
		t.Fatalf("student group = %d, want individual", *e.StudyGroupID)
	}
}

func TestArchiveTargetMustBeAnotherActiveGroupOfTheCourse(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	a := groupIn(t, client, course, "8-А", "AAAAAA", false)
	archived := groupIn(t, client, course, "8-Б", "BBBBBB", true)
	foreign := groupIn(t, client, courseOf(t, client, teacher, "Геометрія"), "9-А", "CCCCCC", false)

	for _, target := range []models.StudyGroup{a, archived, foreign} {
		post(as(client, teacher), groupPath(a, "/archive"), values{"move_to_group_id": target.ID}).
			AssertInvalidMessage("move_to_group_id", "Choose another active group of this course.")
	}
	client.AssertDatabaseHas("study_groups", db.Values{"id": a.ID, "is_archived": false})

	post(as(client, teacher), groupPath(archived, "/archive"), nil).
		AssertInvalidMessage("group", "The group is already archived.")
}

func TestArchivedGroupCanBeRestored(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	group := groupIn(t, client, course, "8-А", "AAAAAA", true)

	as(client, teacher).From(coursePath(course, "?tab=groups")).Delete(groupPath(group, "/archive")).
		AssertValid().
		AssertFlash("toast", "Групу «8-А» повернуто з архіву").
		AssertProp("groups.0.is_archived", false)
	client.AssertDatabaseHas("study_groups", db.Values{"id": group.ID, "is_archived": false})
}

func TestOnlyAnEmptyGroupCanBeDeleted(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	group := groupIn(t, client, course, "8-А", "AAAAAA", false)
	student := studentIn(t, client, course, &group)

	as(client, teacher).Delete(groupPath(group)).
		AssertInvalidMessage("group", "Archive the group instead: it still has students.")

	enrollment := enrollmentOf(t, client, course, student)
	if err := model.Update(client.Context(), enrollment, db.Values{"study_group_id": nil}); err != nil {
		t.Fatal(err)
	}

	as(client, teacher).From(coursePath(course, "?tab=groups")).Delete(groupPath(group)).
		AssertValid().
		AssertFlash("toast", "Групу видалено")
	client.AssertModelMissing(&group)
}

// Асистент без жодної групи вважається необмеженим. Якби група зникла разом зі
// звʼязком, обмежений асистент раптом побачив би весь курс.
func TestGroupAnAssistantIsLimitedToCannotBeDeleted(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	a := groupIn(t, client, course, "8-А", "AAAAAA", false)
	groupIn(t, client, course, "8-Б", "BBBBBB", false)
	assistant := assistantIn(t, client, course, a)

	post(as(client, teacher), groupPath(a, "/archive"), nil).AssertValid()
	as(client, teacher).Delete(groupPath(a)).
		AssertInvalidMessage("group", "An assistant is limited to this group. Change their access first.")

	client.AssertModelExists(&a)
	as(client, assistant).Get(coursePath(course, "?tab=groups")).
		AssertOK().
		AssertPropCount("groups", 1).
		AssertProp("groups.0.id", a.ID)
	// Запрошень обмежений асистент не бачить і не створює.
	as(client, assistant).Get(coursePath(course, "?tab=individuals")).
		AssertOK().
		AssertProp("tab", "overview").
		AssertPropMissing("invites")
	post(as(client, assistant), coursePath(course, "/invites"), nil).AssertForbidden()
}

// Учень, якого адміністратор зробив викладачем, виходить зі своєї групи: інакше група
// показувала б 0 учнів, але не видалялася б, а архівування переносило б викладача
// разом з учнями.
func TestStudentWhoBecomesTheTeacherLeavesTheGroup(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	group := groupIn(t, client, course, "8-А", "AAAAAA", false)
	promoted := studentIn(t, client, course, &group, userWithRole(t, client, access.Teacher))

	if err := model.Update(ctx, &course, db.Values{"teacher_id": promoted.ID}); err != nil {
		t.Fatal(err)
	}
	if err := courses.SyncTeacher(ctx, &course); err != nil {
		t.Fatal(err)
	}

	enrollment := enrollmentOf(t, client, course, promoted)
	if enrollment.Role != models.EnrollmentTeacher || enrollment.StudyGroupID != nil {
		t.Fatalf("enrollment = %s in group %v, want teacher without a group", enrollment.Role, enrollment.StudyGroupID)
	}
	client.AssertDatabaseHas("enrollments", db.Values{"course_id": course.ID, "user_id": teacher.ID, "role": "assistant"})

	as(client, promoted).Delete(groupPath(group)).AssertValid()
	client.AssertModelMissing(&group)
}

// Гонку двох однакових назв через HTTP не відтворити: дія викликається напряму, ніби
// перевірку форми вже пройдено, і назву ловить унікальний індекс.
func TestAConcurrentDuplicateGroupNameGetsAValidationError(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	groupIn(t, client, course, "8-А", "AAAAAA", false)
	other := groupIn(t, client, course, "8-Б", "BBBBBB", false)

	_, err := courses.CreateGroup(ctx, &course, "8-А", models.GroupGreen)
	assertFieldError(t, err, "name", "A group with this name already exists in the course.")

	err = courses.UpdateGroup(ctx, &other, "8-А", models.GroupBlue)
	assertFieldError(t, err, "name", "A group with this name already exists in the course.")

	if n, err := model.Query[models.StudyGroup]().WhereEq("course_id", course.ID).Count(ctx); err != nil || n != 2 {
		t.Fatalf("groups: %d (%v)", n, err)
	}
	client.AssertDatabaseHas("study_groups", db.Values{"id": other.ID, "name": "8-Б"})
}

func TestListShowsArchivedGroupsLastWithStudentCounts(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	archived := groupIn(t, client, course, "8-А", "AAAAAA", true)
	active := groupIn(t, client, course, "8-Б", "BBBBBB", false)
	studentIn(t, client, course, &active)
	studentIn(t, client, course, &active)

	as(client, teacher).Get(coursePath(course, "?tab=groups")).
		AssertOK().
		AssertProp("tab", "groups").
		AssertProp("groups.0.id", active.ID).
		AssertProp("groups.0.students_count", 2).
		AssertPropCount("groups.0.students", 2).
		AssertProp("groups.1.id", archived.ID).
		AssertProp("course.groups_count", 1)
}

func TestLimitedAssistantSeesAndRefreshesOnlyOwnGroups(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	a := groupIn(t, client, course, "8-А", "AAAAAA", false)
	b := groupIn(t, client, course, "8-Б", "BBBBBB", false)
	assistant := assistantIn(t, client, course, a)

	as(client, assistant).Get(coursePath(course, "?tab=groups")).
		AssertOK().
		AssertPropCount("groups", 1).
		AssertProp("groups.0.id", a.ID).
		AssertProp("groups.0.canRegenerate", true)

	post(as(client, assistant), groupPath(a, "/code"), nil).AssertValid()
	post(as(client, assistant), groupPath(b, "/code"), nil).AssertForbidden()
	client.Refresh(&b)
	if b.InviteCode != "BBBBBB" {
		t.Fatalf("foreign group code changed to %q", b.InviteCode)
	}
}

func TestAssistantCannotCreateRenameArchiveOrDeleteGroups(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	group := groupIn(t, client, course, "8-А", "AAAAAA", false)
	assistant := assistantIn(t, client, course)

	post(as(client, assistant), coursePath(course, "/groups"), values{"name": "X", "color": "blue"}).AssertForbidden()
	put(as(client, assistant), groupPath(group), values{"name": "X", "color": "blue"}).AssertForbidden()
	post(as(client, assistant), groupPath(group, "/archive"), nil).AssertForbidden()
	as(client, assistant).Delete(groupPath(group, "/archive")).AssertForbidden()
	as(client, assistant).Delete(groupPath(group)).AssertForbidden()
	post(as(client, assistant), groupPath(group, "/code"), nil).AssertValid()

	client.AssertDatabaseHas("study_groups", db.Values{"id": group.ID, "name": "8-А", "is_archived": false})
}

// Учень не отримує ні списку груп, ні кодів.
func TestStudentAndOutsiderGetNoGroups(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	group := groupIn(t, client, course, "8-А", "AAAAAA", false)
	student := studentIn(t, client, course, &group)
	outsider := userWithRole(t, client, access.Teacher)

	as(client, student).Get(coursePath(course, "?tab=groups")).
		AssertOK().
		AssertProp("tab", "overview").
		AssertProp("can.viewStudents", false).
		AssertPropMissing("groups")
	as(client, outsider).Get(coursePath(course, "?tab=groups")).AssertForbidden()

	for _, user := range []models.User{student, outsider} {
		post(as(client, user), groupPath(group, "/code"), nil).AssertForbidden()
		put(as(client, user), groupPath(group), values{"name": "X", "color": "blue"}).AssertForbidden()
	}
	client.AssertDatabaseHas("study_groups", db.Values{"id": group.ID, "name": "8-А", "invite_code": "AAAAAA"})
}

func TestStudentSeesOwnGroupInTheCourseButNotCounts(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	group := groupIn(t, client, course, "8-А", "AAAAAA", false)
	inGroup := studentIn(t, client, course, &group)
	individual := studentIn(t, client, course, nil)

	as(client, inGroup).Get(coursePath(course)).
		AssertOK().
		AssertProp("course.my_group.name", "8-А").
		AssertPropMissing("course.my_group.invite_code").
		AssertPropMissing("course.groups_count").
		AssertPropMissing("course.students_count")

	as(client, individual).Get("/courses").
		AssertOK().
		AssertProp("courses.data.0.my_group", nil)

	as(client, teacher).Get(coursePath(course)).
		AssertOK().
		AssertProp("course.groups_count", 1).
		AssertPropMissing("course.my_group")
}

func TestGroupOfAnotherCourseCannotBeTouchedByItsID(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	courseOf(t, client, teacher)
	foreign := groupIn(t, client, courseOf(t, client, userWithRole(t, client, access.Teacher), "Чужий"), "9-А", "ZZZZZZ", false)

	put(as(client, teacher), groupPath(foreign), values{"name": "X", "color": "blue"}).AssertForbidden()
	post(as(client, teacher), groupPath(foreign, "/code"), nil).AssertForbidden()
	as(client, teacher).Delete(groupPath(foreign)).AssertForbidden()

	client.AssertDatabaseHas("study_groups", db.Values{"id": foreign.ID, "name": "9-А", "invite_code": "ZZZZZZ"})
}
