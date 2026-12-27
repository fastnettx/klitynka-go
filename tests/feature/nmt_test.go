package feature_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/access"
	"app/database/factories"
	"app/models"
)

// Проходження тестів НМТ (G14, етап Б): спроба, таймер, гість, перенесення в акаунт.

type nmtTaking struct {
	*nmtWorld
	exam                    models.NmtTest
	choice, matching, short models.Problem
}

// newNmtTaking — опублікований повний тест: вибір (1 бал), відповідність (3), число (2) і
// шкала 2–6 → 100–200.
func newNmtTaking(t *testing.T) *nmtTaking {
	t.Helper()
	w := &nmtTaking{nmtWorld: newNmtWorld(t)}
	add := func(kind models.AnswerType, spec string) models.Problem {
		return problemOf(t, w.client, w.admin, func(p *models.Problem) {
			p.Title, p.Solution = new("СЕКРЕТНА НАЗВА"), new("СЕКРЕТНИЙ РОЗВʼЯЗОК")
			p.AnswerType, p.AnswerSpec = kind, db.JSON[json.RawMessage]{V: json.RawMessage(spec)}
		})
	}
	w.choice = add(models.AnswerChoice, `{"options":["1","2","3"],"correct":1}`)
	w.matching = add(models.AnswerMatching, `{"rows":["а","б","в"],"options":["1","2","3","4"],"correct":[3,0,1]}`)
	w.short = add(models.AnswerNumber, `{"value":"42","tolerance":0}`)
	w.scale(2025, "2 100\n3 130\n4 150\n5 180\n6 200")
	w.exam = w.test(nil)
	w.compose(w.exam, nmtItem(w.choice, 1, nil), nmtItem(w.matching, 3, nil), nmtItem(w.short, 2, nil)).AssertValid()
	w.publish(w.exam, true).AssertValid()
	put(w.http, "/admin/nmt/section", values{"enabled": true}).AssertValid()

	return w
}

func (w *nmtTaking) student() (models.User, *laraveltest.Client) {
	student := userWithRole(w.t, w.client, access.Student)

	return student, as(w.client, student)
}

func (w *nmtTaking) guest() *laraveltest.Client { return w.client.NewBrowser() }

// start починає спробу й повертає її id.
func (w *nmtTaking) start(browser *laraveltest.Client, timer bool) int64 {
	w.t.Helper()

	return post(browser, pathf("/nmt/tests/%d/attempts", w.exam.ID), values{"with_timer": timer}).
		AssertOK().AssertInertia("Nmt/Attempt").Prop[int64]("attempt.id")
}

func answerNmt(browser *laraveltest.Client, attempt int64, problem models.Problem, value any) *webtest.Response {
	return browser.WithHeader("Accept", "application/json").
		PutBody(pathf("/nmt/attempts/%d/answers/%d", attempt, problem.ID), "application/json", encode(values{"value": value}))
}

func finishNmt(browser *laraveltest.Client, attempt int64) *webtest.Response {
	return post(browser, pathf("/nmt/attempts/%d/finish", attempt), nil)
}

func TestStudentTakesAnNmtTest(t *testing.T) {
	w := newNmtTaking(t)
	student, browser := w.student()

	browser.Get("/nmt").AssertInertia("Nmt/Index").AssertPropCount("tests", 1).
		AssertProp("tests.0.problems", 3).AssertProp("tests.0.points", 6).AssertProp("tests.0.best_score", nil)
	browser.Get(pathf("/nmt/tests/%d", w.exam.ID)).AssertInertia("Nmt/Test").AssertProp("can.take", true)

	attempt := w.start(browser, true)
	page := browser.Get(pathf("/nmt/attempts/%d", attempt)).AssertPropCount("attempt.problems", 3).
		AssertPropCount("attempt.problems.1.rows", 3).AssertPropCount("attempt.problems.1.options", 4)
	for _, secret := range []string{"СЕКРЕТН", `"correct"`, "answer_spec", `"solution"`, "tolerance"} {
		if strings.Contains(page.Body, secret) {
			t.Fatalf("відкрита спроба видає %q", secret)
		}
	}
	// Повторний «Почати» повертає ту саму спробу.
	if again := w.start(browser, false); again != attempt {
		t.Fatalf("друга спроба %d замість %d", again, attempt)
	}

	answerNmt(browser, attempt, w.choice, 0).AssertNoContent()
	answerNmt(browser, attempt, w.choice, 1).AssertNoContent()
	answerNmt(browser, attempt, w.matching, []any{3, 2, nil}).AssertNoContent()
	answerNmt(browser, attempt, w.short, "42").AssertNoContent()
	answerNmt(browser, attempt, w.choice, 9).AssertUnprocessable()
	browser.Get(pathf("/nmt/attempts/%d", attempt)).AssertProp("attempt.problems.0.value", 1).AssertProp("attempt.problems.2.value", "42")

	// 1 + 1 (один рядок із трьох) + 2 = 4 → 150 за шкалою.
	finishNmt(browser, attempt).AssertInertia("Nmt/Result").
		AssertProp("result.score", 4).AssertProp("result.max_score", 6).AssertProp("result.scaled_score", 150).AssertProp("guest", false)
	w.client.AssertDatabaseHas("nmt_attempts", map[string]any{"id": attempt, "user_id": student.ID, "scaled_score": 150}).
		AssertDatabaseHas("nmt_attempt_answers", map[string]any{"nmt_attempt_id": attempt, "problem_id": w.matching.ID, "result": "partial"})

	// Завершена спроба більше не міняється.
	res := answerNmt(browser, attempt, w.short, "1").AssertUnprocessable()
	if !strings.Contains(res.Body, "This attempt is already finished.") {
		t.Fatal(res.Body)
	}
	finishNmt(browser, attempt).AssertProp("result.score", 4)
	browser.Get("/nmt").AssertProp("tests.0.best_score", 4).AssertProp("tests.0.best_scaled", 150).AssertProp("tests.0.open_attempt_id", nil)

	// Нова спроба порожня; без відповідей — 0 балів і порога не подолано.
	second := w.start(browser, false)
	if second == attempt {
		t.Fatal("після завершення мала початися нова спроба")
	}
	finishNmt(browser, second).AssertProp("result.score", 0).AssertProp("result.scaled_score", nil).AssertProp("result.pass_score", 2)
	browser.Get("/nmt").AssertProp("tests.0.best_score", 4)
	w.client.AssertDatabaseCount("nmt_attempt_answers", 6)
}

func TestNmtTimeIsKeptByTheServer(t *testing.T) {
	w := newNmtTaking(t)
	_, browser := w.student()
	started := time.Now().UTC().Truncate(time.Second)
	browser.TravelTo(started)

	attempt := w.start(browser, true)
	browser.Get(pathf("/nmt/attempts/%d", attempt)).AssertProp("attempt.seconds_left", 3600)
	browser.TravelTo(started.Add(59 * time.Minute))
	answerNmt(browser, attempt, w.short, "42").AssertNoContent()
	browser.Get(pathf("/nmt/attempts/%d", attempt)).AssertProp("attempt.seconds_left", 60)
	// Таймер сторінки поспішив (годинник пристрою перевели) — спроба триває.
	post(browser, pathf("/nmt/attempts/%d/finish", attempt), values{"time_up": true}).
		AssertInertia("Nmt/Attempt").AssertProp("attempt.seconds_left", 60)
	// Остання відповідь ще в дорозі, коли час вийшов.
	browser.TravelTo(started.Add(time.Hour + 10*time.Second))
	answerNmt(browser, attempt, w.short, "42").AssertNoContent()

	browser.TravelTo(started.Add(time.Hour + 16*time.Second))
	res := answerNmt(browser, attempt, w.choice, 1).AssertUnprocessable()
	if !strings.Contains(res.Body, "The time is up.") {
		t.Fatal(res.Body)
	}
	// Учень повернувся пізніше: спроба закривається сама, із часом кінця тесту.
	browser.TravelTo(started.Add(3 * time.Hour))
	browser.Get(pathf("/nmt/attempts/%d", attempt)).AssertInertia("Nmt/Result").AssertProp("result.score", 2)
	saved := w.client.Find[models.NmtAttempt](attempt)
	if saved.FinishedAt == nil || !saved.FinishedAt.UTC().Equal(started.Add(time.Hour)) {
		t.Fatalf("завершено %v", saved.FinishedAt)
	}

	// Без таймера час не виходить.
	untimed := w.start(browser, false)
	browser.TravelTo(started.Add(48 * time.Hour))
	browser.Get(pathf("/nmt/attempts/%d", untimed)).AssertInertia("Nmt/Attempt").AssertProp("attempt.seconds_left", nil)
	answerNmt(browser, untimed, w.short, "42").AssertNoContent()
}

func TestExpiredNmtAttemptsAreFinishedBySchedule(t *testing.T) {
	w := newNmtTaking(t)
	_, first := w.student()
	_, second := w.student()
	_, third := w.student()
	expired, untimed, fresh := w.start(first, true), w.start(second, false), w.start(third, true)
	answerNmt(first, expired, w.choice, 1).AssertNoContent()
	if _, err := db.Exec(w.client.Context(), `update nmt_attempts set started_at = started_at - interval '61 minutes' where id in (?)`,
		db.In([]int64{expired, untimed})); err != nil {
		t.Fatal(err)
	}

	w.client.Command("nmt:finish-expired").AssertSuccessful()

	for id, finished := range map[int64]bool{expired: true, untimed: false, fresh: false} {
		if attempt := w.client.Find[models.NmtAttempt](id); (attempt.FinishedAt != nil) != finished {
			t.Fatalf("спроба %d: завершено %v, очікували %v", id, attempt.FinishedAt, finished)
		}
	}
	first.Get(pathf("/nmt/attempts/%d", expired)).AssertProp("result.score", 1)
}

func TestGuestTakesAnNmtTestAndKeepsItAfterSigningIn(t *testing.T) {
	w := newNmtTaking(t)
	guest := w.guest()
	guest.Get("/nmt").AssertOK().AssertProp("guest", true)
	attempt := w.start(guest, true)
	answerNmt(guest, attempt, w.short, "42").AssertNoContent()
	finishNmt(guest, attempt).AssertInertia("Nmt/Result").AssertProp("guest", true).AssertProp("result.scaled_score", 100)
	guest.Get("/nmt").AssertProp("tests.0.best_score", 2)
	// Ще одна, відкрита: після входу її можна продовжити.
	open := w.start(guest, false)

	// Інший гість чужої спроби не бачить.
	stranger := w.guest()
	stranger.Get(pathf("/nmt/attempts/%d", attempt)).AssertNotFound()
	w.start(stranger, false)
	stranger.Get(pathf("/nmt/attempts/%d", attempt)).AssertNotFound()

	student := userWithRole(t, w.client, access.Student)
	guest = guest.ActingAs(&student)
	guest.Get("/dashboard").AssertOK()
	w.client.AssertDatabaseHas("nmt_attempts", map[string]any{"id": attempt, "user_id": student.ID, "guest_key": nil})
	guest.Get(pathf("/nmt/attempts/%d", attempt)).AssertInertia("Nmt/Result").AssertProp("result.score", 2)
	guest.Get(pathf("/nmt/attempts/%d", open)).AssertInertia("Nmt/Attempt")
	answerNmt(guest, open, w.choice, 1).AssertNoContent()
}

// Бал рахується за шкалою, з якою спробу почали, — що б не сталося з нею потім.
func TestNmtAttemptKeepsItsScale(t *testing.T) {
	w := newNmtTaking(t)
	_, browser := w.student()
	attempt := w.start(browser, true)
	answerNmt(browser, attempt, w.short, "42").AssertNoContent()

	w.publish(w.exam, false).AssertValid()
	scale, err := db.Table("nmt_scales").Value[int64](w.client.Context(), "id")
	if err != nil {
		t.Fatal(err)
	}
	w.http.Delete(pathf("/admin/nmt/scales/%d", scale)).AssertValid()
	w.client.AssertDatabaseCount("nmt_scales", 0)

	finishNmt(browser, attempt).AssertProp("result.scaled_score", 100).AssertProp("result.pass_score", 2)
}

// Сесія гостя згасла, а кука з ключем — ні: спроба на місці.
func TestGuestNmtAttemptOutlivesTheSession(t *testing.T) {
	w := newNmtTaking(t)
	now := time.Now()
	guest := w.guest()
	guest.TravelTo(now)
	attempt := w.start(guest, false)
	guest.TravelTo(now.Add(26 * time.Hour))
	guest.Get(pathf("/nmt/attempts/%d", attempt)).AssertInertia("Nmt/Attempt")
	finishNmt(guest, attempt).AssertInertia("Nmt/Result")
}

// Акаунт без ролі ще обирає, хто він: спроба гостя чекає, і її видно й далі. Викладачеві
// вона не потрібна — в акаунт не переходить.
func TestGuestNmtAttemptWaitsForTheRole(t *testing.T) {
	w := newNmtTaking(t)
	guest := w.guest()
	attempt := w.start(guest, false)
	newcomer := w.client.Create(factories.User)
	browser := guest.ActingAs(&newcomer)
	browser.Get(pathf("/nmt/attempts/%d", attempt)).AssertInertia("Nmt/Attempt")
	answerNmt(browser, attempt, w.short, "42").AssertNoContent()
	w.client.AssertDatabaseHas("nmt_attempts", map[string]any{"id": attempt, "user_id": nil})

	if err := access.Assign(w.client.Context(), newcomer.ID, access.Teacher); err != nil {
		t.Fatal(err)
	}
	browser.Get("/nmt").AssertOK()
	browser.Get(pathf("/nmt/attempts/%d", attempt)).AssertNotFound()
	w.client.AssertDatabaseHas("nmt_attempts", map[string]any{"id": attempt, "user_id": nil})
}

func TestNmtAttemptBelongsToItsOwner(t *testing.T) {
	w := newNmtTaking(t)
	_, owner := w.student()
	attempt := w.start(owner, true)
	_, other := w.student()
	other = other.WithoutRedirects()

	for _, browser := range []*laraveltest.Client{other, w.guest().WithoutRedirects(), w.http.WithoutRedirects()} {
		browser.Get(pathf("/nmt/attempts/%d", attempt)).AssertNotFound()
		answerNmt(browser, attempt, w.choice, 1).AssertNotFound()
		finishNmt(browser, attempt).AssertNotFound()
	}
	if w.client.Find[models.NmtAttempt](attempt).FinishedAt != nil {
		t.Fatal("чужий завершив спробу")
	}

	// Задача не з цього тесту.
	foreign := problemOf(t, w.client, w.admin)
	answerNmt(owner, attempt, foreign, "1").AssertNotFound()
}

func TestWhoCanTakeNmtTests(t *testing.T) {
	w := newNmtTaking(t)
	path := pathf("/nmt/tests/%d", w.exam.ID)
	for _, role := range []access.Role{access.Teacher, access.Parent, access.Admin} {
		browser := as(w.client, userWithRole(t, w.client, role)).WithoutRedirects()
		browser.Get(path).AssertOK().AssertProp("can.take", false)
		post(browser, path+"/attempts", values{"with_timer": true}).AssertForbidden()
	}
	w.client.AssertDatabaseCount("nmt_attempts", 0)
}

func TestHiddenNmtTestsAndSection(t *testing.T) {
	w := newNmtTaking(t)
	_, browser := w.student()
	attempt := w.start(browser, false)

	// Тест сховали: почати не можна, а розпочате — завершити.
	w.publish(w.exam, false).AssertValid()
	browser.Get("/nmt").AssertPropCount("tests", 0)
	browser.Get(pathf("/nmt/tests/%d", w.exam.ID)).AssertNotFound()
	post(browser, pathf("/nmt/tests/%d/attempts", w.exam.ID), values{"with_timer": true}).AssertNotFound()
	answerNmt(browser, attempt, w.short, "42").AssertNoContent()
	finishNmt(browser, attempt).AssertProp("result.score", 2).AssertProp("result.is_available", false)

	put(w.http, "/admin/nmt/section", values{"enabled": false}).AssertValid()
	for _, path := range []string{"/nmt", pathf("/nmt/tests/%d", w.exam.ID), pathf("/nmt/attempts/%d", attempt)} {
		browser.Get(path).AssertNotFound()
	}
}
