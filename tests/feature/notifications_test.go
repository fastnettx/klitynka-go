package feature_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/notification"
	"go.laravel.com/notificationtest"
	"go.laravel.com/vite"

	"app/access"
	"app/actions/notify"
	"app/database/factories"
	"app/mails"
	"app/models"
	"app/notifications"
	"app/tests"
)

// Порт NotificationApiTest PHP-версії. Замість Notification::fake тести дивляться на
// справжні рядки дзвіночка (таблиця notifications) і листи в mailtest: черга в тестах
// синхронна, тож лист, поставлений у чергу, одразу стає надісланим.

// bellsOf — дані записів дзвіночка користувача про подію, від найстаріших.
func bellsOf(t *testing.T, client *laraveltest.Client, user models.User, event models.NotificationEvent) []map[string]any {
	t.Helper()
	rows, err := model.Query[models.Notification]().
		WhereEq("notifiable_type", "user").
		WhereEq("notifiable_id", user.ID).
		WhereEq("type", string(event)).
		OrderBy("created_at").
		OrderBy("id").
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	out := make([]map[string]any, len(rows))
	for i, row := range rows {
		if err := json.Unmarshal([]byte(row.Data), &out[i]); err != nil {
			t.Fatal(err)
		}
	}

	return out
}

func assertBells(t *testing.T, client *laraveltest.Client, event models.NotificationEvent, want int, users ...models.User) {
	t.Helper()
	for _, user := range users {
		if got := len(bellsOf(t, client, user, event)); got != want {
			t.Errorf("%s bells of user %d = %d, want %d", event, user.ID, got, want)
		}
	}
}

// mailsTo — листи типу M, що отримав користувач: надіслані відразу (з завдань черги) і
// поставлені в чергу (підробка їх лише записує).
func mailsTo[M mail.Mailable](emails *mailtest.Fake, user models.User) []M {
	var out []M
	for _, sent := range emails.Sent[M]() {
		if sent.HasTo(user.Email) {
			out = append(out, sent.Mailable)
		}
	}
	for _, queued := range emails.Queued[M]() {
		if queued.HasTo(user.Email) {
			out = append(out, queued.Mailable)
		}
	}

	return out
}

func num(value any) int64 {
	f, _ := value.(float64)

	return int64(f)
}

func dig(data map[string]any, path ...string) any {
	var current any = data
	for _, key := range path {
		m, ok := current.(map[string]any)
		if !ok {
			return nil
		}
		current = m[key]
	}

	return current
}

func iso(t time.Time) string { return t.UTC().Format(time.RFC3339) }

// claimReminder — як після SendDeadlineReminders: позначка «нагадано» стоїть.
func claimReminder(t *testing.T, client *laraveltest.Client, submissionID int64) {
	t.Helper()
	if _, err := model.Query[models.Submission]().WhereEq("id", submissionID).
		Update(client.Context(), db.Values{"deadline_reminded_at": client.Now()}); err != nil {
		t.Fatal(err)
	}
}

func handInDirectly(t *testing.T, client *laraveltest.Client, submissionID int64) {
	t.Helper()
	if _, err := model.Query[models.Submission]().WhereEq("id", submissionID).
		Update(client.Context(), db.Values{"status": models.SubmissionSubmitted, "submitted_at": client.Now()}); err != nil {
		t.Fatal(err)
	}
}

// blockBells — запис у дзвіночок неможливий: кожна вставка в notifications падає.
func blockBells(t *testing.T, client *laraveltest.Client) {
	t.Helper()
	if _, err := db.Exec(client.Context(), "alter table notifications add constraint notifications_blocked check (false) not valid"); err != nil {
		t.Fatal(err)
	}
}

func unblockBells(t *testing.T, client *laraveltest.Client) {
	t.Helper()
	if _, err := db.Exec(client.Context(), "alter table notifications drop constraint notifications_blocked"); err != nil {
		t.Fatal(err)
	}
}

// ---- канал ------------------------------------------------------------------------

// Власний канал in_app пише рядок у notifications у форматі PHP-версії.
func TestInAppChannelWritesNotificationRow(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	bell := notifications.Bell{Event: models.EventSubmissionGraded, Data: map[string]any{"submission_id": 7, "grade_12": 11}}
	if err := notification.Send(client.Context(), bell, &user); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("notifications", db.Values{
		"type":            "submission_graded",
		"notifiable_type": "user",
		"notifiable_id":   user.ID,
		"read_at":         nil,
	})
	client.AssertDatabaseHas("notifications", db.Values{"data": `{"event":"submission_graded","grade_12":11,"submission_id":7}`})
}

// Підробка бачить і власний канал.
func TestInAppNotificationCanBeFaked(t *testing.T) {
	client := tests.New(t)
	sent := notificationtest.New(client)
	user := client.Create(factories.User)

	if err := notification.Send(client.Context(), notifications.Bell{Event: models.EventSubmissionGraded}, &user); err != nil {
		t.Fatal(err)
	}

	sent.AssertSentTo(&user, func(s notificationtest.Sent[notifications.Bell]) bool {
		return s.Notification.Event == models.EventSubmissionGraded
	})
	client.AssertDatabaseCount("notifications", 0)
}

// ---- події ------------------------------------------------------------------------

func TestIssuingNotifiesEachNewRecipientOnce(t *testing.T) {
	w := newAsgWorld(t)
	emails := mailtest.New(w.client)

	assignment := w.published(w.teacher, values{"targets": asgTargets(false, []int64{w.groupA.ID}, nil)})

	assertBells(t, w.client, models.EventAssignmentIssued, 1, w.a1, w.a2)
	assertBells(t, w.client, models.EventAssignmentIssued, 0, w.b1, w.teacher, w.individual)
	if got := mailsTo[mails.AssignmentIssued](emails, w.a1); len(got) != 1 || got[0].Assignment != "Дроби: домашня робота" {
		t.Fatalf("mail to a1: %+v", got)
	}

	// Додали групу 8-Б — сповіщення отримує лише вона, 8-А вдруге не отримує.
	w.update(w.teacher, assignment, values{"targets": asgTargets(false, []int64{w.groupA.ID, w.groupB.ID}, nil)}).AssertValid()
	assertBells(t, w.client, models.EventAssignmentIssued, 1, w.a1, w.a2, w.b1)

	// Новачок у групі отримує відкрите завдання — і сповіщення про нього.
	newcomer := userWithRole(t, w.client, access.Student)
	post(as(w.client, newcomer), "/join", values{"code": "AAAAA1"}).AssertValid()

	bells := bellsOf(t, w.client, newcomer, models.EventAssignmentIssued)
	if len(bells) != 1 {
		t.Fatalf("newcomer bells: %v", bells)
	}
	data := bells[0]
	if num(dig(data, "assignment", "id")) != assignment.ID || num(data["submission_id"]) != w.submissionOf(assignment, newcomer).ID ||
		dig(data, "course", "title") != "Алгебра 8 клас" || data["audience"] != "student" || data["event"] != "assignment_issued" {
		t.Fatalf("newcomer bell data: %v", data)
	}
}

func TestEmailFollowsProfileSettingsAndAccountState(t *testing.T) {
	w := newAsgWorld(t)
	emails := mailtest.New(w.client)

	settings := values{}
	for _, event := range []string{"assignment_issued", "deadline_soon", "submission_returned", "submission_graded", "comment_added", "message_received", "parent_linked", "weekly_digest"} {
		settings[event] = event != "assignment_issued"
	}
	put(as(w.client, w.a1), "/profile/email-notifications", values{"email": settings}).AssertValid()
	if _, err := model.Query[models.User]().WhereEq("id", w.a2.ID).Update(w.client.Context(), db.Values{"is_active": false}); err != nil {
		t.Fatal(err)
	}

	w.published(w.teacher, values{"targets": asgTargets(false, []int64{w.groupA.ID, w.groupB.ID}, nil)})

	// У дзвіночок приходить усе, листом — лише тим, хто не вимкнув і чий акаунт активний.
	assertBells(t, w.client, models.EventAssignmentIssued, 1, w.a1, w.a2, w.b1)
	if len(mailsTo[mails.AssignmentIssued](emails, w.a1)) != 0 || len(mailsTo[mails.AssignmentIssued](emails, w.a2)) != 0 {
		t.Fatal("muted and inactive students must not be emailed")
	}
	if len(mailsTo[mails.AssignmentIssued](emails, w.b1)) != 1 {
		t.Fatal("b1 must be emailed")
	}
}

func TestUnverifiedEmailGetsOnlyTheBell(t *testing.T) {
	w := newAsgWorld(t)
	emails := mailtest.New(w.client)
	if _, err := model.Query[models.User]().WhereEq("id", w.a1.ID).Update(w.client.Context(), db.Values{"email_verified_at": nil}); err != nil {
		t.Fatal(err)
	}

	w.published(w.teacher, values{"targets": asgTargets(false, []int64{w.groupA.ID}, nil)})

	assertBells(t, w.client, models.EventAssignmentIssued, 1, w.a1)
	if len(mailsTo[mails.AssignmentIssued](emails, w.a1)) != 0 {
		t.Fatal("unverified email must not get mail")
	}
}

func TestTeacherGradeAndReturnNotifyTheStudentButAutoGradeDoesNot(t *testing.T) {
	w := newRevWorld(t)
	emails := mailtest.New(w.client)

	auto := w.subWorld.issue(func(a *models.Assignment) { a.Title = "Лише число" }, subItem{w.number, 4})
	autoWork := w.submissionOf(auto, w.student)
	w.answer(w.student, autoWork, w.number, "0.75").AssertNoContent()
	w.submit(w.student, autoWork).AssertOK()
	if w.reload(autoWork).Status != models.SubmissionGraded {
		t.Fatal("number-only work must be auto-graded")
	}
	assertBells(t, w.client, models.EventSubmissionGraded, 0, w.student)

	manual := w.issue(func(a *models.Assignment) { a.Title = "З розгорнутою" })
	first := w.handIn(w.student, manual, "0.75")
	w.returnWork(first, nil).AssertOK()

	next := w.attempt(w.student, manual, 2)
	returned := bellsOf(t, w.client, w.student, models.EventSubmissionReturned)
	if len(returned) != 1 || num(returned[0]["submission_id"]) != next.ID || num(returned[0]["attempt"]) != 2 ||
		returned[0]["audience"] != "student" || dig(returned[0], "assignment", "title") != "З розгорнутою" {
		t.Fatalf("returned bell: %v", returned)
	}
	if got := mailsTo[mails.SubmissionReturned](emails, w.student); len(got) != 1 || !strings.HasSuffix(got[0].URL, fmt.Sprintf("/submissions/%d", next.ID)) {
		t.Fatalf("returned mail: %+v", got)
	}

	work := w.handIn(w.classmate, manual, "0.75")
	w.grade(work, []values{w.textMark(5, nil)}).AssertOK()

	graded := bellsOf(t, w.client, w.classmate, models.EventSubmissionGraded)
	if len(graded) != 1 || num(graded[0]["submission_id"]) != work.ID || num(graded[0]["grade_12"]) != 11 ||
		graded[0]["percent"] != 90.0 || graded[0]["score"] != 9.0 || graded[0]["max_score"] != 10.0 {
		t.Fatalf("graded bell: %v", graded)
	}
	if got := mailsTo[mails.SubmissionGraded](emails, w.classmate); len(got) != 1 || got[0].Grade == nil || *got[0].Grade != 11 {
		t.Fatalf("graded mail: %+v", got)
	}
	assertBells(t, w.client, models.EventSubmissionGraded, 0, w.teacher)
}

func TestFailedNotificationDoesNotUndoOrFailTheSavedAction(t *testing.T) {
	w := newRevWorld(t)
	assignment := w.issue(nil)
	work := w.handIn(w.student, assignment, "0.75")
	other := w.handIn(w.classmate, assignment, "0.75")

	// Запис у дзвіночок неможливий — дія однаково зберігається й відповідає успіхом.
	blockBells(t, w.client)

	w.comment(w.teacher, work, values{"body": "Добре"}).AssertCreated()
	w.returnWork(work, nil).AssertOK()
	if w.reload(work).Status != models.SubmissionReturned {
		t.Fatal("return must be saved")
	}
	w.grade(other, []values{w.textMark(6, nil)}).AssertOK()
	if w.reload(other).Status != models.SubmissionGraded {
		t.Fatal("grade must be saved")
	}
	w.client.AssertDatabaseCount("notifications", 0)
}

func TestStudentCommentReachesStaffWhoSeeTheGroupAndStaffCommentReachesTheStudent(t *testing.T) {
	w := newRevWorld(t)
	emails := mailtest.New(w.client)
	assignment := w.issue(nil)
	work := w.handIn(w.student, assignment, "0.75")
	ownGroup := assistantIn(t, w.client, w.course, w.group)
	otherGroup := assistantIn(t, w.client, w.course, w.groupB)
	everyone := assistantIn(t, w.client, w.course)

	w.comment(w.student, work, values{"body": "Не  розумію\nдругу задачу"}).AssertCreated()

	assertBells(t, w.client, models.EventCommentAdded, 1, w.teacher, ownGroup, everyone)
	assertBells(t, w.client, models.EventCommentAdded, 0, w.student, otherGroup, w.classmate)
	staff := bellsOf(t, w.client, w.teacher, models.EventCommentAdded)[0]
	if staff["audience"] != "staff" || staff["excerpt"] != "Не розумію другу задачу" || num(dig(staff, "author", "id")) != w.student.ID {
		t.Fatalf("staff bell: %v", staff)
	}
	if got := mailsTo[mails.CommentAdded](emails, w.teacher); len(got) != 1 || got[0].ForStudent ||
		!strings.HasSuffix(got[0].URL, fmt.Sprintf("/review/%d", work.ID)) || got[0].Author != w.student.Name {
		t.Fatalf("staff mail: %+v", got)
	}

	w.comment(ownGroup, work, values{"body": strings.Repeat("Подивіться на знак. ", 20)}).AssertCreated()

	student := bellsOf(t, w.client, w.student, models.EventCommentAdded)
	if len(student) != 1 || student[0]["audience"] != "student" {
		t.Fatalf("student bells: %v", student)
	}
	excerpt := student[0]["excerpt"].(string)
	if utf8.RuneCountInString(excerpt) != 140 || !strings.HasSuffix(excerpt, "…") {
		t.Fatalf("excerpt: %q", excerpt)
	}
	assertBells(t, w.client, models.EventCommentAdded, 1, ownGroup, w.teacher, everyone)
	if got := mailsTo[mails.CommentAdded](emails, w.student); len(got) != 1 || !got[0].ForStudent ||
		!strings.HasSuffix(got[0].URL, fmt.Sprintf("/submissions/%d", work.ID)) {
		t.Fatalf("student mail: %+v", got)
	}
}

// ---- нагадування про дедлайн -------------------------------------------------------

func (w *asgWorld) submissionOf(assignment models.Assignment, user models.User) models.Submission {
	w.t.Helper()
	submission, err := model.Query[models.Submission]().
		WhereEq("assignment_id", assignment.ID).
		WhereEq("student_id", user.ID).
		OrderByDesc("attempt").
		First(w.client.Context())
	if err != nil {
		w.t.Fatal(err)
	}

	return submission
}

func (w *asgWorld) issueDue(title string, due time.Time) models.Assignment {
	w.t.Helper()

	return w.published(w.teacher, values{
		"title":   title,
		"due_at":  iso(due),
		"targets": asgTargets(false, []int64{w.groupA.ID}, nil),
	})
}

func (w *asgWorld) remind() {
	w.t.Helper()
	w.client.Command("notifications:deadline-reminders").AssertSuccessful()
}

func TestDeadlineReminderComesOnceAndOnlyToThoseWhoHaveNotHandedIn(t *testing.T) {
	w := newAsgWorld(t)
	emails := mailtest.New(w.client)
	w.client.TravelTo(time.Date(2030, time.March, 4, 9, 0, 0, 0, time.UTC))

	soon := w.issueDue("Скоро", w.client.Now().Add(72*time.Hour))
	handInDirectly(t, w.client, w.submissionOf(soon, w.a2).ID)

	// За 20 годин до дедлайну.
	w.client.TravelTo(w.client.Now().Add(52 * time.Hour))

	// Видали вже в межах доби — нагадування не буде.
	late := w.issueDue("Пізно видане", w.client.Now().Add(10*time.Hour))
	// Дедлайн ще далеко.
	w.issueDue("Далеко", w.client.Now().Add(48*time.Hour))

	w.remind()
	w.remind()

	reminders := bellsOf(t, w.client, w.a1, models.EventDeadlineSoon)
	if len(reminders) != 1 || num(dig(reminders[0], "assignment", "id")) != soon.ID {
		t.Fatalf("a1 reminders: %v", reminders)
	}
	assertBells(t, w.client, models.EventDeadlineSoon, 0, w.a2, w.b1, w.teacher)
	if got := mailsTo[mails.DeadlineSoon](emails, w.a1); len(got) != 1 || got[0].Assignment != "Скоро" {
		t.Fatalf("a1 deadline mail: %+v", got)
	}
	if w.submissionOf(soon, w.a1).DeadlineRemindedAt == nil {
		t.Fatal("reminded submission must be marked")
	}
	// Пізно видане позначене обробленим, щоб наступні запуски його не перебирали.
	if w.submissionOf(late, w.a1).DeadlineRemindedAt == nil {
		t.Fatal("late-issued submission must be marked as handled")
	}

	// Учень, що вибув із курсу, нагадувань не отримує.
	w.client.TravelTo(w.client.Now().Add(24 * time.Hour))
	gone := w.issueDue("Після вибуття", w.client.Now().Add(48*time.Hour))
	if _, err := model.Query[models.Enrollment]().WhereEq("course_id", w.course.ID).WhereEq("user_id", w.a2.ID).Delete(w.client.Context()); err != nil {
		t.Fatal(err)
	}
	w.client.TravelTo(w.client.Now().Add(28 * time.Hour))

	w.remind()

	ids := []int64{}
	for _, bell := range bellsOf(t, w.client, w.a1, models.EventDeadlineSoon) {
		ids = append(ids, num(dig(bell, "assignment", "id")))
	}
	if !slices.Contains(ids, gone.ID) {
		t.Fatalf("a1 must be reminded about %d, got %v", gone.ID, ids)
	}
	assertBells(t, w.client, models.EventDeadlineSoon, 0, w.a2)
}

func TestReminderClaimIsReleasedWhenTheBellCannotBeWritten(t *testing.T) {
	w := newAsgWorld(t)
	assignment := w.issueDue("Дроби", w.client.Now().Add(72*time.Hour))
	w.client.TravelTo(w.client.Now().Add(52 * time.Hour))

	blockBells(t, w.client)
	w.remind()
	if w.submissionOf(assignment, w.a1).DeadlineRemindedAt != nil {
		t.Fatal("claim must be released when the bell failed")
	}

	unblockBells(t, w.client)
	w.remind()
	w.remind()
	assertBells(t, w.client, models.EventDeadlineSoon, 1, w.a1, w.a2)
}

func TestQueuedReminderIsDroppedWhenDeadlineRemovedOrWorkHandedIn(t *testing.T) {
	w := newAsgWorld(t)
	emails := mailtest.New(w.client)
	ctx := w.client.Context()
	targets := asgTargets(false, []int64{w.groupA.ID}, nil)
	assignment := w.issueDue("Дроби", w.client.Now().Add(30*time.Hour))
	submission := w.submissionOf(assignment, w.a1)
	job := notify.SendDeadlineSoon{SubmissionID: submission.ID}
	sentCount := func() int { return len(mailsTo[mails.DeadlineSoon](emails, w.a1)) }

	claimReminder(t, w.client, submission.ID)
	if err := job.Handle(ctx); err != nil || sentCount() != 1 {
		t.Fatalf("claimed reminder must be mailed: %v, %d", err, sentCount())
	}

	// Дедлайн перенесли далі — позначку знято, нагадування прийде перед новим, а не зараз.
	w.update(w.teacher, assignment, values{"due_at": iso(w.client.Now().Add(7 * 24 * time.Hour)), "targets": targets}).AssertValid()
	if err := job.Handle(ctx); err != nil || sentCount() != 1 {
		t.Fatal("moved deadline must drop the queued reminder")
	}

	// Дедлайн прибрали, поки лист чекав у черзі: не падаємо на nil і не надсилаємо.
	w.update(w.teacher, assignment, values{"due_at": nil, "targets": targets}).AssertValid()
	claimReminder(t, w.client, submission.ID)
	if err := job.Handle(ctx); err != nil || sentCount() != 1 {
		t.Fatal("removed deadline must drop the queued reminder")
	}

	w.update(w.teacher, assignment, values{"due_at": iso(w.client.Now().Add(30 * time.Hour)), "targets": targets}).AssertValid()
	handInDirectly(t, w.client, submission.ID)
	claimReminder(t, w.client, submission.ID)
	if err := job.Handle(ctx); err != nil || sentCount() != 1 {
		t.Fatal("handed-in work must drop the queued reminder")
	}
}

func TestMovedDeadlineGetsANewReminder(t *testing.T) {
	w := newAsgWorld(t)
	assignment := w.issueDue("Перенесене", w.client.Now().Add(72*time.Hour))
	w.client.TravelTo(w.client.Now().Add(52 * time.Hour))

	w.remind()
	assertBells(t, w.client, models.EventDeadlineSoon, 1, w.a1)

	// Інша правка без зміни дедлайну позначку не знімає.
	due := iso(*w.reload(assignment).DueAt)
	targets := asgTargets(false, []int64{w.groupA.ID}, nil)
	w.update(w.teacher, assignment, values{"title": "Нова назва", "due_at": due, "targets": targets}).AssertValid()
	if w.submissionOf(assignment, w.a1).DeadlineRemindedAt == nil {
		t.Fatal("unrelated edit must keep the mark")
	}

	newDue := w.client.Now().Add(4 * 24 * time.Hour)
	w.update(w.teacher, assignment, values{"title": "Нова назва", "due_at": iso(newDue), "targets": targets}).AssertValid()
	if w.submissionOf(assignment, w.a1).DeadlineRemindedAt != nil {
		t.Fatal("moved deadline must clear the mark")
	}

	w.client.TravelTo(newDue.Add(-20 * time.Hour))
	w.remind()
	assertBells(t, w.client, models.EventDeadlineSoon, 2, w.a1)
}

// ---- сторінка сповіщень -----------------------------------------------------------

func inertiaVisit(t *testing.T, client *laraveltest.Client, user models.User) *laraveltest.Client {
	t.Helper()
	version, err := vite.From(client.Context()).ManifestHash()
	if err != nil {
		t.Fatal(err)
	}

	return as(client, user).WithHeader("X-Inertia", "true").WithHeader("X-Inertia-Version", version)
}

func TestListCountsAndMarksReadOnlyOwnNotifications(t *testing.T) {
	w := newAsgWorld(t)
	first := w.published(w.teacher, values{"title": "Перше", "targets": asgTargets(false, []int64{w.groupA.ID}, nil)})
	w.client.TravelTo(w.client.Now().Add(time.Minute))
	w.published(w.teacher, values{"title": "Друге", "targets": asgTargets(false, []int64{w.groupA.ID}, nil)})

	page := inertiaVisit(t, w.client, w.a1).Get("/notifications").AssertOK().AssertInertia("Notifications/Index").
		AssertProp("notifications_unread", 2).
		AssertProp("unread", 2).
		AssertProp("filters.unread", false).
		AssertProp("notifications.total", 2).
		AssertProp("notifications.per_page", 20).
		AssertProp("notifications.data.0.event", "assignment_issued").
		AssertProp("notifications.data.0.data.assignment.title", "Друге").
		AssertProp("notifications.data.0.read_at", nil).
		AssertProp("notifications.data.1.data.submission_id", w.submissionOf(first, w.a1).ID).
		AssertProp("notifications.data.1.data.audience", "student").
		AssertProp("notifications.data.1.data.course.title", "Алгебра 8 клас")
	if _, ok := page.Prop[map[string]any]("notifications.data.0.data")["event"]; ok {
		t.Fatal("data must not repeat the event")
	}
	foreign := page.Prop[string]("notifications.data.0.id")

	// Чуже сповіщення — 404, навіть із правильним id; неправильний id — теж 404.
	inertiaVisit(t, w.client, w.a2).Post("/notifications/"+foreign+"/read", nil).AssertNotFound()
	inertiaVisit(t, w.client, w.a1).Post("/notifications/not-a-uuid/read", nil).AssertNotFound()
	inertiaVisit(t, w.client, w.b1).Get("/notifications").AssertOK().AssertProp("notifications.total", 0)

	inertiaVisit(t, w.client, w.a1).From("/notifications").Post("/notifications/"+foreign+"/read", nil).AssertOK()
	inertiaVisit(t, w.client, w.a1).Get("/notifications?filter=unread").AssertOK().
		AssertProp("notifications_unread", 1).
		AssertProp("filters.unread", true).
		AssertProp("notifications.total", 1).
		AssertProp("notifications.data.0.data.assignment.title", "Перше")
	inertiaVisit(t, w.client, w.a2).Get("/notifications").AssertProp("notifications_unread", 2)

	inertiaVisit(t, w.client, w.a1).From("/notifications").Post("/notifications/read-all", nil).AssertOK()
	inertiaVisit(t, w.client, w.a1).Get("/notifications").AssertProp("notifications_unread", 0).
		AssertProp("notifications.total", 2)
	inertiaVisit(t, w.client, w.a2).Get("/notifications").AssertProp("notifications_unread", 2)

	w.client.NewBrowser().Get("/notifications").AssertRedirect("/login")
}

func TestEmailEscapesMarkupInTitles(t *testing.T) {
	w := newAsgWorld(t)
	emails := mailtest.New(w.client)
	title := `Дроби (повторення) *важливо* [тут](https://evil.test) <b>жирно</b>`
	assignment := w.published(w.teacher, values{"title": title, "targets": asgTargets(false, []int64{w.groupA.ID}, nil)})

	sent := emails.Queued[mails.AssignmentIssued]()
	if len(sent) == 0 {
		t.Fatal("no mail")
	}
	html := sent[0].HTML
	for _, bad := range []string{`href="https://evil.test"`, "<em>", "<b>жирно"} {
		if strings.Contains(html, bad) {
			t.Errorf("mail html contains %q", bad)
		}
	}
	for _, good := range []string{"[тут](https://evil.test)", "Дроби (повторення)", "&lt;b&gt;жирно",
		fmt.Sprintf("/submissions/%d", w.submissionOf(assignment, w.a1).ID)} {
		if !strings.Contains(html, good) {
			t.Errorf("mail html lacks %q", good)
		}
	}
	if sent[0].Subject != "Нове завдання: "+title+" — Клітинка" {
		t.Errorf("subject: %q", sent[0].Subject)
	}
}

func TestMailDateIsKyivTimeWithGenitiveMonth(t *testing.T) {
	if got := mails.Date(time.Date(2026, time.November, 16, 18, 0, 0, 0, time.UTC)); got != "16 листопада, 20:00" {
		t.Fatalf("Date = %q", got)
	}
	if got := mails.Date(time.Date(2026, time.July, 1, 21, 5, 0, 0, time.UTC)); got != "2 липня, 00:05" {
		t.Fatalf("Date = %q", got)
	}
}

// ---- розклад ----------------------------------------------------------------------

func TestScheduleRunsDeadlineRemindersEveryQuarterHour(t *testing.T) {
	w := newAsgWorld(t)
	w.client.TravelTo(time.Date(2030, time.March, 4, 9, 0, 0, 0, time.UTC))
	w.issueDue("Дроби", w.client.Now().Add(72*time.Hour))

	w.client.TravelTo(time.Date(2030, time.March, 6, 13, 7, 0, 0, time.UTC))
	w.client.Command("schedule:run").AssertSuccessful()
	assertBells(t, w.client, models.EventDeadlineSoon, 0, w.a1)

	w.client.TravelTo(time.Date(2030, time.March, 6, 13, 15, 10, 0, time.UTC))
	w.client.Command("schedule:run").AssertSuccessful()
	assertBells(t, w.client, models.EventDeadlineSoon, 1, w.a1)
}
