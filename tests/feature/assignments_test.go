package feature_test

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/access"
	"app/models"
)

// Сценарії — з AssignmentApiTest PHP-версії. JSON відповіді API тут — props сторінок
// Assignments/Editor і Courses/Show (prop assignments замість GET /courses/{id}/assignments);
// 201/200 — редірект із флешем toast; 422 — помилки полів у сесії; 401 гостя — редірект
// на вхід. Тести 23, 24 і 31 PHP-версії вже є в Go: TestAnswerOfAProblemInAnIssuedAssignmentIsLocked,
// TestDraftOnlyUsageDoesNotLockTheAnswer, TestProblemUsedInAnAssignmentCannotBeDeleted
// (problems_test.go) і TestATopicHoldingAssignmentsCannotBeDeleted (topics_test.go).
// Тест 33 (видалення автора задач) — разом із видаленням користувачів у G8.

// ---- чернетка -------------------------------------------------------

func TestTeacherCreatesADraftWithProblemsInOrderAndPoints(t *testing.T) {
	w := newAsgWorld(t)
	topic := models.Topic{CourseID: w.course.ID, Title: "Дроби", Position: 1}
	create(t, w.client, &topic)

	res := post(as(w.client, w.teacher), coursePath(w.course, "/assignments"), w.payload(values{
		"topic_id": topic.ID,
		"targets":  asgTargets(false, []int64{w.groupA.ID}, nil),
	})).
		AssertOK().
		AssertInertia("Assignments/Editor").
		AssertFlash("toast", "Чернетку збережено").
		AssertProp("assignment.status", "draft").
		AssertProp("assignment.topic_id", topic.ID).
		AssertProp("assignment.title", "Дроби: домашня робота").
		AssertProp("assignment.problems.0.problem_id", w.p1.ID).
		AssertProp("assignment.problems.0.points", 2).
		AssertProp("assignment.problems.1.problem_id", w.p2.ID).
		AssertProp("assignment.problems.1.problem.answer_type", "choice").
		AssertProp("assignment.max_score", 5).
		AssertProp("assignment.targets", values{"course": false, "group_ids": []int64{w.groupA.ID}, "student_ids": []int64{}}).
		AssertProp("assignment.recipients", values{"students": 2, "groups": 1, "individuals": 0}).
		AssertProp("assignment.submissions_count", 0).
		AssertProp("assignment.author.id", w.teacher.ID)

	assignment := latest[models.Assignment](t, w.client)
	res.AssertRedirect(asgEditorPath(assignment))
	w.client.AssertDatabaseCount("submissions", 0)
}

func TestDraftFieldsAreValidated(t *testing.T) {
	w := newAsgWorld(t)
	other := courseOf(t, w.client, userWithRole(t, w.client, access.Teacher), "Геометрія")
	foreignTopic := models.Topic{CourseID: other.ID, Title: "Чужа", Position: 1}
	create(t, w.client, &foreignTopic)

	res := post(as(w.client, w.teacher), coursePath(w.course, "/assignments"), w.payload(values{
		"title":              "",
		"kind":               "exam",
		"attempts_limit":     9,
		"show_answers_after": "soon",
		"topic_id":           foreignTopic.ID,
		"problems":           []values{asgItem(w.p1, 0), asgItem(w.p1, 2)},
	})).AssertInvalid("title", "kind", "attempts_limit", "show_answers_after", "topic_id",
		"problems.0.points", "problems.0.problem_id", "problems.1.problem_id")

	assertOnlyMessage(t, res, "topic_id", "Choose a topic of this course.")
	assertOnlyMessage(t, res, "problems.0.problem_id", "Each problem can be added only once.")
	assertOnlyMessage(t, res, "problems.0.points", "Points for a problem must be from 1 to 100.")
	// Стандартні тексти Laravel Go збігаються з PHP (їх перекладає errors.uk.js).
	assertOnlyMessage(t, res, "title", "The title field is required.")
	assertOnlyMessage(t, res, "kind", "The selected kind is invalid.")
	assertOnlyMessage(t, res, "attempts_limit", "The attempts limit field must be between 1 and 5.")
	assertOnlyMessage(t, res, "show_answers_after", "The selected show answers after is invalid.")

	w.client.AssertDatabaseCount("assignments", 0)
}

func TestDraftShapeIsValidated(t *testing.T) {
	w := newAsgWorld(t)
	teacher := as(w.client, w.teacher)
	path := coursePath(w.course, "/assignments")

	tooMany := make([]values, 51)
	for i := range tooMany {
		tooMany[i] = asgItem(problemOf(t, w.client, w.teacher), 1)
	}
	assertOnlyMessage(t, post(teacher, path, w.payload(values{"problems": tooMany})),
		"problems", "An assignment can hold at most 50 problems.")

	payload := w.payload(nil)
	delete(payload, "problems")
	delete(payload, "targets")
	delete(payload, "allow_late")
	post(teacher, path, payload).AssertInvalid("problems", "targets", "allow_late")

	post(teacher, path, w.payload(values{"targets": values{"course": nil}})).
		AssertInvalid("targets.course", "targets.group_ids", "targets.student_ids")
	post(teacher, path, w.payload(values{"targets": values{"course": false, "group_ids": []int64{}, "student_ids": []int64{}, "parents": []int64{}}})).
		AssertInvalid("targets")
	post(teacher, path, w.payload(values{"targets": asgTargets(false, []int64{w.groupA.ID, w.groupA.ID}, nil)})).
		AssertInvalid("targets.group_ids.0", "targets.group_ids.1")
	post(teacher, path, w.payload(values{"problems": []values{{"problem_id": w.p1.ID}}})).
		AssertInvalid("problems.0.points")
	res := post(teacher, path, w.payload(values{"due_at": "завтра"})).AssertInvalid("due_at")
	t.Logf("due_at: %q", fieldErrors(res)["due_at"])

	w.client.AssertDatabaseCount("assignments", 0)
}

func TestProblemsComeOnlyFromOwnActiveBank(t *testing.T) {
	w := newAsgWorld(t)
	foreign := problemOf(t, w.client, userWithRole(t, w.client, access.Teacher))
	archived := problemOf(t, w.client, w.teacher, func(p *models.Problem) { p.ArchivedAt = new(w.client.Now()) })

	for _, problem := range []models.Problem{foreign, archived} {
		res := post(as(w.client, w.teacher), coursePath(w.course, "/assignments"),
			w.payload(values{"problems": []values{asgItem(problem, 1)}}))
		assertOnlyMessage(t, res, "problems", "Add active problems from your own bank.")
	}

	w.client.AssertDatabaseCount("assignments", 0)
}

func TestTargetsMustBeActiveGroupsAndStudentsOfTheCourse(t *testing.T) {
	w := newAsgWorld(t)
	other := courseOf(t, w.client, userWithRole(t, w.client, access.Teacher), "Геометрія")
	foreignGroup := groupIn(t, w.client, other, "9-А", "CCCCC1", false)
	archived := groupIn(t, w.client, w.course, "8-В", "DDDDD1", true)
	outsider := userWithRole(t, w.client, access.Student)

	cases := []struct {
		targets values
		field   string
		message string
	}{
		{asgTargets(false, []int64{foreignGroup.ID}, nil), "targets.group_ids", "Choose active groups of this course."},
		{asgTargets(false, []int64{archived.ID}, nil), "targets.group_ids", "Choose active groups of this course."},
		{asgTargets(false, nil, []int64{outsider.ID}), "targets.student_ids", "Choose students of this course."},
		{asgTargets(false, nil, []int64{w.teacher.ID}), "targets.student_ids", "Choose students of this course."},
	}
	for _, c := range cases {
		res := post(as(w.client, w.teacher), coursePath(w.course, "/assignments"), w.payload(values{"targets": c.targets}))
		assertOnlyMessage(t, res, c.field, c.message)
	}

	w.client.AssertDatabaseCount("assignments", 0)
}

func TestDraftChangesFullyAndCanBeDeleted(t *testing.T) {
	w := newAsgWorld(t)
	assignment := w.draft(w.teacher, nil)

	w.update(w.teacher, assignment, values{
		"kind":           "test",
		"attempts_limit": 2,
		"problems":       []values{asgItem(w.p2, 4), asgItem(w.p1, 1)},
		"targets":        asgTargets(true, nil, nil),
	}).
		AssertOK().
		AssertInertia("Assignments/Editor").
		AssertFlash("toast", "Чернетку збережено").
		AssertProp("assignment.kind", "test").
		AssertProp("assignment.attempts_limit", 2).
		AssertProp("assignment.problems.0.problem_id", w.p2.ID).
		AssertProp("assignment.max_score", 5).
		AssertProp("assignment.recipients", values{"students": 4, "groups": 2, "individuals": 1})

	w.destroy(w.teacher, assignment).
		AssertRedirect(coursePath(w.course)).
		AssertFlash("toast", "Чернетку видалено")
	w.client.AssertDatabaseMissing("assignments", db.Values{"id": assignment.ID})
	w.client.AssertDatabaseMissing("assignment_problems", db.Values{"assignment_id": assignment.ID})
	w.client.AssertDatabaseMissing("assignment_targets", db.Values{"assignment_id": assignment.ID})
}

// ---- публікація ----------------------------------------------------

func TestPublishingToAGroupIssuesOnlyToThatGroup(t *testing.T) {
	w := newAsgWorld(t)
	assignment := w.draft(w.teacher, values{"targets": asgTargets(false, []int64{w.groupA.ID}, nil)})

	w.publish(w.teacher, assignment).
		AssertOK().
		AssertInertia("Assignments/Editor").
		AssertFlash("toast", "Завдання видано").
		AssertProp("assignment.status", "published").
		AssertProp("assignment.submissions_count", 2).
		AssertProp("assignment.submitted_count", 0)

	w.assertRecipients(assignment, w.a1, w.a2)
	w.client.AssertDatabaseHas("submissions", db.Values{
		"assignment_id": assignment.ID, "student_id": w.a1.ID, "status": "assigned", "attempt": 1,
	})
	if w.reload(assignment).PublishedAt == nil {
		t.Fatal("published_at must be set")
	}
}

func TestPersonalAssignmentForAnIndividualStudent(t *testing.T) {
	w := newAsgWorld(t)
	assignment := w.published(w.teacher, values{"targets": asgTargets(false, nil, []int64{w.individual.ID})})

	w.assertRecipients(assignment, w.individual)
}

func TestWholeCourseReachesEveryGroupAndIndividualStudent(t *testing.T) {
	w := newAsgWorld(t)
	assignment := w.published(w.teacher, values{"targets": asgTargets(true, nil, nil)})

	w.assertRecipients(assignment, w.a1, w.a2, w.b1, w.individual)
}

func TestCombinedTargetsGiveEachStudentOneSubmission(t *testing.T) {
	w := newAsgWorld(t)
	assignment := w.draft(w.teacher, values{
		"targets": asgTargets(false, []int64{w.groupA.ID}, []int64{w.a1.ID, w.individual.ID}),
	})

	w.show(w.teacher, assignment).
		AssertOK().
		AssertProp("assignment.recipients", values{"students": 3, "groups": 1, "individuals": 1})

	w.publish(w.teacher, assignment).AssertValid()
	w.assertRecipients(assignment, w.a1, w.a2, w.individual)
}

func TestPublishingNeedsProblemsRecipientsAndAFutureDeadline(t *testing.T) {
	w := newAsgWorld(t)

	noProblems := w.draft(w.teacher, values{"problems": []values{}, "targets": asgTargets(true, nil, nil)})
	assertOnlyMessage(t, w.publish(w.teacher, noProblems), "problems", "Add at least one problem.")

	noTargets := w.draft(w.teacher, nil)
	assertOnlyMessage(t, w.publish(w.teacher, noTargets), "targets", "Choose who gets the assignment.")

	overdue := w.draft(w.teacher, values{
		"due_at":  w.client.Now().Add(-time.Hour).Format(time.RFC3339),
		"targets": asgTargets(true, nil, nil),
	})
	assertOnlyMessage(t, w.publish(w.teacher, overdue), "due_at", "The deadline has already passed. Choose a later one.")

	w.client.AssertDatabaseCount("submissions", 0)
	w.client.AssertDatabaseMissing("assignments", db.Values{"status": "published"})
}

func TestPublishingTwiceIsRefused(t *testing.T) {
	w := newAsgWorld(t)
	assignment := w.published(w.teacher, values{"targets": asgTargets(true, nil, nil)})

	assertOnlyMessage(t, w.publish(w.teacher, assignment), "assignment", "The assignment is already published.")
	w.assertRecipients(assignment, w.a1, w.a2, w.b1, w.individual)
}

func TestGroupArchivedAfterSavingTheDraftBlocksPublishing(t *testing.T) {
	w := newAsgWorld(t)
	assignment := w.draft(w.teacher, values{"targets": asgTargets(false, []int64{w.groupB.ID}, nil)})
	post(as(w.client, w.teacher), groupPath(w.groupB, "/archive"), nil).AssertValid()

	assertOnlyMessage(t, w.publish(w.teacher, assignment), "targets.group_ids", "Choose active groups of this course.")
	w.client.AssertDatabaseCount("submissions", 0)
}

// ---- новачки, переводи й архів груп -------------------------------

func TestNewcomerInAGroupGetsOnlyOpenAssignmentsWithTimeLeft(t *testing.T) {
	w := newAsgWorld(t)
	toA := asgTargets(false, []int64{w.groupA.ID}, nil)
	tomorrow := w.client.Now().Add(24 * time.Hour).Format(time.RFC3339)

	forGroup := w.published(w.teacher, values{"title": "Для групи", "targets": toA})
	forCourse := w.published(w.teacher, values{"title": "Для курсу", "targets": asgTargets(true, nil, nil)})
	withDeadline := w.published(w.teacher, values{"title": "З дедлайном", "targets": toA, "due_at": tomorrow})
	overdue := w.published(w.teacher, values{"title": "Прострочене", "targets": toA, "due_at": tomorrow})
	w.setDue(overdue, w.client.Now().Add(-time.Minute))
	closed := w.published(w.teacher, values{"title": "Закрите", "targets": toA})
	w.close(w.teacher, closed).AssertValid()
	draft := w.draft(w.teacher, values{"title": "Чернетка", "targets": toA})
	otherGroup := w.published(w.teacher, values{"title": "Для 8-Б", "targets": asgTargets(false, []int64{w.groupB.ID}, nil)})

	newcomer := userWithRole(t, w.client, access.Student)
	join(w.client, newcomer, "AAAAA1").AssertValid()

	got, err := db.Table("submissions").WhereEq("student_id", newcomer.ID).OrderBy("assignment_id").Pluck[int64](w.client.Context(), "assignment_id")
	if err != nil {
		t.Fatal(err)
	}
	want := []int64{forGroup.ID, forCourse.ID, withDeadline.ID}
	if !slices.Equal(got, want) {
		t.Fatalf("newcomer got %v, want %v (not %d %d %d %d)", got, want, overdue.ID, closed.ID, draft.ID, otherGroup.ID)
	}
}

func TestIndividualNewcomerGetsAssignmentsForTheWholeCourse(t *testing.T) {
	w := newAsgWorld(t)
	forCourse := w.published(w.teacher, values{"targets": asgTargets(true, nil, nil)})
	w.published(w.teacher, values{"targets": asgTargets(false, []int64{w.groupA.ID}, nil)})
	inviteFor(t, w.client, w.course, "QWERTY")

	newcomer := userWithRole(t, w.client, access.Student)
	join(w.client, newcomer, "QWERTY").AssertValid()

	w.client.AssertDatabaseHas("submissions", db.Values{"assignment_id": forCourse.ID, "student_id": newcomer.ID})
	n, err := db.Table("submissions").WhereEq("student_id", newcomer.ID).Count(w.client.Context())
	if err != nil || n != 1 {
		t.Fatalf("newcomer submissions: %d, %v", n, err)
	}
}

func TestMovedStudentGetsOpenAssignmentsOfTheNewGroupAndKeepsOldOnes(t *testing.T) {
	w := newAsgWorld(t)
	forA := w.published(w.teacher, values{"targets": asgTargets(false, []int64{w.groupA.ID}, nil)})
	forB := w.published(w.teacher, values{"targets": asgTargets(false, []int64{w.groupB.ID}, nil)})

	put(as(w.client, w.teacher), coursePath(w.course, fmt.Sprintf("/students/%d/group", w.a1.ID)),
		values{"study_group_id": w.groupB.ID}).AssertValid()

	w.assertRecipients(forA, w.a1, w.a2)
	w.assertRecipients(forB, w.a1, w.b1)
}

func TestStudentsOfAnArchivedGroupGetTheOpenAssignmentsOfTheirNewGroup(t *testing.T) {
	w := newAsgWorld(t)
	forB := w.published(w.teacher, values{"targets": asgTargets(false, []int64{w.groupB.ID}, nil)})

	post(as(w.client, w.teacher), groupPath(w.groupA, "/archive"), values{"move_to_group_id": w.groupB.ID}).AssertValid()

	w.assertRecipients(forB, w.a1, w.a2, w.b1)
}

// ---- зміни після публікації --------------------------------------

func TestAfterPublishingOnlyTextTopicAndDeadlineChange(t *testing.T) {
	w := newAsgWorld(t)
	toA := asgTargets(false, []int64{w.groupA.ID}, nil)
	assignment := w.published(w.teacher, values{"targets": toA})
	topic := models.Topic{CourseID: w.course.ID, Title: "Нова тема", Position: 1}
	create(t, w.client, &topic)
	// Нагадування про старий дедлайн уже надіслане.
	if _, err := db.Table("submissions").WhereEq("assignment_id", assignment.ID).
		Update(w.client.Context(), db.Values{"deadline_reminded_at": w.client.Now()}); err != nil {
		t.Fatal(err)
	}

	edits := values{
		"title":        "Нова назва",
		"instructions": "Нова інструкція",
		"topic_id":     topic.ID,
		"due_at":       w.client.Now().Add(7 * 24 * time.Hour).Format(time.RFC3339),
		"allow_late":   true,
		"targets":      toA,
	}
	w.update(w.teacher, assignment, edits).
		AssertOK().
		AssertFlash("toast", "Зміни збережено").
		AssertProp("assignment.title", "Нова назва").
		AssertProp("assignment.topic_id", topic.ID).
		AssertProp("assignment.allow_late", true)
	reminded, err := db.Table("submissions").WhereEq("assignment_id", assignment.ID).WhereNotNull("deadline_reminded_at").Count(w.client.Context())
	if err != nil || reminded != 0 {
		t.Fatalf("deadline reminders must reset with the new deadline: %d, %v", reminded, err)
	}

	frozen := []struct {
		change values
		field  string
	}{
		{values{"problems": []values{asgItem(w.p1, 5), asgItem(w.p2, 3)}}, "problems"},
		{values{"problems": []values{asgItem(w.p2, 3), asgItem(w.p1, 2)}}, "problems"},
		{values{"kind": "test"}, "kind"},
		{values{"attempts_limit": 3}, "attempts_limit"},
		{values{"show_answers_after": "never"}, "show_answers_after"},
	}
	for _, f := range frozen {
		change := maps.Clone(edits)
		for k, v := range f.change {
			change[k] = v
		}
		res := w.update(w.teacher, assignment, change)
		assertOnlyMessage(t, res, f.field, "After publishing only the title, instructions, topic and deadline can change.")
	}

	w.client.AssertDatabaseHas("assignment_problems", db.Values{"assignment_id": assignment.ID, "problem_id": w.p1.ID, "points": 2})
}

func TestRecipientsCanBeAddedAfterPublishingButNotRemoved(t *testing.T) {
	w := newAsgWorld(t)
	assignment := w.published(w.teacher, values{"targets": asgTargets(false, []int64{w.groupA.ID}, nil)})

	w.update(w.teacher, assignment, values{"targets": asgTargets(false, []int64{w.groupA.ID, w.groupB.ID}, nil)}).
		AssertOK().
		AssertProp("assignment.recipients.students", 3)
	w.assertRecipients(assignment, w.a1, w.a2, w.b1)

	res := w.update(w.teacher, assignment, values{"targets": asgTargets(false, []int64{w.groupB.ID}, nil)})
	assertOnlyMessage(t, res, "targets", "Recipients cannot be removed after publishing.")
	w.assertRecipients(assignment, w.a1, w.a2, w.b1)
}

func TestPublishedAssignmentCanBeWidenedToTheWholeCourse(t *testing.T) {
	w := newAsgWorld(t)
	assignment := w.published(w.teacher, values{"targets": asgTargets(false, []int64{w.groupA.ID}, nil)})

	w.update(w.teacher, assignment, values{"targets": asgTargets(true, nil, nil)}).
		AssertOK().
		AssertProp("assignment.targets.course", true)
	w.assertRecipients(assignment, w.a1, w.a2, w.b1, w.individual)
}

func TestRecipientsCanBeAddedAfterAnIssuedGroupWasArchived(t *testing.T) {
	w := newAsgWorld(t)
	assignment := w.published(w.teacher, values{"targets": asgTargets(false, []int64{w.groupA.ID}, nil)})
	post(as(w.client, w.teacher), groupPath(w.groupA, "/archive"), values{"move_to_group_id": w.groupB.ID}).AssertValid()

	w.update(w.teacher, assignment, values{"targets": asgTargets(false, []int64{w.groupA.ID}, []int64{w.individual.ID})}).
		AssertValid()
	w.assertRecipients(assignment, w.a1, w.a2, w.individual)
}

func TestOnlyDraftsAreDeletedAndPublishedOnesAreClosed(t *testing.T) {
	w := newAsgWorld(t)
	assignment := w.published(w.teacher, values{"targets": asgTargets(true, nil, nil)})

	assertOnlyMessage(t, w.destroy(w.teacher, assignment), "assignment", "Only a draft can be deleted. Close a published assignment instead.")

	w.close(w.teacher, assignment).
		AssertOK().
		AssertFlash("toast", "Завдання закрито").
		AssertProp("assignment.status", "closed")
	if w.reload(assignment).ClosedAt == nil {
		t.Fatal("closed_at must be set")
	}

	assertOnlyMessage(t, w.close(w.teacher, assignment), "assignment", "Only a published assignment can be closed.")
	res := w.update(w.teacher, assignment, values{"targets": asgTargets(true, nil, []int64{w.a1.ID})})
	assertOnlyMessage(t, res, "targets", "The assignment is closed. Recipients cannot be added.")
	if got := w.reload(assignment).Status; got != models.AssignmentClosed {
		t.Fatalf("status = %s", got)
	}
}

// ---- список курсу ------------------------------------------------

func TestCourseListHasCountsForTheOverview(t *testing.T) {
	w := newAsgWorld(t)
	published := w.published(w.teacher, values{"targets": asgTargets(false, []int64{w.groupA.ID}, nil)})
	draft := w.draft(w.teacher, values{"problems": []values{}})

	res := w.list(w.teacher).
		AssertProp("can.manageAssignments", true).
		AssertPropCount("assignments", 2)
	// Обидва без дедлайну — нові вище.
	if ids := listIDs(res); !slices.Equal(ids, []int64{draft.ID, published.ID}) {
		t.Fatalf("list = %v", ids)
	}
	res.AssertProp("assignments.1.problems_count", 2).
		AssertProp("assignments.1.max_score", 5).
		AssertProp("assignments.1.submissions_count", 2).
		AssertProp("assignments.1.submitted_count", 0).
		AssertProp("assignments.1.status", "published").
		AssertProp("assignments.0.status", "draft").
		AssertProp("assignments.0.max_score", 0).
		AssertProp("assignments.0.problems_count", 0)
}

func TestCourseListPutsDeadlinesFirstAndUndatedLast(t *testing.T) {
	w := newAsgWorld(t)
	undated := w.draft(w.teacher, nil)
	later := w.draft(w.teacher, values{"due_at": w.client.Now().Add(48 * time.Hour).Format(time.RFC3339)})
	sooner := w.draft(w.teacher, values{"due_at": w.client.Now().Add(24 * time.Hour).Format(time.RFC3339)})

	if ids := listIDs(w.list(w.teacher)); !slices.Equal(ids, []int64{sooner.ID, later.ID, undated.ID}) {
		t.Fatalf("list = %v", ids)
	}
}

// ---- асистенти, адміністратор, сторонні --------------------------

func TestLimitedAssistantIssuesOnlyToOwnGroups(t *testing.T) {
	w := newAsgWorld(t)
	assistant := assistantIn(t, w.client, w.course, w.groupA)
	own := problemOf(t, w.client, assistant)
	mine := values{"problems": []values{asgItem(own, 1)}}

	withTargets := func(targets values) values {
		payload := maps.Clone(mine)
		payload["targets"] = targets
		return payload
	}

	assignment := w.published(assistant, withTargets(asgTargets(false, []int64{w.groupA.ID}, nil)))
	w.assertRecipients(assignment, w.a1, w.a2)

	path := coursePath(w.course, "/assignments")
	assertOnlyMessage(t, post(as(w.client, assistant), path, w.payload(withTargets(asgTargets(true, nil, nil)))),
		"targets", "You can issue assignments only to your groups.")
	assertOnlyMessage(t, post(as(w.client, assistant), path, w.payload(withTargets(asgTargets(false, nil, []int64{w.a1.ID})))),
		"targets", "You can issue assignments only to your groups.")
	assertOnlyMessage(t, post(as(w.client, assistant), path, w.payload(withTargets(asgTargets(false, []int64{w.groupB.ID}, nil)))),
		"targets.group_ids", "Choose active groups of this course.")
	assertOnlyMessage(t, post(as(w.client, assistant), path, w.payload(values{"targets": asgTargets(false, []int64{w.groupA.ID}, nil)})),
		"problems", "Add active problems from your own bank.")

	w.client.AssertDatabaseCount("assignments", 1)
}

func TestLimitedAssistantSeesOwnDraftsAndIssuedAssignmentsOfOwnGroupsOnly(t *testing.T) {
	w := newAsgWorld(t)
	assistant := assistantIn(t, w.client, w.course, w.groupA)
	own := problemOf(t, w.client, assistant)

	ownDraft := w.draft(assistant, values{"problems": []values{asgItem(own, 1)}})
	forA := w.published(w.teacher, values{"targets": asgTargets(false, []int64{w.groupA.ID}, nil)})
	forAB := w.published(w.teacher, values{"targets": asgTargets(false, []int64{w.groupA.ID, w.groupB.ID}, nil)})
	forCourse := w.published(w.teacher, values{"targets": asgTargets(true, nil, nil)})
	forStudent := w.published(w.teacher, values{"targets": asgTargets(false, nil, []int64{w.a1.ID})})
	teacherDraft := w.draft(w.teacher, values{"targets": asgTargets(false, []int64{w.groupA.ID}, nil)})

	ids := listIDs(w.list(assistant).AssertProp("can.manageAssignments", true))
	slices.Sort(ids)
	if !slices.Equal(ids, []int64{ownDraft.ID, forA.ID}) {
		t.Fatalf("assistant list = %v, want [%d %d]", ids, ownDraft.ID, forA.ID)
	}

	w.show(assistant, forA).AssertOK().AssertInertia("Assignments/Editor")
	for _, hidden := range []models.Assignment{forAB, forCourse, forStudent} {
		w.show(assistant, hidden).AssertForbidden()
		w.close(assistant, hidden).AssertForbidden()
	}
	w.show(assistant, teacherDraft).AssertForbidden()
	w.publish(assistant, teacherDraft).AssertForbidden()
	w.destroy(assistant, teacherDraft).AssertForbidden()
	if got := w.reload(teacherDraft).Status; got != models.AssignmentDraft {
		t.Fatalf("teacher draft status = %s", got)
	}
}

func TestLimitedAssistantLosesOwnAssignmentOnceItReachesBeyondOwnGroups(t *testing.T) {
	w := newAsgWorld(t)
	assistant := assistantIn(t, w.client, w.course, w.groupA)
	own := problemOf(t, w.client, assistant)
	assignment := w.draft(assistant, values{
		"problems": []values{asgItem(own, 1)},
		"targets":  asgTargets(false, []int64{w.groupA.ID}, nil),
	})

	w.update(w.teacher, assignment, values{
		"problems": []values{asgItem(own, 1)},
		"targets":  asgTargets(true, nil, nil),
	}).AssertValid()

	w.show(assistant, assignment).AssertForbidden()
	w.publish(assistant, assignment).AssertForbidden()
	w.list(assistant).AssertProp("assignments", []any{})
}

func TestUnrestrictedAssistantAndAdminWorkWithEveryAssignment(t *testing.T) {
	w := newAsgWorld(t)
	assistant := assistantIn(t, w.client, w.course)
	admin := userWithRole(t, w.client, access.Admin)
	assignment := w.published(w.teacher, values{"targets": asgTargets(true, nil, nil)})

	w.show(assistant, assignment).AssertOK().AssertProp("can.issueToAnyone", true)
	w.show(admin, assignment).AssertOK().AssertProp("can.issueToAnyone", true)
	w.list(admin).AssertPropCount("assignments", 1).AssertProp("can.manageAssignments", true)

	own := problemOf(t, w.client, assistant)
	personal := w.published(assistant, values{
		"problems": []values{asgItem(own, 1)},
		"targets":  asgTargets(false, nil, []int64{w.individual.ID}),
	})
	w.assertRecipients(personal, w.individual)
}

func TestStudentsOutsidersAndGuestsCannotReachAssignments(t *testing.T) {
	w := newAsgWorld(t)
	assignment := w.draft(w.teacher, nil)
	outsider := userWithRole(t, w.client, access.Teacher)

	// Учень бачить сторінку курсу, але без завдань персоналу.
	w.list(w.a1).AssertProp("can.manageAssignments", false).AssertProp("assignments", []any{})
	as(w.client, outsider).Get(coursePath(w.course)).AssertForbidden()

	for _, user := range []models.User{w.a1, outsider} {
		as(w.client, user).Get(coursePath(w.course, "/assignments/new")).AssertForbidden()
		post(as(w.client, user), coursePath(w.course, "/assignments"), w.payload(nil)).AssertForbidden()
		w.show(user, assignment).AssertForbidden()
		w.update(user, assignment, nil).AssertForbidden()
		w.publish(user, assignment).AssertForbidden()
		w.close(user, assignment).AssertForbidden()
		w.destroy(user, assignment).AssertForbidden()
	}
	w.client.AssertDatabaseCount("assignments", 1)
}

// 401 гостя в PHP — тут редірект на вхід.
func TestGuestIsSentToLoginFromAssignments(t *testing.T) {
	w := newAsgWorld(t)
	assignment := w.draft(w.teacher, nil)
	guest := w.client.NewBrowser()

	guest.Get(asgEditorPath(assignment)).AssertRedirect("/login")
	guest.Get(coursePath(w.course, "/assignments/new")).AssertRedirect("/login")
	post(guest, asgPath(assignment, "/publish"), nil).AssertRedirect("/login")
}

func TestDeadlineWithAnOffsetIsStoredAsTheSameMoment(t *testing.T) {
	w := newAsgWorld(t)
	assignment := w.draft(w.teacher, values{"due_at": "2027-01-15T18:00:00+02:00"})

	want := time.Date(2027, 1, 15, 16, 0, 0, 0, time.UTC)
	if got := w.reload(assignment).DueAt; got == nil || !got.Equal(want) {
		t.Fatalf("due_at = %v, want %v", got, want)
	}
	w.show(w.teacher, assignment).AssertProp("assignment.due_at", "2027-01-15T16:00:00Z")
}

// ---- редактор (Inertia) -------------------------------------------

func TestEditorOfANewAssignmentTakesTopicAndGroupFromTheAddress(t *testing.T) {
	w := newAsgWorld(t)
	topic := models.Topic{CourseID: w.course.ID, Title: "Дроби", Position: 1}
	create(t, w.client, &topic)
	archived := groupIn(t, w.client, w.course, "8-В", "EEEEE1", true)

	as(w.client, w.teacher).Get(coursePath(w.course, fmt.Sprintf("/assignments/new?topic=%d&group=%d", topic.ID, w.groupB.ID))).
		AssertOK().
		AssertInertia("Assignments/Editor").
		AssertProp("assignment", nil).
		AssertProp("course", values{"id": w.course.ID, "title": "Алгебра 8 клас"}).
		AssertProp("topics", []values{{"id": topic.ID, "title": "Дроби"}}).
		AssertProp("defaults", values{"topic_id": topic.ID, "group_id": w.groupB.ID}).
		AssertProp("can", values{"issueToAnyone": true, "update": true, "delete": false}).
		AssertPropCount("groups", 3).
		AssertProp("groups.0", values{"id": w.groupA.ID, "name": "8-А", "color": "blue", "is_archived": false, "students_count": 2}).
		AssertProp("groups.2.id", archived.ID).
		AssertPropCount("students", 4).
		AssertPropMissing("bank")

	// Чужа тема, архівна група й сміття в адресі просто не підставляються.
	as(w.client, w.teacher).Get(coursePath(w.course, fmt.Sprintf("/assignments/new?topic=%d&group=%d", topic.ID+1000, archived.ID))).
		AssertProp("defaults", values{"topic_id": nil, "group_id": nil})
}

func TestLimitedAssistantEditorOffersOnlyOwnGroupsAndNoStudents(t *testing.T) {
	w := newAsgWorld(t)
	assistant := assistantIn(t, w.client, w.course, w.groupA)

	as(w.client, assistant).Get(coursePath(w.course, fmt.Sprintf("/assignments/new?group=%d", w.groupB.ID))).
		AssertOK().
		AssertProp("can.issueToAnyone", false).
		AssertProp("students", nil).
		AssertPropCount("groups", 1).
		AssertProp("groups.0.id", w.groupA.ID).
		AssertProp("defaults.group_id", nil)
}

func TestEditorOfAnAssignmentFromAnotherCourseRedirectsToItsAddress(t *testing.T) {
	w := newAsgWorld(t)
	assignment := w.draft(w.teacher, nil)
	other := courseOf(t, w.client, w.teacher, "Геометрія")

	as(w.client, w.teacher).Get(fmt.Sprintf("/courses/%d/assignments/%d", other.ID, assignment.ID)).
		AssertRedirect(asgEditorPath(assignment)).
		AssertProp("assignment.id", assignment.ID)
}

func TestProblemBankComesOnlyOnAPartialReload(t *testing.T) {
	w := newAsgWorld(t)
	problemOf(t, w.client, w.teacher, func(p *models.Problem) { p.Title = new("Архівна"); p.ArchivedAt = new(w.client.Now()) })
	problemOf(t, w.client, userWithRole(t, w.client, access.Teacher), func(p *models.Problem) { p.Title = new("Чужа") })
	fractions := problemOf(t, w.client, w.teacher, func(p *models.Problem) { p.Title = new("Дроби"); p.DefaultPoints = 3 })

	page := as(w.client, w.teacher).Get(coursePath(w.course, "/assignments/new")).AssertPropMissing("bank")
	page.ReloadOnly("bank").
		AssertPropCount("bank.data", 3).
		AssertProp("bank.per_page", 20).
		AssertProp("bank.current_page", 1).
		AssertProp("bank.last_page", 1).
		AssertPropMissing("groups")

	// Повне завантаження з параметрами банку в адресі банку не вантажить.
	as(w.client, w.teacher).Get(coursePath(w.course, "/assignments/new?bank_search=Дроб&bank_page=1")).
		AssertPropMissing("bank").
		ReloadOnly("bank").
		AssertPropCount("bank.data", 1).
		AssertProp("bank.data.0", values{
			"id": fractions.ID, "title": "Дроби", "statement": fractions.Statement,
			"answer_type": "number", "default_points": 3,
		})
}

func TestSavingWithIntentToPublishOpensTheConfirmation(t *testing.T) {
	w := newAsgWorld(t)

	res := post(as(w.client, w.teacher), coursePath(w.course, "/assignments"), w.payload(values{"intent": "publish"})).
		AssertOK().
		AssertInertia("Assignments/Editor")
	assignment := latest[models.Assignment](t, w.client)
	res.AssertRedirect(asgEditorPath(assignment) + "?publish=1")

	w.update(w.teacher, assignment, values{"title": "Нова", "intent": "publish"}).
		AssertRedirect(asgEditorPath(assignment)+"?publish=1").
		AssertProp("assignment.title", "Нова").
		AssertProp("assignment.status", "draft")
}

// ---- одночасні публікація й вступ ----------------------------------

// Справжню гонку (дві транзакції в різних зʼєднаннях) у go test не відтворити: кожен
// тест — одна незакомітчена транзакція, а транзакції застосунку стають у ній
// savepoint-ами, тож другий запит не може чекати на замок першого. Тому перевіряємо
// обидва можливі порядки, які дає замок складу курсу (FOR NO KEY UPDATE першим і в
// публікації, і у вступі): або публікація бачить новачка, або вступ бачить опубліковане
// завдання — здачу новачок отримує рівно одну. А те, що «паралельний запит щойно видав
// те саме» не ламає видачу, перевіряє тригер, який вставляє таку саму здачу перед вставкою.

func TestPublishAndJoinAtTheSameTimeGiveTheNewcomerOneSubmission(t *testing.T) {
	t.Run("join first", func(t *testing.T) {
		w := newAsgWorld(t)
		assignment := w.draft(w.teacher, values{"targets": asgTargets(false, []int64{w.groupA.ID}, nil)})
		newcomer := userWithRole(t, w.client, access.Student)

		join(w.client, newcomer, "AAAAA1").AssertValid()
		w.publish(w.teacher, assignment).AssertValid()

		w.assertRecipients(assignment, w.a1, w.a2, newcomer)
	})

	t.Run("publish first", func(t *testing.T) {
		w := newAsgWorld(t)
		assignment := w.draft(w.teacher, values{"targets": asgTargets(false, []int64{w.groupA.ID}, nil)})
		newcomer := userWithRole(t, w.client, access.Student)

		w.publish(w.teacher, assignment).AssertValid()
		join(w.client, newcomer, "AAAAA1").AssertValid()

		w.assertRecipients(assignment, w.a1, w.a2, newcomer)
	})

	t.Run("the other side has just issued the same submission", func(t *testing.T) {
		w := newAsgWorld(t)
		assignment := w.draft(w.teacher, values{"targets": asgTargets(false, []int64{w.groupA.ID}, nil)})
		duplicateSubmissionOnInsert(t, w)

		w.publish(w.teacher, assignment).AssertValid().AssertProp("assignment.submissions_count", 2)
		w.assertRecipients(assignment, w.a1, w.a2)
		w.client.AssertDatabaseCount("submissions", 2)
	})
}

// duplicateSubmissionOnInsert емулює паралельну видачу: перед вставкою здачі вставляє
// таку саму, тож перевірку «ще не видано» пройдено, а вставка впирається в унікальний
// ключ (assignment_id, student_id, attempt). Тригер зникає з відкатом транзакції тесту.
func duplicateSubmissionOnInsert(t *testing.T, w *asgWorld) {
	t.Helper()
	for _, statement := range []string{
		`create function test_duplicate_submission() returns trigger language plpgsql as $$
		begin
			if pg_trigger_depth() = 1 then
				insert into submissions (assignment_id, student_id, status, attempt, created_at, updated_at)
				values (new.assignment_id, new.student_id, new.status, new.attempt, now(), now());
			end if;
			return new;
		end $$`,
		`create trigger test_duplicate_submission before insert on submissions
			for each row execute function test_duplicate_submission()`,
	} {
		if _, err := db.Unprepared(w.client.Context(), statement); err != nil {
			t.Fatal(err)
		}
	}
}

// ---- демо-дані ----------------------------------------------------

func TestEveryDemoStudentGetsTheDemoAssignments(t *testing.T) {
	w := newAsgWorld(t)
	w.client.Seed("demo").Seed("demo")

	ctx := w.client.Context()
	students, err := db.Table("users").WhereRaw("email like ?", "student%@klitynka.test").Pluck[int64](ctx, "id")
	if err != nil || len(students) != 3 {
		t.Fatalf("demo students: %v, %v", students, err)
	}
	for _, id := range students {
		n, err := db.Table("submissions").WhereEq("student_id", id).WhereEq("status", "assigned").Count(ctx)
		if err != nil || n != 2 {
			t.Fatalf("demo student %d has %d assigned submissions (%v), want 2", id, n, err)
		}
	}

	titles, err := model.Query[models.Assignment]().WhereEq("status", models.AssignmentPublished).
		WhereRaw("title like ?", "Демо:%").OrderBy("id").Pluck[string](ctx, "title")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(titles, " | ") != "Демо: дроби й корені | Демо: система рівнянь" {
		t.Fatalf("demo assignments: %v", titles)
	}
}
