package feature_test

import (
	"fmt"
	"testing"

	"app/access"
	"app/database/factories"
	"app/models"
)

// Розбір результату й історія спроб НМТ (G14, етап В).

func TestNmtResultExplainsMistakes(t *testing.T) {
	w := newNmtTaking(t)
	numbers, functions, plane := w.topic("Числа"), w.topic("Функції"), w.topic("Планіметрія")
	// Тест уже опубліковано — теми ставимо, знявши його на хвилину.
	w.publish(w.exam, false).AssertValid()
	w.compose(w.exam, nmtItem(w.choice, 1, numbers), nmtItem(w.matching, 3, functions), nmtItem(w.short, 2, plane)).AssertValid()
	w.publish(w.exam, true).AssertValid()
	addFigure(t, w.client, w.admin, w.matching, "graph.png")

	// До «Функцій» є опублікований тематичний тест; «Числа» — лише прихований.
	drill := w.test(values{"title": "Функції: тест", "kind": "topic", "nmt_topic_id": functions})
	w.compose(drill, nmtItem(w.matching, 3, functions)).AssertValid()
	w.publish(drill, true).AssertValid()
	hidden := w.test(values{"title": "Числа: тест", "kind": "topic", "nmt_topic_id": numbers})
	w.compose(hidden, nmtItem(w.choice, 1, numbers)).AssertValid()

	_, browser := w.student()
	attempt := w.start(browser, true)
	answerNmt(browser, attempt, w.matching, []any{3, 2, nil}).AssertNoContent()
	answerNmt(browser, attempt, w.short, "42").AssertNoContent()

	page := finishNmt(browser, attempt).AssertInertia("Nmt/Result").
		AssertPropCount("result.topics", 3).
		AssertProp("result.topics.1.name", "Функції").AssertProp("result.topics.1.score", 1).AssertProp("result.topics.1.max_score", 3).
		// Найслабші першими; тема без помилок не потрапляє.
		AssertPropCount("result.review", 2).
		AssertProp("result.review.0.name", "Числа").AssertProp("result.review.0.test_id", nil).
		AssertProp("result.review.1.name", "Функції").AssertProp("result.review.1.test_id", drill.ID).
		AssertPropCount("result.problems", 3).
		AssertProp("result.problems.0.value", nil).AssertProp("result.problems.0.result", "incorrect").
		AssertProp("result.problems.0.correct_answer.correct", 1).AssertProp("result.problems.0.solution", "СЕКРЕТНИЙ РОЗВʼЯЗОК").
		AssertProp("result.problems.1.result", "partial").AssertProp("result.problems.1.earned", 1).
		AssertProp("result.problems.2.result", "correct").AssertProp("result.problems.2.value", "42")
	page.AssertPropCount(fmt.Sprintf("figures.%d", w.matching.ID), 1)

	// У тесті з однієї теми радити нічого, і сам себе він не радить.
	single := post(browser, pathf("/nmt/tests/%d/attempts", drill.ID), values{"with_timer": false}).Prop[int64]("attempt.id")
	finishNmt(browser, single).AssertPropCount("result.topics", 1).AssertPropCount("result.review", 0)
}

func TestNmtHistoryComparesAttemptsOfTheSameTest(t *testing.T) {
	w := newNmtTaking(t)
	_, browser := w.student()
	browser.Get("/nmt").AssertProp("can.history", true)
	browser.Get("/nmt/history").AssertInertia("Nmt/History").AssertPropCount("attempts", 0)

	first := w.start(browser, false)
	answerNmt(browser, first, w.short, "42").AssertNoContent()
	finishNmt(browser, first)
	second := w.start(browser, false)
	answerNmt(browser, second, w.short, "42").AssertNoContent()
	answerNmt(browser, second, w.matching, []any{3, 0, 1}).AssertNoContent()
	finishNmt(browser, second)
	// Незавершена й чужа в історію не потрапляють.
	w.start(browser, false)
	_, other := w.student()
	finishNmt(other, w.start(other, false))

	browser.Get("/nmt/history").AssertPropCount("attempts", 2).
		AssertProp("attempts.0.id", second).AssertProp("attempts.0.scaled_score", 180).AssertProp("attempts.0.score", 5).
		AssertProp("attempts.0.previous_scaled", 100).AssertProp("attempts.0.previous_score", 2).AssertProp("attempts.0.has_scale", true).
		AssertProp("attempts.1.id", first).AssertProp("attempts.1.previous_score", nil).AssertProp("attempts.1.previous_scaled", nil)
}

func TestWhoSeesNmtHistory(t *testing.T) {
	w := newNmtTaking(t)
	student, browser := w.student()
	attempt := w.start(browser, false)
	finishNmt(browser, attempt)

	// Власна сторінка — лише учневі.
	w.guest().WithoutRedirects().Get("/nmt/history").AssertRedirect("/login")
	for _, role := range []access.Role{access.Teacher, access.Parent, access.Admin} {
		as(w.client, userWithRole(t, w.client, role)).Get("/nmt/history").AssertForbidden()
	}

	teacher := userWithRole(t, w.client, access.Teacher)
	course := courseOf(t, w.client, teacher)
	mine, foreign := groupIn(t, w.client, course, "8-А", "NMTAAA", false), groupIn(t, w.client, course, "8-Б", "NMTBBB", false)
	studentIn(t, w.client, course, &mine, student)
	classmate := studentIn(t, w.client, course, &mine)
	card := coursePath(course, fmt.Sprintf("/students/%d", student.ID))

	as(w.client, teacher).Get(card).AssertPropCount("nmt", 1).AssertProp("nmt.0.id", attempt)
	as(w.client, teacher).Get(coursePath(course, fmt.Sprintf("/students/%d", classmate.ID))).AssertPropCount("nmt", 0)
	as(w.client, assistantIn(t, w.client, course, mine)).Get(card).AssertPropCount("nmt", 1)
	as(w.client, assistantIn(t, w.client, course, foreign)).Get(card).AssertNotFound()
	as(w.client, userWithRole(t, w.client, access.Teacher)).Get(card).AssertForbidden()

	// Батьки бачать дитину, навіть коли курсу немає, але розбір — лише сам учень.
	loner, own := w.student()
	finishNmt(own, w.start(own, false))
	parent := userWithRole(t, w.client, access.Parent)
	create(t, w.client, &models.ParentLink{ParentID: &parent.ID, StudentID: loner.ID, ConfirmedAt: new(w.client.Now())})
	home := as(w.client, parent)
	home.Get("/dashboard").AssertPropCount("child_nmt", 1)
	home.Get(fmt.Sprintf("/dashboard?child=%d", student.ID)).AssertForbidden()
	home.Get(pathf("/nmt/attempts/%d", attempt)).AssertNotFound()
	as(w.client, teacher).Get(pathf("/nmt/attempts/%d", attempt)).AssertNotFound()

	// Акаунт без ролі.
	newcomer := w.client.Create(factories.User)
	as(w.client, newcomer).Get("/nmt/history").AssertForbidden()
	// Увійшов після тесту: результат видно, а кнопки на закриту йому сторінку немає.
	guest := w.guest()
	taken := w.start(guest, false)
	finishNmt(guest, taken).AssertProp("can.history", false)
	guest.ActingAs(&newcomer).Get(pathf("/nmt/attempts/%d", taken)).AssertInertia("Nmt/Result").AssertProp("can.history", false)
	browser.Get(pathf("/nmt/attempts/%d", attempt)).AssertProp("can.history", true)

	// Вимкнений розділ зникає й тут.
	put(w.http, "/admin/nmt/section", values{"enabled": false}).AssertValid()
	browser.Get("/nmt/history").AssertNotFound()
	home.Get("/dashboard").AssertPropCount("child_nmt", 0)
	as(w.client, teacher).Get(card).AssertPropCount("nmt", 0)
}
