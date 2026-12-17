package feature_test

import (
	"fmt"
	"regexp"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/access"
	"app/models"
	"app/tests"
)

// Сценарії — з CourseInviteApiTest PHP-версії. Список запрошень — prop invites
// вкладки «Індивідуальні» (?tab=individuals); код нового запрошення — флеш invite_code.

var inviteCode = regexp.MustCompile(`^[A-HJKMNP-Z2-9]{8}$`)

// createInvite створює запрошення через форму й повертає його.
func createInvite(t *testing.T, client *laraveltest.Client, user models.User, course models.Course) models.CourseInvite {
	t.Helper()
	post(as(client, user), coursePath(course, "/invites"), nil).AssertValid()

	return latest[models.CourseInvite](t, client)
}

func invitePath(invite models.CourseInvite) string {
	return fmt.Sprintf("/invites/%d", invite.ID)
}

func TestTeacherCreatesASevenDaySingleUseInvite(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	individuals := coursePath(course, "?tab=individuals")
	client.FreezeSecond()

	res := post(as(client, teacher).From(individuals), coursePath(course, "/invites"), values{"email": " Olena@Example.com "}).
		AssertValid().
		AssertRedirect(individuals).
		AssertFlash("toast", "Запрошення створено").
		AssertProp("invites.0.status", "active").
		AssertProp("invites.0.email", "olena@example.com").
		AssertProp("invites.0.used_by", nil)

	code := res.Flash[string]("invite_code")
	if !inviteCode.MatchString(code) {
		t.Fatalf("invite code %q", code)
	}
	res.AssertProp("invites.0.code", code)
	invite := latest[models.CourseInvite](t, client)
	if want := client.Now().Add(7 * 24 * time.Hour); !invite.ExpiresAt.Equal(want) {
		t.Fatalf("expires at %v, want %v", invite.ExpiresAt, want)
	}

	post(as(client, teacher), coursePath(course, "/invites"), nil).AssertValid()
	if invite := latest[models.CourseInvite](t, client); invite.Email != nil {
		t.Fatalf("email = %q, want none", *invite.Email)
	}
	post(as(client, teacher), coursePath(course, "/invites"), values{"email": "not-an-email"}).AssertInvalid("email")
	client.AssertDatabaseCount("course_invites", 2)
}

func TestListShowsWhoUsedAnInviteAndWhichExpired(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	student := userWithRole(t, client, access.Student)

	used := createInvite(t, client, teacher, course)
	post(as(client, student), "/join", values{"code": used.Code}).AssertValid()
	createInvite(t, client, teacher, course)
	client.Travel(8 * 24 * time.Hour)
	createInvite(t, client, teacher, course)

	// Нові зверху: чинне, прострочене, використане.
	as(client, teacher).Get(coursePath(course, "?tab=individuals")).
		AssertOK().
		AssertPropCount("invites", 3).
		AssertProp("invites.0.status", "active").
		AssertProp("invites.1.status", "expired").
		AssertProp("invites.2.status", "used").
		AssertProp("invites.2.code", used.Code).
		AssertProp("invites.2.used_by.name", student.Name).
		AssertPropMissing("invites.2.used_by.email").
		AssertPropCount("individuals", 1).
		AssertProp("individuals.0.user.id", student.ID)
}

func TestUnusedInviteCanBeRevokedButAUsedOneCannot(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)

	unused := createInvite(t, client, teacher, course)
	as(client, teacher).From(coursePath(course, "?tab=individuals")).Delete(invitePath(unused)).
		AssertValid().
		AssertFlash("toast", "Запрошення відкликано")
	client.AssertDatabaseMissing("course_invites", db.Values{"id": unused.ID})

	used := createInvite(t, client, teacher, course)
	post(as(client, userWithRole(t, client, access.Student)), "/join", values{"code": used.Code}).AssertValid()

	as(client, teacher).Delete(invitePath(used)).
		AssertInvalidMessage("invite", "This invite has already been used.")
	client.AssertDatabaseHas("course_invites", db.Values{"id": used.ID})
}

func TestUnlimitedAssistantManagesInvitesButALimitedOneDoesNot(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	group := groupIn(t, client, course, "8-А", "AAAAAA", false)
	unlimited := assistantIn(t, client, course)
	limited := assistantIn(t, client, course, group)
	invite := createInvite(t, client, teacher, course)
	individuals := coursePath(course, "?tab=individuals")

	as(client, unlimited).Get(individuals).AssertOK().AssertProp("can.manageInvites", true).AssertPropCount("invites", 1)
	post(as(client, unlimited), coursePath(course, "/invites"), nil).AssertValid()
	client.AssertDatabaseCount("course_invites", 2)

	as(client, limited).Get(individuals).
		AssertOK().
		AssertProp("tab", "overview").
		AssertProp("can.manageInvites", false).
		AssertPropMissing("invites")
	post(as(client, limited), coursePath(course, "/invites"), nil).AssertForbidden()
	as(client, limited).Delete(invitePath(invite)).AssertForbidden()
	client.AssertDatabaseCount("course_invites", 2)
}

func TestStudentsAndOtherTeachersCannotSeeOrRevokeInvites(t *testing.T) {
	client := tests.New(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	student := studentIn(t, client, course, nil)
	stranger := userWithRole(t, client, access.Teacher)
	invite := createInvite(t, client, teacher, course)
	individuals := coursePath(course, "?tab=individuals")

	as(client, student).Get(individuals).AssertOK().AssertProp("tab", "overview").AssertPropMissing("invites")
	as(client, stranger).Get(individuals).AssertForbidden()

	for _, user := range []models.User{student, stranger} {
		post(as(client, user), coursePath(course, "/invites"), nil).AssertForbidden()
		as(client, user).Delete(invitePath(invite)).AssertForbidden()
	}

	client.AssertDatabaseHas("course_invites", db.Values{"id": invite.ID})
	client.AssertDatabaseCount("course_invites", 1)
}
