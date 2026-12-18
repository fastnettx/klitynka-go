package feature_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/access"
	"app/actions/notify"
	"app/mails"
	"app/models"
)

// Щотижневий лист батькам і сповіщення «привʼязано батьків» — частина ParentLinkApiTest
// PHP-версії, що стосується сповіщень. Привʼязки пишемо напряму в базу: код і
// привʼязку через HTTP перевіряють тести батьків.

var testKyiv = func() *time.Location {
	location, err := time.LoadLocation("Europe/Kyiv")
	if err != nil {
		panic(err)
	}

	return location
}()

// digestSundayEvening — найближча неділя після now, 18:30 за Києвом: лист уже має піти.
func digestSundayEvening(now time.Time) time.Time {
	local := now.In(testKyiv)
	days := (7 - int(local.Weekday())) % 7
	if days == 0 {
		days = 7
	}
	sunday := local.AddDate(0, 0, days)

	return time.Date(sunday.Year(), sunday.Month(), sunday.Day(), 18, 30, 0, 0, testKyiv).UTC()
}

func linkParent(t *testing.T, w *asgWorld, parent, child models.User) models.ParentLink {
	t.Helper()
	link := models.ParentLink{ParentID: &parent.ID, StudentID: child.ID, ConfirmedAt: new(w.client.Now())}
	create(t, w.client, &link)

	return link
}

func unlinkParent(t *testing.T, w *asgWorld, parent, child models.User) {
	t.Helper()
	if _, err := model.Query[models.ParentLink]().WhereEq("parent_id", parent.ID).WhereEq("student_id", child.ID).
		Delete(w.client.Context()); err != nil {
		t.Fatal(err)
	}
}

func (w *asgWorld) digest() {
	w.t.Helper()
	w.client.Command("notifications:parent-digest").AssertSuccessful()
}

func digestsTo(emails *mailtest.Fake, user models.User) []mails.ParentDigest {
	return mailsTo[mails.ParentDigest](emails, user)
}

func titles(items []mails.DigestItem) []string {
	out := []string{}
	for _, item := range items {
		out = append(out, item.Title)
	}

	return out
}

func TestWeeklyDigestListsGradesMissedWorkAndDeadlinesPerChild(t *testing.T) {
	w := newAsgWorld(t)
	emails := mailtest.New(w.client)
	parent := userWithRole(t, w.client, access.Parent)

	// Три дні до неділі: далі тест іде вперед на три дні — якраз до листа.
	w.client.TravelTo(digestSundayEvening(w.client.Now()).Add(-72 * time.Hour))
	w.issueDue("Пропущене", w.client.Now().Add(48*time.Hour))
	graded := w.published(w.teacher, values{"title": "Оцінене", "targets": asgTargets(false, []int64{w.groupA.ID}, nil)})
	linkParent(t, w, parent, w.a1)

	w.client.TravelTo(w.client.Now().Add(72 * time.Hour))
	if _, err := model.Query[models.Submission]().WhereEq("id", w.submissionOf(graded, w.a1).ID).Update(w.client.Context(), db.Values{
		"status": models.SubmissionGraded, "submitted_at": w.client.Now(), "graded_at": w.client.Now(), "grade_12": 12,
	}); err != nil {
		t.Fatal(err)
	}
	w.issueDue("Наступне", w.client.Now().Add(72*time.Hour))
	w.issueDue("Далеке", w.client.Now().Add(240*time.Hour))

	w.digest()

	sent := digestsTo(emails, parent)
	if len(sent) != 1 || len(sent[0].Children) != 1 {
		t.Fatalf("digests: %+v", sent)
	}
	child := sent[0].Children[0]
	if child.Name != w.a1.Name ||
		strings.Join(titles(child.Graded), ",") != "Оцінене" || child.Graded[0].Grade12 == nil || *child.Graded[0].Grade12 != 12 ||
		strings.Join(titles(child.Missed), ",") != "Пропущене" ||
		strings.Join(titles(child.Upcoming), ",") != "Наступне" {
		t.Fatalf("child summary: %+v", child)
	}
	for _, user := range []models.User{w.a1, w.a2, w.teacher} {
		if len(digestsTo(emails, user)) != 0 {
			t.Fatalf("user %d must not get a digest", user.ID)
		}
	}

	text := sent[0].DigestText()
	for _, want := range []string{"Оцінено: «Оцінене» (Алгебра 8 клас) — оцінка 12.", "Пропущено: «Пропущене» (Алгебра 8 клас), дедлайн був ", "«Наступне»"} {
		if !strings.Contains(text, want) {
			t.Errorf("digest lacks %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "Далеке") {
		t.Error("digest must not list next-week-plus deadlines")
	}
	if w.client.Find[models.User](parent.ID).ParentDigestSentAt == nil {
		t.Fatal("digest must be stamped")
	}
}

func TestWeeklyDigestRespectsSettingsAndSkipsEmptyWeeks(t *testing.T) {
	w := newAsgWorld(t)
	emails := mailtest.New(w.client)
	parent := userWithRole(t, w.client, access.Parent)
	quiet := userWithRole(t, w.client, access.Parent)
	w.client.TravelTo(digestSundayEvening(w.client.Now()))
	linkParent(t, w, parent, w.a1)
	linkParent(t, w, quiet, w.a2)

	// Нічого не сталося — листа немає.
	w.digest()
	emails.AssertNothingSent()

	w.client.TravelTo(w.client.Now().Add(7 * 24 * time.Hour))
	w.issueDue("Дроби", w.client.Now().Add(48*time.Hour))
	if _, err := model.Query[models.User]().WhereEq("id", parent.ID).Update(w.client.Context(), db.Values{
		"email_notifications": db.JSON[map[string]bool]{V: map[string]bool{"weekly_digest": false}},
	}); err != nil {
		t.Fatal(err)
	}

	w.digest()

	if len(digestsTo(emails, parent)) != 0 || len(digestsTo(emails, quiet)) != 1 {
		t.Fatal("muted parent must not get the digest, the other one must")
	}
}

func TestQueuedDigestSkipsChildrenUnlinkedBeforeItWasSent(t *testing.T) {
	w := newAsgWorld(t)
	emails := mailtest.New(w.client)
	ctx := w.client.Context()
	parent := userWithRole(t, w.client, access.Parent)
	w.client.TravelTo(digestSundayEvening(w.client.Now()))
	linkParent(t, w, parent, w.a1)
	linkParent(t, w, parent, w.a2)
	w.issueDue("Рівняння", w.client.Now().Add(48*time.Hour))

	w.digest()
	sent := digestsTo(emails, parent)
	if len(sent) != 1 || len(sent[0].Children) != 2 {
		t.Fatalf("digests: %+v", sent)
	}
	job := notify.SendParentDigest{ParentID: parent.ID, Children: sent[0].Children}

	// Поки лист чекав у черзі, одна дитина відвʼязала батьків — про неї в листі ні слова.
	unlinkParent(t, w, parent, w.a2)
	letter, err := job.Letter(ctx, &parent)
	if err != nil || letter == nil {
		t.Fatalf("letter: %v %v", letter, err)
	}
	if text := letter.DigestText(); !strings.Contains(text, w.a1.Name) || strings.Contains(text, w.a2.Name) {
		t.Fatalf("letter text:\n%s", text)
	}

	// Відвʼязали обоє — листа немає.
	unlinkParent(t, w, parent, w.a1)
	if letter, err := job.Letter(ctx, &parent); err != nil || letter != nil {
		t.Fatalf("letter after unlinking all: %v %v", letter, err)
	}
}

func TestWeeklyDigestGoesOnceAWeekAndCatchesUpAMissedSunday(t *testing.T) {
	w := newAsgWorld(t)
	emails := mailtest.New(w.client)
	parent := userWithRole(t, w.client, access.Parent)

	// Неділю пропустили (сервер лежав) — у понеділок лист іще надолужується.
	w.client.TravelTo(digestSundayEvening(w.client.Now()).Add(24 * time.Hour))
	linkParent(t, w, parent, w.a1)
	w.issueDue("Дроби", w.client.Now().Add(48*time.Hour))

	w.digest()
	w.digest()
	if len(digestsTo(emails, parent)) != 1 {
		t.Fatal("one digest a week")
	}

	// Четвер — пізно для минулого тижня й рано для наступного.
	w.client.TravelTo(w.client.Now().Add(72 * time.Hour))
	if _, err := model.Query[models.User]().WhereEq("id", parent.ID).Update(w.client.Context(), db.Values{"parent_digest_sent_at": nil}); err != nil {
		t.Fatal(err)
	}
	w.digest()
	if len(digestsTo(emails, parent)) != 1 {
		t.Fatal("no digest on Thursday")
	}

	// Наступна неділя — новий лист.
	w.client.TravelTo(digestSundayEvening(w.client.Now()))
	w.issueDue("Нове", w.client.Now().Add(48*time.Hour))
	w.digest()
	if len(digestsTo(emails, parent)) != 2 {
		t.Fatal("a new digest next Sunday")
	}
}

// Лист став у чергу, але SMTP так і не прийняв його: позначка знімається, і
// наступний щогодинний запуск збирає лист заново.
func TestWeeklyDigestIsRetriedWhenTheQueuedLetterFails(t *testing.T) {
	w := newAsgWorld(t)
	emails := mailtest.New(w.client)
	parent := userWithRole(t, w.client, access.Parent)
	w.client.TravelTo(digestSundayEvening(w.client.Now()))
	linkParent(t, w, parent, w.a1)
	w.issueDue("Дроби", w.client.Now().Add(48*time.Hour))

	w.digest()
	if w.client.Find[models.User](parent.ID).ParentDigestSentAt == nil {
		t.Fatal("digest must be stamped")
	}

	if err := (notify.SendParentDigest{ParentID: parent.ID}).Failed(w.client.Context(), errors.New("SMTP down")); err != nil {
		t.Fatal(err)
	}
	if w.client.Find[models.User](parent.ID).ParentDigestSentAt != nil {
		t.Fatal("failed digest must clear the stamp")
	}

	w.client.TravelTo(w.client.Now().Add(time.Hour))
	w.digest()
	if len(digestsTo(emails, parent)) != 2 {
		t.Fatal("digest must be sent again")
	}
}

func TestAccountWithoutTheParentRoleGetsNoDigest(t *testing.T) {
	w := newAsgWorld(t)
	emails := mailtest.New(w.client)
	parent := userWithRole(t, w.client, access.Parent)
	w.client.TravelTo(digestSundayEvening(w.client.Now()))
	w.issueDue("Дроби", w.client.Now().Add(48*time.Hour))
	linkParent(t, w, parent, w.a1)

	// Адмін змінив роль: привʼязка лишилась, але батьками акаунт уже не є.
	if err := access.Sync(w.client.Context(), parent.ID, []access.Role{access.Teacher}); err != nil {
		t.Fatal(err)
	}

	w.digest()
	if len(digestsTo(emails, parent)) != 0 {
		t.Fatal("non-parent must not get the digest")
	}
	if letter, err := (notify.SendParentDigest{ParentID: parent.ID, Children: []mails.DigestChild{{ID: w.a1.ID}}}).
		Letter(w.client.Context(), &parent); err != nil || letter != nil {
		t.Fatalf("queued letter for a non-parent: %v %v", letter, err)
	}
}

func TestScheduleSendsTheDigestOnSundayEveningKyivTime(t *testing.T) {
	w := newAsgWorld(t)
	emails := mailtest.New(w.client)
	parent := userWithRole(t, w.client, access.Parent)
	evening := digestSundayEvening(w.client.Now())
	w.client.TravelTo(evening.Add(-26 * time.Hour))
	linkParent(t, w, parent, w.a1)
	w.issueDue("Дроби", evening.Add(48*time.Hour))

	// Неділя 17:00 за Києвом — ще рано.
	w.client.TravelTo(evening.Add(-90*time.Minute + 10*time.Second))
	w.client.Command("schedule:run").AssertSuccessful()
	if len(digestsTo(emails, parent)) != 0 {
		t.Fatal("too early")
	}

	// 18:00 — пора.
	w.client.TravelTo(evening.Add(-30*time.Minute + 10*time.Second))
	w.client.Command("schedule:run").AssertSuccessful()
	if len(digestsTo(emails, parent)) != 1 {
		t.Fatal("digest at 18:00 Kyiv")
	}
}

func TestLatestDigestSlotIsTheLastSundayEveningInKyiv(t *testing.T) {
	// Неділя 13.12.2026, 18:00 за Києвом = 16:00 UTC (зимовий час).
	slot := time.Date(2026, time.December, 13, 16, 0, 0, 0, time.UTC)
	for _, now := range []time.Time{slot, slot.Add(time.Hour), slot.Add(6*24*time.Hour + 23*time.Hour)} {
		if got := notify.LatestDigestSlot(now); !got.Equal(slot) {
			t.Errorf("LatestDigestSlot(%s) = %s", now, got)
		}
	}
	if got := notify.LatestDigestSlot(slot.Add(-time.Second)); !got.Equal(slot.AddDate(0, 0, -7)) {
		t.Errorf("before the slot: %s", got)
	}
}

func TestChildLearnsAboutANewLink(t *testing.T) {
	w := newAsgWorld(t)
	emails := mailtest.New(w.client)
	parent := userWithRole(t, w.client, access.Parent)
	link := linkParent(t, w, parent, w.a1)

	notify.ParentLinked(w.client.Context(), link.ID)

	bells := bellsOf(t, w.client, w.a1, models.EventParentLinked)
	if len(bells) != 1 || bells[0]["event"] != "parent_linked" || dig(bells[0], "parent", "email") != parent.Email ||
		dig(bells[0], "parent", "name") != parent.Name || num(dig(bells[0], "parent", "id")) != parent.ID {
		t.Fatalf("child bell: %v", bells)
	}
	if got := mailsTo[mails.ParentLinked](emails, w.a1); len(got) != 1 || got[0].Email != parent.Email ||
		!strings.HasSuffix(got[0].URL, "/profile#parents") {
		t.Fatalf("child mail: %+v", got)
	}
	assertBells(t, w.client, models.EventParentLinked, 0, parent)
	if len(mailsTo[mails.ParentLinked](emails, parent)) != 0 {
		t.Fatal("parent must not be notified")
	}
}
