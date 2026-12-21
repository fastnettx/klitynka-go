package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/access"
	"app/actions/puzzles"
	"app/models"
)

// Адмінка розділу G10: головоломки (створення, статус, рисунки, видалення чернетки) і
// бонусні заняття (список, поріг, «Проведено»).

func puzzlePayload(overrides values) values {
	payload := values{
		"title": "Сірники", "statement": "Скільки сірників треба прибрати?", "hint": "Не більше трьох.",
		"solution": "Досить двох.", "answer_type": "number", "answer_spec": values{"value": "2", "tolerance": 0},
		"difficulty": 2,
	}
	for key, value := range overrides {
		payload[key] = value
	}

	return payload
}

func adminPuzzlePath(puzzle models.Puzzle, suffix string) string {
	return fmt.Sprintf("/admin/puzzles/%d%s", puzzle.ID, suffix)
}

func TestAdminCreatesAPuzzleAsADraft(t *testing.T) {
	client := newProblemClient(t)
	admin := userWithRole(t, client, access.Admin)
	browser := as(client, admin).From("/admin/puzzles/create")

	browser.Get("/admin/puzzles/create").AssertOK().AssertInertia("Admin/Puzzles/Form").AssertProp("puzzle", nil)

	post(browser, "/admin/puzzles", values{"title": "", "answer_type": "text", "difficulty": 5}).
		AssertInvalid("title", "statement", "answer_type", "answer_spec", "difficulty")
	post(browser, "/admin/puzzles", puzzlePayload(values{"answer_spec": values{"value": "не число"}})).
		AssertInvalid("answer_spec.value")
	client.AssertDatabaseCount("puzzles", 0)

	res := post(browser, "/admin/puzzles", puzzlePayload(nil)).AssertOK().AssertInertia("Admin/Puzzles/Form").
		AssertProp("puzzle.title", "Сірники").
		AssertProp("puzzle.status", "draft").
		AssertProp("puzzle.answer_spec.value", "2").
		AssertProp("puzzle.hint", "Не більше трьох.").
		AssertProp("can.delete", true)
	id := res.Prop[int64]("puzzle.id")
	client.AssertDatabaseHas("puzzles", db.Values{"id": id, "created_by": admin.ID, "status": "draft", "published_at": nil})

	// Чернетки учень не бачить.
	student := userWithRole(t, client, access.Student)
	as(client, student).Get("/puzzles").AssertOK().AssertPropCount("puzzles", 0)
	as(client, student).Get(fmt.Sprintf("/puzzles/%d", id)).AssertNotFound()
}

func TestAdminUpdatesPublishesAndArchivesAPuzzle(t *testing.T) {
	client := newProblemClient(t)
	admin := userWithRole(t, client, access.Admin)
	puzzle := puzzleOf(t, client, func(p *models.Puzzle) { p.Status = models.PuzzleDraft; p.PublishedAt = nil })
	browser := as(client, admin).From(adminPuzzlePath(puzzle, "/edit"))
	status := func(to string) *webtest.Response {
		return put(browser, adminPuzzlePath(puzzle, "/status"), values{"status": to})
	}

	put(browser, adminPuzzlePath(puzzle, ""), puzzlePayload(values{"title": "Нова назва", "hint": " "})).
		AssertOK().AssertFlash("toast", "Зміни збережено").
		AssertProp("puzzle.title", "Нова назва").AssertProp("puzzle.hint", nil)

	// Чернетку в архів не можна; назад у чернетку — теж.
	status("archived").AssertFlash("error", "Publish the puzzle first or delete the draft.")
	status("nonsense").AssertInvalid("status")

	status("published").AssertOK().AssertFlash("toast", "Головоломку опубліковано").AssertProp("puzzle.status", "published")
	published, _ := model.Find[models.Puzzle](client.Context(), puzzle.ID)
	if published.PublishedAt == nil {
		t.Fatal("після публікації немає дати")
	}
	status("draft").AssertFlash("error", "A published puzzle cannot become a draft again.")

	status("archived").AssertOK().AssertProp("puzzle.status", "archived")
	status("published").AssertOK().AssertProp("puzzle.status", "published")
	again, _ := model.Find[models.Puzzle](client.Context(), puzzle.ID)
	if !again.PublishedAt.Equal(*published.PublishedAt) {
		t.Fatal("повернення з архіву змінило дату публікації")
	}
}

// Опубліковану головоломку теж можна змінити, зокрема відповідь: нові спроби
// перевіряються вже за новою, а зараховані розвʼязання лишаються.
func TestAdminEditsAPublishedPuzzle(t *testing.T) {
	client := newProblemClient(t)
	admin := userWithRole(t, client, access.Admin)
	solver := userWithRole(t, client, access.Student)
	student := userWithRole(t, client, access.Student)
	puzzle := puzzleOf(t, client)
	answerPuzzle(client, solver, puzzle, "4").AssertOK().AssertFlash("puzzle_result.correct", true)

	put(as(client, admin).From(adminPuzzlePath(puzzle, "/edit")), adminPuzzlePath(puzzle, ""),
		puzzlePayload(values{"title": "Виправлена", "answer_spec": values{"value": "7", "tolerance": 0}, "difficulty": 3})).
		AssertOK().AssertFlash("toast", "Зміни збережено").
		AssertProp("puzzle.title", "Виправлена").AssertProp("puzzle.status", "published")

	as(client, student).Get(puzzlePath(puzzle)).AssertOK().AssertProp("puzzle.title", "Виправлена")
	answerPuzzle(client, student, puzzle, "7").AssertOK().
		AssertFlash("puzzle_result.correct", true).AssertFlash("puzzle_result.stars", 3)
	// Хто розвʼязав раніше — зберігає свої зірки за старою складністю.
	client.AssertDatabaseHas("puzzle_solves", db.Values{"puzzle_id": puzzle.ID, "user_id": solver.ID, "stars": 2})
}

func TestOnlyADraftPuzzleCanBeDeleted(t *testing.T) {
	client := newProblemClient(t)
	admin := userWithRole(t, client, access.Admin)
	draft := puzzleOf(t, client, func(p *models.Puzzle) { p.Status = models.PuzzleDraft; p.PublishedAt = nil })
	published := puzzleOf(t, client)

	as(client, admin).From("/admin/puzzles").Delete(adminPuzzlePath(published, "")).AssertForbidden()
	client.AssertDatabaseHas("puzzles", db.Values{"id": published.ID})

	as(client, admin).From(adminPuzzlePath(draft, "/edit")).
		Upload(adminPuzzlePath(draft, "/figures"), nil, webtest.FakeImage("file", "a.png", 20, 10)).AssertValid()
	client.AssertDatabaseCount("attachments", 1)

	as(client, admin).From("/admin/puzzles").Delete(adminPuzzlePath(draft, "")).
		AssertOK().AssertInertia("Admin/Puzzles/Index").AssertFlash("toast", "Чернетку видалено")
	client.AssertDatabaseMissing("puzzles", db.Values{"id": draft.ID})
	client.AssertDatabaseCount("attachments", 0)
}

func TestPuzzleFiguresAreLimitedAndScoped(t *testing.T) {
	client := newProblemClient(t)
	admin := userWithRole(t, client, access.Admin)
	puzzle := puzzleOf(t, client)
	other := puzzleOf(t, client)
	browser := as(client, admin).From(adminPuzzlePath(puzzle, "/edit"))
	upload := func(name string) *webtest.Response {
		return browser.Upload(adminPuzzlePath(puzzle, "/figures"), nil, webtest.FakeImage("file", name, 20, 10))
	}

	for _, name := range []string{"a.png", "b.png", "c.png"} {
		upload(name).AssertValid()
	}
	upload("d.png").AssertInvalid("file")
	client.AssertDatabaseCount("attachments", 3)

	figure := latest[models.Attachment](t, client)
	// Рисунок чужої головоломки через цю адресу не видалити.
	browser.Delete(fmt.Sprintf("/admin/puzzles/%d/figures/%d", other.ID, figure.ID)).AssertInvalid("figure")
	client.AssertDatabaseCount("attachments", 3)
	browser.Delete(fmt.Sprintf("/admin/puzzles/%d/figures/%d", puzzle.ID, figure.ID)).AssertOK()
	client.AssertDatabaseCount("attachments", 2)

	// Учень бачить рисунки на сторінці головоломки.
	student := userWithRole(t, client, access.Student)
	as(client, student).Get(puzzlePath(puzzle)).AssertOK().AssertPropCount("puzzle.figures", 2)
}

func TestPuzzleAdminIsClosedToOthers(t *testing.T) {
	client := newProblemClient(t)
	puzzle := puzzleOf(t, client)
	bonus := models.BonusLesson{UserID: userWithRole(t, client, access.Student).ID, StarsThreshold: 50, EarnedAt: time.Now().UTC()}
	create(t, client, &bonus)

	for _, role := range []access.Role{access.Teacher, access.Student, access.Parent} {
		user := userWithRole(t, client, role)
		browser := as(client, user)
		browser.Get("/admin/puzzles").AssertForbidden()
		browser.Get("/admin/puzzles/create").AssertForbidden()
		browser.Get(adminPuzzlePath(puzzle, "/edit")).AssertForbidden()
		post(browser, "/admin/puzzles", puzzlePayload(nil)).AssertForbidden()
		put(browser, adminPuzzlePath(puzzle, ""), puzzlePayload(nil)).AssertForbidden()
		put(browser, adminPuzzlePath(puzzle, "/status"), values{"status": "archived"}).AssertForbidden()
		browser.Delete(adminPuzzlePath(puzzle, "")).AssertForbidden()
		browser.Upload(adminPuzzlePath(puzzle, "/figures"), nil, webtest.FakeImage("file", "a.png", 20, 10)).AssertForbidden()
		browser.Get("/admin/bonus-lessons").AssertForbidden()
		put(browser, "/admin/bonus-lessons/threshold", values{"threshold": 5}).AssertForbidden()
		post(browser, fmt.Sprintf("/admin/bonus-lessons/%d/redemption", bonus.ID), nil).AssertForbidden()
	}
	client.NewBrowser().Get("/admin/puzzles").AssertRedirect("/login")
	client.AssertDatabaseHas("puzzles", db.Values{"id": puzzle.ID, "status": "published", "title": puzzle.Title})
	client.AssertDatabaseHas("bonus_lessons", db.Values{"id": bonus.ID, "redeemed_at": nil})
}

func TestAdminPuzzleListShowsStats(t *testing.T) {
	client := newProblemClient(t)
	admin := userWithRole(t, client, access.Admin)
	student := userWithRole(t, client, access.Student)
	puzzle := puzzleOf(t, client)
	puzzleOf(t, client, func(p *models.Puzzle) {
		p.Title = "Чернетка"
		p.Status = models.PuzzleDraft
		p.PublishedAt = nil
	})
	answerPuzzle(client, student, puzzle, "4").AssertOK()

	as(client, admin).Get("/admin/puzzles").AssertOK().AssertInertia("Admin/Puzzles/Index").AssertPropCount("items", 2)
	as(client, admin).Get("/admin/puzzles?status=published").AssertOK().
		AssertPropCount("items", 1).
		AssertProp("items.0.id", puzzle.ID).
		AssertProp("items.0.solvers", 1).AssertProp("items.0.tried", 1).AssertProp("items.0.attempts", 1)
	as(client, admin).Get("/admin/puzzles?search=чернет").AssertOK().AssertPropCount("items", 1)
}

func TestAdminManagesBonusLessonsAndThreshold(t *testing.T) {
	client := newProblemClient(t)
	admin := userWithRole(t, client, access.Admin)
	student := userWithRole(t, client, access.Student)
	bonus := models.BonusLesson{UserID: student.ID, StarsThreshold: 50, EarnedAt: time.Now().UTC()}
	create(t, client, &bonus)
	browser := as(client, admin).From("/admin/bonus-lessons")

	browser.Get("/admin/bonus-lessons").AssertOK().AssertInertia("Admin/BonusLessons/Index").
		AssertProp("threshold", puzzles.DefaultThreshold).
		AssertPropCount("items", 1).
		AssertProp("items.0.student_email", student.Email).
		AssertProp("can.manage", true)

	for _, bad := range []any{3, -1, 20000, "багато", nil} {
		put(browser, "/admin/bonus-lessons/threshold", values{"threshold": bad}).AssertInvalid("threshold")
	}
	put(browser, "/admin/bonus-lessons/threshold", values{"threshold": 30}).AssertOK().
		AssertFlash("toast", "Поріг збережено").AssertProp("threshold", 30)
	put(browser, "/admin/bonus-lessons/threshold", values{"threshold": 0}).AssertOK().AssertProp("threshold", 0)

	post(browser, fmt.Sprintf("/admin/bonus-lessons/%d/redemption", bonus.ID), nil).AssertOK().
		AssertFlash("toast", "Заняття позначено проведеним")
	client.AssertDatabaseHas("bonus_lessons", db.Values{"id": bonus.ID, "redeemed_by": admin.ID})
	browser.Get("/admin/bonus-lessons?pending=1").AssertOK().AssertPropCount("items", 0)
}

func TestAdminTurnsThePuzzleSectionOffAndOn(t *testing.T) {
	client := newProblemClient(t)
	admin := userWithRole(t, client, access.Admin)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	student := studentIn(t, client, course, nil)
	puzzle := puzzleOf(t, client)
	leaderboard := coursePath(course, "/leaderboard")

	as(client, admin).Get("/admin/puzzles").AssertOK().AssertProp("enabled", true)
	as(client, student).Get("/dashboard").AssertOK().AssertProp("puzzles_enabled", true)

	// Лише той, хто може змінювати головоломки; значення обовʼязкове.
	put(as(client, teacher).From("/dashboard"), "/admin/puzzles/section", values{"enabled": false}).AssertForbidden()
	put(as(client, student).From("/dashboard"), "/admin/puzzles/section", values{"enabled": false}).AssertForbidden()
	if errs := fieldErrors(put(as(client, admin).From("/admin/puzzles"), "/admin/puzzles/section", values{})); len(errs["enabled"]) == 0 {
		t.Fatalf("очікувалась помилка поля enabled, а помилки: %v", errs)
	}

	put(as(client, admin).From("/admin/puzzles"), "/admin/puzzles/section", values{"enabled": false}).
		AssertOK().AssertFlash("toast", "Розділ вимкнено").AssertProp("enabled", false)

	// Учень: ні сторінок, ні відповіді, ні рейтингу, ні блоків на головній і в профілі.
	as(client, student).Get("/puzzles").AssertNotFound()
	as(client, student).Get(puzzlePath(puzzle)).AssertNotFound()
	answerPuzzle(client, student, puzzle, "4").AssertNotFound()
	client.AssertDatabaseCount("puzzle_attempts", 0)
	as(client, student).Get(leaderboard).AssertNotFound()
	as(client, student).Get("/dashboard").AssertOK().AssertProp("puzzles_enabled", false).AssertProp("puzzles", nil)
	as(client, student).Get("/profile").AssertOK().AssertProp("puzzles", nil)

	// Викладач головоломок не бачить, але рейтинг свого курсу лишається: там він
	// відмічає вже зароблені заняття. Адмінка працює далі.
	as(client, teacher).Get("/puzzles").AssertNotFound()
	as(client, teacher).Get(leaderboard).AssertOK()
	as(client, admin).Get("/admin/puzzles").AssertOK().AssertPropCount("items", 1)
	as(client, admin).Get(adminPuzzlePath(puzzle, "/edit")).AssertOK()

	put(as(client, admin).From("/admin/puzzles"), "/admin/puzzles/section", values{"enabled": true}).
		AssertOK().AssertFlash("toast", "Розділ увімкнено").AssertProp("enabled", true)
	as(client, student).Get("/puzzles").AssertOK().AssertPropCount("puzzles", 1)
	answerPuzzle(client, student, puzzle, "4").AssertOK().AssertFlash("puzzle_result.correct", true)
	as(client, student).Get(leaderboard).AssertOK()
}
