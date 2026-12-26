package feature_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/webtest"

	"app/access"
	"app/actions/notify"
	"app/actions/puzzles"
	"app/mails"
	"app/models"
)

// Розділ G10 «Цікаві задачі»: PHP-еталона немає, сценарії — з правил у
// docs/TUTORING_PLAN.md. Гонки (дві правильні відповіді водночас) тут не перевірити:
// кожен тест — в одній транзакції.

func puzzleOf(t *testing.T, client *laraveltest.Client, edit ...func(*models.Puzzle)) models.Puzzle {
	t.Helper()
	now := time.Now().UTC().Add(-time.Hour)
	hint, solution := "Порахуйте пальці.", "Два плюс два — чотири."
	puzzle := models.Puzzle{
		Title: "Скільки буде", Statement: "Скільки буде $2 + 2$?", Hint: &hint, Solution: &solution,
		AnswerType: models.AnswerNumber, AnswerSpec: db.JSON[json.RawMessage]{V: json.RawMessage(`{"value":"4","tolerance":"0"}`)},
		Difficulty: 2, Status: models.PuzzlePublished, PublishedAt: &now,
	}
	for _, e := range edit {
		e(&puzzle)
	}
	create(t, client, &puzzle)

	return puzzle
}

// puzzlePath — канонічна адреса сторінки (`/puzzles/15-nazva`); із суфіксом (відповіді) —
// коротка, за id.
func puzzlePath(puzzle models.Puzzle, suffix ...string) string {
	if len(suffix) == 0 {
		return puzzles.Path(puzzle.ID, puzzle.Title)
	}

	return fmt.Sprintf("/puzzles/%d", puzzle.ID) + strings.Join(suffix, "")
}

func answerPuzzle(client *laraveltest.Client, user models.User, puzzle models.Puzzle, value any) *webtest.Response {
	return post(as(client, user).From(puzzlePath(puzzle)), puzzlePath(puzzle, "/answers"), values{"value": value})
}

func starsOf(t *testing.T, client *laraveltest.Client, user models.User) int {
	t.Helper()
	summary, err := puzzles.SummaryOf(client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}

	return summary.Stars
}

func setThreshold(t *testing.T, client *laraveltest.Client, threshold int) {
	t.Helper()
	if err := puzzles.SetThreshold(client.Context(), threshold); err != nil {
		t.Fatal(err)
	}
}

// ---- список і доступ ---------------------------------------------------

func TestStudentSeesPublishedPuzzlesOnly(t *testing.T) {
	client := newProblemClient(t)
	student := userWithRole(t, client, access.Student)
	published := puzzleOf(t, client)
	puzzleOf(t, client, func(p *models.Puzzle) { p.Status = models.PuzzleDraft; p.PublishedAt = nil })
	puzzleOf(t, client, func(p *models.Puzzle) { p.Status = models.PuzzleArchived })

	res := as(client, student).Get("/puzzles").AssertOK().AssertInertia("Puzzles/Index").
		AssertPropCount("puzzles", 1).
		AssertProp("puzzles.0.id", published.ID).
		AssertProp("puzzles.0.is_solved", false).
		AssertProp("summary.stars", 0).
		AssertProp("can.solve", true)

	body := res.Body
	for _, secret := range []string{"answer_spec", "Порахуйте пальці", "Два плюс два"} {
		if strings.Contains(body, secret) {
			t.Fatalf("список головоломок видає %q", secret)
		}
	}
}

// Батьки (і будь-хто з акаунтом не учня) головоломку бачать, але не відповідають.
func TestParentsSeePuzzlesButCannotAnswer(t *testing.T) {
	client := newProblemClient(t)
	puzzle := puzzleOf(t, client)
	parent := userWithRole(t, client, access.Parent)

	as(client, parent).Get("/puzzles").AssertOK().AssertProp("can.solve", false).AssertProp("guest", false)
	as(client, parent).Get(puzzlePath(puzzle)).AssertOK().
		AssertProp("can.solve", false).
		AssertProp("puzzle.hint", nil).
		AssertProp("puzzle.solution", nil)
	answerPuzzle(client, parent, puzzle, "4").AssertForbidden()
	client.AssertDatabaseCount("puzzle_attempts", 0)
}

func TestDraftAndForeignArchivedPuzzlesAreNotFound(t *testing.T) {
	client := newProblemClient(t)
	student := userWithRole(t, client, access.Student)
	draft := puzzleOf(t, client, func(p *models.Puzzle) { p.Status = models.PuzzleDraft; p.PublishedAt = nil })
	archived := puzzleOf(t, client, func(p *models.Puzzle) { p.Status = models.PuzzleArchived })

	as(client, student).Get(puzzlePath(draft)).AssertNotFound()
	as(client, student).Get(puzzlePath(archived)).AssertNotFound()
	answerPuzzle(client, student, draft, "4").AssertNotFound()
}

// Викладач переглядає головоломку з підказкою й розвʼязком, але не відповідає.
func TestTeacherPreviewsButCannotAnswer(t *testing.T) {
	client := newProblemClient(t)
	teacher := userWithRole(t, client, access.Teacher)
	puzzle := puzzleOf(t, client)

	as(client, teacher).Get("/puzzles").AssertOK().AssertProp("can.solve", false).AssertProp("summary", nil)
	as(client, teacher).Get(puzzlePath(puzzle)).AssertOK().AssertInertia("Puzzles/Show").
		AssertProp("can.solve", false).
		AssertProp("puzzle.hint", "Порахуйте пальці.").
		AssertProp("puzzle.solution", "Два плюс два — чотири.")
	answerPuzzle(client, teacher, puzzle, "4").AssertForbidden()
	client.AssertDatabaseCount("puzzle_attempts", 0)
}

// ---- сторінка не видає відповіді ------------------------------------------

func TestPuzzlePageHidesAnswerHintAndSolutionUntilEarned(t *testing.T) {
	client := newProblemClient(t)
	student := userWithRole(t, client, access.Student)
	puzzle := puzzleOf(t, client, func(p *models.Puzzle) {
		p.AnswerType = models.AnswerChoice
		p.AnswerSpec = db.JSON[json.RawMessage]{V: json.RawMessage(`{"options":["три","чотири","пʼять"],"correct":1}`)}
	})

	res := as(client, student).Get(puzzlePath(puzzle)).AssertOK().AssertInertia("Puzzles/Show").
		AssertProp("puzzle.options", []string{"три", "чотири", "пʼять"}).
		AssertProp("puzzle.hint", nil).
		AssertProp("puzzle.solution", nil).
		AssertProp("state.is_solved", false).
		AssertProp("can.solve", true)
	for _, secret := range []string{"correct", "answer_spec", "Порахуйте пальці", "Два плюс два"} {
		if strings.Contains(res.Body, secret) {
			t.Fatalf("сторінка головоломки видає %q до відповіді", secret)
		}
	}

	// Після помилки — підказка, розвʼязку ще немає.
	answerPuzzle(client, student, puzzle, 0)
	res = as(client, student).Get(puzzlePath(puzzle)).AssertOK().
		AssertProp("puzzle.hint", "Порахуйте пальці.").
		AssertProp("puzzle.solution", nil).
		AssertProp("state.attempts", 1)
	if strings.Contains(res.Body, "Два плюс два") || strings.Contains(res.Body, `"correct":1`) {
		t.Fatal("сторінка видає розвʼязок після помилки")
	}
}

// ---- відповідь, зірки, пауза ------------------------------------------------

func TestCorrectAnswerGivesStarsOnce(t *testing.T) {
	client := newProblemClient(t)
	student := userWithRole(t, client, access.Student)
	puzzle := puzzleOf(t, client)

	answerPuzzle(client, student, puzzle, "4").AssertOK().AssertInertia("Puzzles/Show").
		AssertFlash("puzzle_result.correct", true).
		AssertFlash("puzzle_result.stars", 2).
		AssertProp("state.is_solved", true).
		AssertProp("state.stars", 2).
		AssertProp("puzzle.solution", "Два плюс два — чотири.")

	client.AssertDatabaseHas("puzzle_solves", db.Values{"puzzle_id": puzzle.ID, "user_id": student.ID, "stars": 2, "attempts_count": 1})
	client.AssertDatabaseHas("user_badges", db.Values{"user_id": student.ID, "badge": "first_puzzle"})

	// Повторна правильна відповідь нічого не додає.
	answerPuzzle(client, student, puzzle, "4").AssertOK().AssertFlash("puzzle_result.stars", 0)
	client.AssertDatabaseCount("puzzle_solves", 1)
	client.AssertDatabaseCount("puzzle_attempts", 1)
	if got := starsOf(t, client, student); got != 2 {
		t.Fatalf("зірок %d, а має бути 2", got)
	}
}

func TestWrongAnswerStartsACooldown(t *testing.T) {
	client := newProblemClient(t)
	student := userWithRole(t, client, access.Student)
	puzzle := puzzleOf(t, client)
	start := time.Now().UTC().Truncate(time.Second)
	client.TravelTo(start)

	answerPuzzle(client, student, puzzle, "5").AssertOK().
		AssertFlash("puzzle_result.correct", false).
		AssertProp("state.is_solved", false).
		AssertProp("state.attempts", 1).
		AssertProp("state.retry_in", 30)

	// Одразу — відмова, навіть із правильною відповіддю; спроба не записується.
	client.TravelTo(start.Add(10 * time.Second))
	res := answerPuzzle(client, student, puzzle, "4")
	if got := fieldErrors(res)["value"]; len(got) == 0 || got[0] != "Wait a little before the next attempt." {
		t.Fatalf("очікувалась пауза, а помилки: %v", fieldErrors(res))
	}
	client.AssertDatabaseCount("puzzle_attempts", 1)
	client.AssertDatabaseCount("puzzle_solves", 0)

	// Після паузи — можна; розвʼязано з другої спроби.
	client.TravelTo(start.Add(puzzles.Cooldown + time.Second))
	answerPuzzle(client, student, puzzle, "4").AssertOK().AssertFlash("puzzle_result.correct", true)
	client.AssertDatabaseHas("puzzle_solves", db.Values{"puzzle_id": puzzle.ID, "user_id": student.ID, "attempts_count": 2})
}

func TestPuzzleAnswerIsValidated(t *testing.T) {
	client := newProblemClient(t)
	student := userWithRole(t, client, access.Student)
	puzzle := puzzleOf(t, client)

	for name, body := range map[string]values{
		"немає значення": {},
		"порожнє":        {"value": "  "},
		"не рядок":       {"value": []int{1}},
	} {
		res := post(as(client, student).From(puzzlePath(puzzle)), puzzlePath(puzzle, "/answers"), body)
		if len(fieldErrors(res)["value"]) == 0 {
			t.Fatalf("%s: очікувалась помилка поля value", name)
		}
	}
	client.AssertDatabaseCount("puzzle_attempts", 0)
}

// Архівна головоломка лишається видною тому, хто розвʼязав; іншим — ні, і зірок
// за неї вже не дають.
func TestArchivedPuzzleStaysForSolversOnly(t *testing.T) {
	client := newProblemClient(t)
	solver := userWithRole(t, client, access.Student)
	other := userWithRole(t, client, access.Student)
	puzzle := puzzleOf(t, client)

	answerPuzzle(client, solver, puzzle, "4").AssertOK()
	if _, err := db.Table("puzzles").WhereEq("id", puzzle.ID).Update(client.Context(), db.Values{"status": models.PuzzleArchived}); err != nil {
		t.Fatal(err)
	}

	as(client, solver).Get(puzzlePath(puzzle)).AssertOK().AssertProp("puzzle.is_archived", true)
	as(client, solver).Get("/puzzles?show=solved").AssertOK().AssertPropCount("puzzles", 1)
	as(client, other).Get(puzzlePath(puzzle)).AssertNotFound()
	answerPuzzle(client, other, puzzle, "4").AssertNotFound()
	as(client, other).Get("/puzzles").AssertOK().AssertPropCount("puzzles", 0)
}

func TestPuzzleListFilters(t *testing.T) {
	client := newProblemClient(t)
	student := userWithRole(t, client, access.Student)
	easy := puzzleOf(t, client, func(p *models.Puzzle) { p.Difficulty = 1 })
	hard := puzzleOf(t, client, func(p *models.Puzzle) { p.Difficulty = 3 })
	answerPuzzle(client, student, easy, "4").AssertOK()

	list := func(query string) *webtest.Response { return as(client, student).Get("/puzzles" + query).AssertOK() }
	list("?show=solved").AssertPropCount("puzzles", 1).AssertProp("puzzles.0.id", easy.ID)
	list("?show=unsolved").AssertPropCount("puzzles", 1).AssertProp("puzzles.0.id", hard.ID)
	list("?difficulty=3").AssertPropCount("puzzles", 1).AssertProp("puzzles.0.id", hard.ID)
	list("?show=nonsense&difficulty=9").AssertPropCount("puzzles", 2)
}

// ---- відзнаки ----------------------------------------------------------------

func TestBadgesForFiveSolvedAndThreeStars(t *testing.T) {
	client := newProblemClient(t)
	student := userWithRole(t, client, access.Student)
	setThreshold(t, client, 0)

	for i := 0; i < 10; i++ {
		puzzle := puzzleOf(t, client, func(p *models.Puzzle) { p.Difficulty = 3 })
		answerPuzzle(client, student, puzzle, "4").AssertOK()
	}

	for _, badge := range []string{"first_puzzle", "solved_5", "solved_10", "first_try_10", "three_star_10"} {
		client.AssertDatabaseHas("user_badges", db.Values{"user_id": student.ID, "badge": badge})
	}
	client.AssertDatabaseMissing("user_badges", db.Values{"user_id": student.ID, "badge": "solved_25"})
	client.AssertDatabaseMissing("user_badges", db.Values{"user_id": student.ID, "badge": "streak_7"})
	client.AssertDatabaseCount("user_badges", 5)
}

func TestSevenDayStreakBadge(t *testing.T) {
	client := newProblemClient(t)
	student := userWithRole(t, client, access.Student)
	setThreshold(t, client, 0)
	// Полудень за Києвом, щоб доба не зсунулась через UTC.
	start := time.Date(2026, 11, 2, 10, 0, 0, 0, time.UTC)

	for day := 0; day < 7; day++ {
		client.TravelTo(start.AddDate(0, 0, day))
		puzzle := puzzleOf(t, client, func(p *models.Puzzle) { at := start.Add(-time.Hour); p.PublishedAt = &at })
		client.AssertDatabaseMissing("user_badges", db.Values{"user_id": student.ID, "badge": "streak_7"})
		answerPuzzle(client, student, puzzle, "4").AssertOK()
	}

	client.AssertDatabaseHas("user_badges", db.Values{"user_id": student.ID, "badge": "streak_7"})
}

func TestStreakBreaksOnAMissedDay(t *testing.T) {
	client := newProblemClient(t)
	student := userWithRole(t, client, access.Student)
	setThreshold(t, client, 0)
	start := time.Date(2026, 11, 2, 10, 0, 0, 0, time.UTC)

	for _, day := range []int{0, 1, 2, 4, 5, 6, 7} {
		client.TravelTo(start.AddDate(0, 0, day))
		puzzle := puzzleOf(t, client, func(p *models.Puzzle) { at := start.Add(-time.Hour); p.PublishedAt = &at })
		answerPuzzle(client, student, puzzle, "4").AssertOK()
	}

	client.AssertDatabaseMissing("user_badges", db.Values{"user_id": student.ID, "badge": "streak_7"})
}

// ---- бонусне заняття ----------------------------------------------------------

func TestBonusLessonIsEarnedAtTheThresholdAndRepeats(t *testing.T) {
	client := newProblemClient(t)
	student := userWithRole(t, client, access.Student)
	setThreshold(t, client, 5)

	solve := func(stars int16) *webtest.Response {
		puzzle := puzzleOf(t, client, func(p *models.Puzzle) { p.Difficulty = stars })
		return answerPuzzle(client, student, puzzle, "4").AssertOK()
	}

	solve(3).AssertFlash("puzzle_result.bonus_lesson", false)
	client.AssertDatabaseCount("bonus_lessons", 0)
	solve(3).AssertFlash("puzzle_result.bonus_lesson", true) // 6 зірок ≥ 5
	client.AssertDatabaseHas("bonus_lessons", db.Values{"user_id": student.ID, "stars_threshold": 5})
	solve(3) // 9 — до 10 ще одна
	client.AssertDatabaseCount("bonus_lessons", 1)
	solve(1).AssertFlash("puzzle_result.bonus_lesson", true) // 10
	client.AssertDatabaseHas("bonus_lessons", db.Values{"user_id": student.ID, "stars_threshold": 10})

	as(client, student).Get("/puzzles").AssertOK().
		AssertProp("bonus.threshold", 5).
		AssertProp("bonus.next_at", 15).
		AssertProp("bonus.remaining", 5).
		AssertPropCount("bonus.lessons", 2)
}

// Зменшений поріг не роздає кілька занять одразу, а вимкнений — жодного.
func TestLoweredThresholdGivesOneLessonAndZeroTurnsItOff(t *testing.T) {
	client := newProblemClient(t)
	student := userWithRole(t, client, access.Student)
	setThreshold(t, client, 0)

	solve := func() {
		puzzle := puzzleOf(t, client, func(p *models.Puzzle) { p.Difficulty = 3 })
		answerPuzzle(client, student, puzzle, "4").AssertOK()
	}
	for i := 0; i < 5; i++ {
		solve() // 15 зірок, бонус вимкнено
	}
	client.AssertDatabaseCount("bonus_lessons", 0)
	as(client, student).Get("/puzzles").AssertOK().AssertProp("bonus.threshold", 0)

	setThreshold(t, client, 5)
	solve() // 18 зірок: одне заняття з позначкою 15, а не три
	client.AssertDatabaseCount("bonus_lessons", 1)
	client.AssertDatabaseHas("bonus_lessons", db.Values{"user_id": student.ID, "stars_threshold": 15})
}

func TestTeacherOfTheStudentRedeemsABonusLesson(t *testing.T) {
	client := newProblemClient(t)
	teacher := userWithRole(t, client, access.Teacher)
	stranger := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	courseOf(t, client, stranger, "Чужий курс")
	student := studentIn(t, client, course, nil)
	classmate := studentIn(t, client, course, nil)
	setThreshold(t, client, 5)
	for i := 0; i < 2; i++ {
		puzzle := puzzleOf(t, client, func(p *models.Puzzle) { p.Difficulty = 3 })
		answerPuzzle(client, student, puzzle, "4").AssertOK()
	}
	bonus := latest[models.BonusLesson](t, client)
	path := fmt.Sprintf("/bonus-lessons/%d/redemption", bonus.ID)

	for _, user := range []models.User{student, classmate, stranger} {
		post(as(client, user), path, nil).AssertForbidden()
	}
	client.AssertDatabaseHas("bonus_lessons", db.Values{"id": bonus.ID, "redeemed_at": nil})

	post(as(client, teacher).From(coursePath(course, "/leaderboard")), path, nil).AssertOK().
		AssertFlash("toast", "Заняття позначено проведеним")
	client.AssertDatabaseHas("bonus_lessons", db.Values{"id": bonus.ID, "redeemed_by": teacher.ID})
}

func TestBonusLessonNotifiesTeachersAndAdmins(t *testing.T) {
	client := newProblemClient(t)
	teacher := userWithRole(t, client, access.Teacher)
	stranger := userWithRole(t, client, access.Teacher)
	admin := userWithRole(t, client, access.Admin)
	course := courseOf(t, client, teacher)
	courseOf(t, client, stranger, "Чужий курс")
	student := studentIn(t, client, course, nil)
	emails := mailtest.New(client)

	bonus := models.BonusLesson{UserID: student.ID, StarsThreshold: 50, EarnedAt: time.Now().UTC()}
	create(t, client, &bonus)
	notify.BonusLessonEarned(client.Context(), bonus.ID)

	for _, user := range []models.User{teacher, admin} {
		client.AssertDatabaseHas("notifications", db.Values{"notifiable_id": user.ID})
		if got := len(mailsTo[mails.BonusLessonEarned](emails, user)); got != 1 {
			t.Fatalf("листів %s: %d, а має бути 1", user.Email, got)
		}
	}
	client.AssertDatabaseMissing("notifications", db.Values{"notifiable_id": stranger.ID})
	client.AssertDatabaseMissing("notifications", db.Values{"notifiable_id": student.ID})
}

// ---- рейтинг курсу ---------------------------------------------------------------

func TestCourseLeaderboardRanksStudentsByStars(t *testing.T) {
	client := newProblemClient(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	first := studentIn(t, client, course, nil)
	second := studentIn(t, client, course, nil)
	idle := studentIn(t, client, course, nil)
	outsider := userWithRole(t, client, access.Student)
	setThreshold(t, client, 5)

	hard := puzzleOf(t, client, func(p *models.Puzzle) { p.Difficulty = 3 })
	easy := puzzleOf(t, client, func(p *models.Puzzle) { p.Difficulty = 1 })
	medium := puzzleOf(t, client)
	answerPuzzle(client, first, hard, "4").AssertOK()
	answerPuzzle(client, first, medium, "4").AssertOK()
	answerPuzzle(client, second, easy, "4").AssertOK()
	answerPuzzle(client, outsider, hard, "4").AssertOK()

	path := coursePath(course, "/leaderboard")
	res := as(client, second).Get(path).AssertOK().AssertInertia("Puzzles/Leaderboard").
		AssertPropCount("rows", 3).
		AssertProp("rows.0.user_id", first.ID).AssertProp("rows.0.stars", 5).AssertProp("rows.0.rank", 1).
		AssertProp("rows.1.user_id", second.ID).AssertProp("rows.1.stars", 1).AssertProp("rows.1.rank", 2).
		AssertProp("rows.2.user_id", idle.ID).AssertProp("rows.2.stars", 0).AssertProp("rows.2.rank", 3).
		AssertProp("me", second.ID).
		AssertProp("can.redeem", false).
		AssertProp("bonus_lessons", nil)
	// Учень не бачить пошти однокласників і чужих бонусних занять.
	if strings.Contains(res.Body, first.Email) {
		t.Fatal("рейтинг видає учневі пошту однокласника")
	}

	as(client, teacher).Get(path).AssertOK().AssertProp("can.redeem", true).
		AssertPropCount("bonus_lessons", 1).
		AssertProp("bonus_lessons.0.student_id", first.ID)

	as(client, outsider).Get(path).AssertForbidden()
	client.NewBrowser().Get(path).AssertRedirect("/login")
}
