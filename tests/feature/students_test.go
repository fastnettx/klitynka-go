package feature_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/access"
	"app/models"
	"app/tests"
)

// Сценарії — з CourseStudentApiTest PHP-версії. Список учнів — учні в картках груп
// (?tab=groups) і індивідуальні (?tab=individuals); учень за id і його нотатки — сторінка
// Courses/Student.

// roster — курс із групами 8-А (AAAAAA), 8-Б (BBBBBB) і учнями inA, inB, individual.
type roster struct {
	teacher              models.User
	course               models.Course
	groupA, groupB       models.StudyGroup
	inA, inB, individual models.User
}

func newRoster(t *testing.T) (*roster, *laraveltest.Client) {
	t.Helper()
	client := tests.New(t)
	r := &roster{teacher: userWithRole(t, client, access.Teacher)}
	r.course = courseOf(t, client, r.teacher)
	r.groupA = groupIn(t, client, r.course, "8-А", "AAAAAA", false)
	r.groupB = groupIn(t, client, r.course, "8-Б", "BBBBBB", false)
	r.inA = studentIn(t, client, r.course, &r.groupA)
	r.inB = studentIn(t, client, r.course, &r.groupB)
	r.individual = studentIn(t, client, r.course, nil)

	return r, client
}

func (r *roster) student(user models.User, suffix ...string) string {
	return coursePath(r.course, fmt.Sprintf("/students/%d", user.ID)+strings.Join(suffix, ""))
}

func TestTeacherListsAllStudentsAndFiltersByGroup(t *testing.T) {
	r, client := newRoster(t)

	as(client, r.teacher).Get(coursePath(r.course, "?tab=groups")).
		AssertOK().
		AssertPropCount("groups", 2).
		AssertProp("groups.0.name", "8-А").
		AssertPropCount("groups.0.students", 1).
		AssertProp("groups.0.students.0.user.id", r.inA.ID).
		AssertProp("groups.0.students.0.user.email", r.inA.Email).
		AssertProp("groups.1.name", "8-Б").
		AssertProp("groups.1.students.0.user.id", r.inB.ID).
		AssertProp("course.students_count", 3)

	as(client, r.teacher).Get(coursePath(r.course, "?tab=individuals")).
		AssertOK().
		AssertPropCount("individuals", 1).
		AssertProp("individuals.0.user.id", r.individual.ID)

	as(client, r.teacher).Get(r.student(r.inA)).
		AssertOK().
		AssertInertia("Courses/Student").
		AssertProp("student.user.id", r.inA.ID).
		AssertProp("student.group.name", "8-А")
	as(client, r.teacher).Get(r.student(r.individual)).AssertOK().AssertProp("student.group", nil)
}

func TestLimitedAssistantSeesOnlyStudentsOfOwnGroups(t *testing.T) {
	r, client := newRoster(t)
	assistant := assistantIn(t, client, r.course, r.groupA)

	as(client, assistant).Get(coursePath(r.course, "?tab=groups")).
		AssertOK().
		AssertPropCount("groups", 1).
		AssertPropCount("groups.0.students", 1).
		AssertProp("groups.0.students.0.user.id", r.inA.ID)
	as(client, assistant).Get(coursePath(r.course, "?tab=individuals")).
		AssertOK().
		AssertProp("tab", "overview").
		AssertPropMissing("individuals")

	as(client, assistant).Get(r.student(r.inA)).AssertOK()
	as(client, assistant).Get(r.student(r.inB)).AssertNotFound()
	as(client, assistant).Get(r.student(r.individual)).AssertNotFound()
}

func TestUnlimitedAssistantSeesEveryoneButCannotMoveOrTakeNotes(t *testing.T) {
	r, client := newRoster(t)
	assistant := assistantIn(t, client, r.course)

	as(client, assistant).Get(coursePath(r.course, "?tab=groups")).
		AssertOK().
		AssertPropCount("groups.0.students", 1).
		AssertPropCount("groups.1.students", 1)
	as(client, assistant).Get(coursePath(r.course, "?tab=individuals")).AssertOK().AssertPropCount("individuals", 1)

	put(as(client, assistant), r.student(r.inA, "/group"), values{"study_group_id": nil}).AssertForbidden()
	as(client, assistant).Get(r.student(r.inA)).
		AssertOK().
		AssertProp("can.manageStudents", false).
		AssertProp("can.manageNotes", false).
		AssertPropMissing("groups").
		AssertPropMissing("notes")
	post(as(client, assistant), r.student(r.inA, "/notes"), values{"body": "x"}).AssertForbidden()

	client.AssertDatabaseCount("student_notes", 0)
}

// Учень не отримує даних інших учнів — ні списком, ні за id.
func TestStudentGetsNothingAboutClassmates(t *testing.T) {
	r, client := newRoster(t)
	student := as(client, r.inA)

	student.Get(coursePath(r.course, "?tab=groups")).AssertOK().AssertProp("tab", "overview").AssertPropMissing("groups")
	student.Get(r.student(r.inB)).AssertForbidden()
	student.Get(r.student(r.inA)).AssertForbidden()
	post(student, r.student(r.inB, "/notes"), values{"body": "x"}).AssertForbidden()
	put(student, r.student(r.inA, "/group"), values{"study_group_id": r.groupB.ID}).AssertForbidden()
	student.Get(coursePath(r.course, "?tab=staff")).AssertOK().AssertPropMissing("members")

	client.AssertDatabaseHas("enrollments", db.Values{"user_id": r.inA.ID, "study_group_id": r.groupA.ID})
}

func TestTeacherOfAnotherCourseCannotReachTheseStudents(t *testing.T) {
	r, client := newRoster(t)
	stranger := userWithRole(t, client, access.Teacher)

	as(client, stranger).Get(coursePath(r.course, "?tab=groups")).AssertForbidden()
	as(client, stranger).Get(r.student(r.inA)).AssertForbidden()

	// Свій курс, чужий учень у шляху — 404, а не дані.
	own := courseOf(t, client, stranger, "Свій")
	path := coursePath(own, fmt.Sprintf("/students/%d", r.inA.ID))
	as(client, stranger).Get(path).AssertNotFound()
	post(as(client, stranger), path+"/notes", values{"body": "x"}).AssertNotFound()
	put(as(client, stranger), path+"/group", values{"study_group_id": nil}).AssertNotFound()

	client.AssertDatabaseCount("student_notes", 0)
}

func TestTeacherMovesAStudentToIndividualAndBack(t *testing.T) {
	r, client := newRoster(t)
	teacher := as(client, r.teacher).From(r.student(r.inA))

	put(teacher, r.student(r.inA, "/group"), values{"study_group_id": nil}).
		AssertValid().
		AssertFlash("toast", "Тепер учень навчається індивідуально").
		AssertProp("student.group", nil)
	put(teacher, r.student(r.inA, "/group"), values{"study_group_id": r.groupB.ID}).
		AssertValid().
		AssertFlash("toast", "Переведено в групу «8-Б»").
		AssertProp("student.group.name", "8-Б")

	as(client, r.inA).Get(coursePath(r.course)).AssertProp("course.my_group.name", "8-Б")
}

func TestStudentCanBeMovedOnlyToAnActiveGroupOfTheCourse(t *testing.T) {
	r, client := newRoster(t)
	archived := groupIn(t, client, r.course, "8-В", "CCCCCC", true)
	foreign := groupIn(t, client, courseOf(t, client, r.teacher, "Геометрія"), "9-А", "DDDDDD", false)
	move := r.student(r.inA, "/group")

	for _, group := range []models.StudyGroup{archived, foreign} {
		put(as(client, r.teacher), move, values{"study_group_id": group.ID}).
			AssertInvalidMessage("study_group_id", "Choose an active group of this course.")
	}
	put(as(client, r.teacher), move, values{}).AssertInvalid("study_group_id")

	client.AssertDatabaseHas("enrollments", db.Values{"user_id": r.inA.ID, "study_group_id": r.groupA.ID})
}

func TestOnlyStudentsAreMoved(t *testing.T) {
	r, client := newRoster(t)
	assistant := assistantIn(t, client, r.course)

	put(as(client, r.teacher), r.student(assistant, "/group"), values{"study_group_id": nil}).AssertNotFound()
}

func TestTeacherKeepsDatedNotesNewestFirstAndDeletesOwn(t *testing.T) {
	r, client := newRoster(t)
	teacher := as(client, r.teacher).From(r.student(r.inA))
	notes := r.student(r.inA, "/notes")

	post(teacher, notes, values{"body": "Перша"}).
		AssertValid().
		AssertFlash("toast", "Нотатку додано").
		AssertProp("notes.0.author.id", r.teacher.ID).
		AssertProp("notes.0.mine", true)
	client.Travel(time.Minute)
	post(teacher, notes, values{"body": "Друга"}).AssertValid()
	second := latest[models.StudentNote](t, client)
	post(teacher, notes, values{"body": ""}).AssertInvalid("body")
	post(teacher, notes, values{"body": strings.Repeat("а", 2001)}).AssertInvalid("body")

	as(client, r.teacher).Get(r.student(r.inA)).
		AssertOK().
		AssertProp("can.manageNotes", true).
		AssertPropCount("notes", 2).
		AssertProp("notes.0.body", "Друга")

	// Нотатки — про конкретного учня: в іншого учня їх немає.
	as(client, r.teacher).Get(r.student(r.inB)).AssertOK().AssertPropCount("notes", 0)

	teacher.Delete(fmt.Sprintf("/student-notes/%d", second.ID)).
		AssertValid().
		AssertFlash("toast", "Нотатку видалено").
		AssertPropCount("notes", 1).
		AssertProp("notes.0.body", "Перша")
}

// Нотатки — особисті записи викладача курсу. Адміністратор переводить учнів, але
// нотаток не читає й не пише.
func TestAdminMovesStudentsButCannotReachNotes(t *testing.T) {
	r, client := newRoster(t)
	post(as(client, r.teacher), r.student(r.inA, "/notes"), values{"body": "Нотатка"}).AssertValid()
	note := latest[models.StudentNote](t, client)
	admin := userWithRole(t, client, access.Admin)

	put(as(client, admin), r.student(r.inA, "/group"), values{"study_group_id": nil}).AssertValid()
	client.AssertDatabaseHas("enrollments", db.Values{"user_id": r.inA.ID, "study_group_id": nil})

	as(client, admin).Get(r.student(r.inA)).
		AssertOK().
		AssertProp("can.manageStudents", true).
		AssertProp("can.manageNotes", false).
		AssertPropCount("groups", 2).
		AssertPropMissing("notes")
	post(as(client, admin), r.student(r.inA, "/notes"), values{"body": "Від адміна"}).AssertForbidden()
	as(client, admin).Delete(fmt.Sprintf("/student-notes/%d", note.ID)).AssertForbidden()

	client.AssertDatabaseCount("student_notes", 1)
}

// Після передачі курсу новий викладач бачить записи попереднього, але не видаляє їх;
// попередній, ставши асистентом, нотаток не бачить.
func TestNoteIsDeletedOnlyByItsAuthorWhileTeachingTheCourse(t *testing.T) {
	r, client := newRoster(t)
	post(as(client, r.teacher), r.student(r.inA, "/notes"), values{"body": "Нотатка"}).AssertValid()
	note := latest[models.StudentNote](t, client)
	path := fmt.Sprintf("/student-notes/%d", note.ID)

	as(client, assistantIn(t, client, r.course)).Delete(path).AssertForbidden()
	as(client, r.inA).Delete(path).AssertForbidden()
	as(client, userWithRole(t, client, access.Teacher)).Delete(path).AssertForbidden()

	client.AssertDatabaseHas("student_notes", db.Values{"id": note.ID})
}
