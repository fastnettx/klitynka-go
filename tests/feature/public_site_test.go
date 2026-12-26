package feature_test

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/access"
	"app/actions/puzzles"
	"app/database/factories"
	"app/models"
)

// Відкритий сайт (G11): метадані для пошуку, robots.txt, карта сайту й головоломки
// без реєстрації.

func guestAnswers(guest *laraveltest.Client, puzzle models.Puzzle, value any) *webtest.Response {
	return post(guest.From(puzzlePath(puzzle)), puzzlePath(puzzle, "/answers"), values{"value": value})
}

// ---- метадані ---------------------------------------------------------------

func TestPublicPagesAreIndexedAndCabinetIsNot(t *testing.T) {
	client := newProblemClient(t)
	puzzle := puzzleOf(t, client)
	student := userWithRole(t, client, access.Student)

	client.NewBrowser().Get("/").AssertOK().
		AssertTitle("Клітинка — репетитор з математики, алгебри й геометрії онлайн").
		AssertMeta("robots", "index, follow").
		AssertMeta("og:site_name", "Клітинка").
		AssertSchema("Organization").
		AssertSchema("FAQPage")
	client.NewBrowser().Get("/terms").AssertOK().AssertMeta("robots", "index, follow")
	client.NewBrowser().Get("/puzzles").AssertOK().
		AssertTitle("Цікаві задачі й головоломки з математики · Клітинка").
		AssertMeta("robots", "index, follow")
	client.NewBrowser().Get(puzzlePath(puzzle)).AssertOK().
		AssertTitle("Скільки буде — головоломка з математики · Клітинка").
		AssertMeta("robots", "index, follow").
		AssertSchema("LearningResource")

	client.NewBrowser().Get("/login").AssertOK().AssertMeta("robots", "noindex, nofollow")
	client.NewBrowser().Get("/register").AssertOK().AssertMeta("robots", "noindex, nofollow")
	as(client, student).Get("/dashboard").AssertOK().AssertMeta("robots", "noindex, nofollow")
}

// У розмітку для пошуковика йдуть лише питання з готовою відповіддю.
func TestLandingGivesFAQAndLatestPuzzles(t *testing.T) {
	client := newProblemClient(t)
	for range 4 {
		puzzleOf(t, client)
	}
	puzzleOf(t, client, func(p *models.Puzzle) { p.Status = models.PuzzleDraft; p.PublishedAt = nil })

	res := client.NewBrowser().Get("/").AssertOK().AssertInertia("Home").
		AssertPropCount("puzzles", 3).
		AssertPropCount("faq", 6)
	if body := res.Body; strings.Contains(body, `"acceptedAnswer":{"@type":"Answer","text":"[`) {
		t.Fatal("у розмітці FAQ є незаповнена відповідь")
	}

	if err := puzzles.SetEnabled(client.Context(), false); err != nil {
		t.Fatal(err)
	}
	client.NewBrowser().Get("/").AssertOK().AssertPropCount("puzzles", 0).AssertProp("puzzles_enabled", false)
}

func TestRobotsAndSitemap(t *testing.T) {
	client := newProblemClient(t)
	published := puzzleOf(t, client)
	draft := puzzleOf(t, client, func(p *models.Puzzle) {
		p.Title = "Чернетка"
		p.Status = models.PuzzleDraft
		p.PublishedAt = nil
	})
	archived := puzzleOf(t, client, func(p *models.Puzzle) { p.Title = "Архівна"; p.Status = models.PuzzleArchived })

	robots := client.NewBrowser().Get("/robots.txt").AssertOK().Body
	for _, want := range []string{"Disallow: /admin", "Disallow: /dashboard", "/sitemap.xml"} {
		if !strings.Contains(robots, want) {
			t.Fatalf("robots.txt без %q:\n%s", want, robots)
		}
	}
	if strings.Contains(robots, "Disallow: /puzzles") {
		t.Fatal("robots.txt закриває головоломки")
	}

	sitemap := client.NewBrowser().Get("/sitemap.xml").AssertOK().Body
	if !strings.Contains(sitemap, puzzlePath(published)+"</loc>") || !strings.Contains(sitemap, "/puzzles</loc>") {
		t.Fatalf("у карті сайту немає головоломок:\n%s", sitemap)
	}
	for _, hidden := range []models.Puzzle{draft, archived} {
		if strings.Contains(sitemap, puzzlePath(hidden)) {
			t.Fatalf("у карті сайту є %q", hidden.Title)
		}
	}
	if strings.Contains(sitemap, "/dashboard") || strings.Contains(sitemap, "/login") {
		t.Fatal("у карті сайту є закриті сторінки")
	}

	if err := puzzles.SetEnabled(client.Context(), false); err != nil {
		t.Fatal(err)
	}
	if off := client.NewBrowser().Get("/sitemap.xml").AssertOK().Body; strings.Contains(off, "/puzzles") {
		t.Fatal("вимкнений розділ лишився в карті сайту")
	}
}

// ---- адреса головоломки -----------------------------------------------------

func TestPuzzleSlug(t *testing.T) {
	cases := map[string]string{
		"Сума від 1 до 100":     "suma-vid-1-do-100",
		"  Їжак і ґудзик!  ":    "izhak-i-gudzyk",
		"Щука — 2/3 обʼєму":     "shchuka-2-3-obiemu",
		"???":                   "",
		"Triangle ABC, площа S": "triangle-abc-ploshcha-s",
	}
	for title, want := range cases {
		if got := puzzles.Slug(title); got != want {
			t.Errorf("Slug(%q) = %q, очікувалось %q", title, got, want)
		}
	}
	if got := puzzles.Path(7, "???"); got != "/puzzles/7" {
		t.Errorf("Path без slug = %q", got)
	}
}

func TestOldPuzzleAddressesRedirectToTheCanonicalOne(t *testing.T) {
	client := newProblemClient(t)
	puzzle := puzzleOf(t, client)
	canonical := puzzlePath(puzzle)

	client.NewBrowser().WithoutRedirects().Get(puzzlePath(puzzle, "")).AssertMovedPermanently().AssertRedirect(canonical)
	client.NewBrowser().WithoutRedirects().Get(puzzlePath(puzzle, "-stara-nazva")).AssertMovedPermanently().AssertRedirect(canonical)
	client.NewBrowser().Get("/puzzles/abc").AssertNotFound()
	client.NewBrowser().Get("/puzzles/999999").AssertNotFound()
}

// ---- гість ------------------------------------------------------------------

func TestGuestSeesPublishedPuzzlesWithoutAnswers(t *testing.T) {
	client := newProblemClient(t)
	puzzle := puzzleOf(t, client)
	draft := puzzleOf(t, client, func(p *models.Puzzle) { p.Status = models.PuzzleDraft; p.PublishedAt = nil })
	archived := puzzleOf(t, client, func(p *models.Puzzle) { p.Status = models.PuzzleArchived })

	guest := client.NewBrowser()
	guest.Get("/puzzles").AssertOK().AssertInertia("Puzzles/Index").
		AssertPropCount("puzzles", 1).
		AssertProp("guest", true).
		AssertProp("can.solve", true).
		AssertProp("summary.stars", 0).
		AssertProp("bonus", nil).
		AssertPropCount("courses", 0)

	res := guest.Get(puzzlePath(puzzle)).AssertOK().AssertInertia("Puzzles/Show").
		AssertProp("guest", true).
		AssertProp("can.solve", true).
		AssertProp("puzzle.hint", nil).
		AssertProp("puzzle.solution", nil)
	for _, secret := range []string{"Порахуйте пальці", "Два плюс два", `"tolerance"`, "answer_spec"} {
		if strings.Contains(res.Body, secret) {
			t.Fatalf("сторінка гостя видає %q", secret)
		}
	}

	guest.Get(puzzlePath(draft)).AssertNotFound()
	guest.Get(puzzlePath(archived)).AssertNotFound()
	guestAnswers(guest, draft, "4").AssertNotFound()
}

func TestGuestAnswersWithCooldownAndNothingIsStored(t *testing.T) {
	client := newProblemClient(t)
	puzzle := puzzleOf(t, client)
	start := time.Now().UTC().Truncate(time.Second)
	client.TravelTo(start)
	guest := client.NewBrowser()

	guestAnswers(guest, puzzle, "5").AssertOK().
		AssertFlash("puzzle_result.correct", false).
		AssertFlash("puzzle_result.guest", true).
		AssertProp("state.attempts", 1).
		AssertProp("state.retry_in", 30).
		AssertProp("puzzle.hint", "Порахуйте пальці.").
		AssertProp("puzzle.solution", nil)

	client.TravelTo(start.Add(10 * time.Second))
	res := guestAnswers(guest, puzzle, "4")
	if got := fieldErrors(res)["value"]; len(got) == 0 || got[0] != "Wait a little before the next attempt." {
		t.Fatalf("очікувалась пауза, а помилки: %v", fieldErrors(res))
	}

	client.TravelTo(start.Add(puzzles.Cooldown + time.Second))
	guestAnswers(guest, puzzle, "4").AssertOK().
		AssertFlash("puzzle_result.correct", true).
		AssertFlash("puzzle_result.stars", 2).
		AssertProp("state.is_solved", true).
		AssertProp("state.stars", 2).
		AssertProp("state.attempts", 2).
		AssertProp("puzzle.solution", "Два плюс два — чотири.")

	// Повторна правильна відповідь зірок не додає.
	guestAnswers(guest, puzzle, "4").AssertOK().AssertFlash("puzzle_result.stars", 0)
	guest.Get("/puzzles").AssertOK().AssertProp("summary.stars", 2).AssertProp("summary.solved", 1)
	guest.Get("/puzzles?show=solved").AssertOK().AssertPropCount("puzzles", 1)
	guest.Get("/puzzles?show=unsolved").AssertOK().AssertPropCount("puzzles", 0)

	// Інший гість починає з нуля; у базі — нічого.
	client.NewBrowser().Get("/puzzles").AssertOK().AssertProp("summary.stars", 0)
	client.AssertDatabaseCount("puzzle_attempts", 0)
	client.AssertDatabaseCount("puzzle_solves", 0)
}

func TestGuestAnswerIsValidatedAndClosedSectionIsNotFound(t *testing.T) {
	client := newProblemClient(t)
	puzzle := puzzleOf(t, client)
	guest := client.NewBrowser()

	post(guest.From(puzzlePath(puzzle)), puzzlePath(puzzle, "/answers"), values{}).AssertInvalid("value")

	if err := puzzles.SetEnabled(client.Context(), false); err != nil {
		t.Fatal(err)
	}
	guest.Get("/puzzles").AssertNotFound()
	guest.Get(puzzlePath(puzzle)).AssertNotFound()
	guestAnswers(guest, puzzle, "4").AssertNotFound()
}

// Пауза гостя тримається й за адресою: нова сесія (без куки) її не знімає.
func TestGuestCooldownSurvivesAFreshSession(t *testing.T) {
	client := newProblemClient(t)
	puzzle := puzzleOf(t, client)
	other := puzzleOf(t, client)
	start := time.Now().UTC().Truncate(time.Second)
	client.TravelTo(start)

	guestAnswers(client.NewBrowser(), puzzle, "5").AssertOK().AssertFlash("puzzle_result.correct", false)

	fresh := client.NewBrowser()
	res := guestAnswers(fresh, puzzle, "4")
	if got := fieldErrors(res)["value"]; len(got) == 0 || got[0] != "Wait a little before the next attempt." {
		t.Fatalf("очікувалась пауза для нової сесії, а помилки: %v", fieldErrors(res))
	}
	// Інша головоломка паузи не має.
	guestAnswers(fresh, other, "4").AssertOK().AssertFlash("puzzle_result.correct", true)

	client.TravelTo(start.Add(puzzles.Cooldown + time.Second))
	guestAnswers(fresh, puzzle, "4").AssertOK().AssertFlash("puzzle_result.correct", true)
}

// Вимкнений акаунт із живою сесією на відкритих сторінках головоломок теж виводиться.
func TestDeactivatedStudentCannotKeepSolving(t *testing.T) {
	client := newProblemClient(t)
	puzzle := puzzleOf(t, client)
	student := userWithRole(t, client, access.Student)
	// Адміністратор вимкнув акаунт, поки сесія учня ще жива.
	if _, err := db.Table("users").WhereEq("id", student.ID).Update(client.Context(), db.Values{"is_active": false}); err != nil {
		t.Fatal(err)
	}
	student = client.Find[models.User](student.ID)

	post(as(client, student).WithoutRedirects(), puzzlePath(puzzle, "/answers"), values{"value": "4"}).
		AssertRedirect("/login")
	client.AssertDatabaseCount("puzzle_solves", 0)
}

// ---- перенесення в акаунт ---------------------------------------------------

func TestGuestStarsMoveToTheStudentAccountOnce(t *testing.T) {
	client := newProblemClient(t)
	first := puzzleOf(t, client)
	second := puzzleOf(t, client, func(p *models.Puzzle) { p.Difficulty = 3 })
	gone := puzzleOf(t, client, func(p *models.Puzzle) { p.Difficulty = 1 })
	student := userWithRole(t, client, access.Student)
	start := time.Now().UTC().Truncate(time.Second)
	client.TravelTo(start)

	// В акаунті перша вже розвʼязана — за неї гостьові зірки не подвоюються.
	answerPuzzle(client, student, first, "4").AssertOK()

	guest := client.NewBrowser()
	guestAnswers(guest, first, "4").AssertOK()
	guestAnswers(guest, second, "5").AssertOK()
	client.TravelTo(start.Add(puzzles.Cooldown + time.Second))
	guestAnswers(guest, second, "4").AssertOK().AssertFlash("puzzle_result.correct", true)
	guestAnswers(guest, gone, "4").AssertOK().AssertFlash("puzzle_result.correct", true)
	// Поки гість реєструвався, головоломку прибрали в архів: зірок за неї немає.
	if _, err := db.Table("puzzles").WhereEq("id", gone.ID).Update(client.Context(), db.Values{"status": models.PuzzleArchived}); err != nil {
		t.Fatal(err)
	}

	guest = guest.ActingAs(&student)
	guest.Get("/puzzles").AssertOK().
		AssertProp("guest", false).
		AssertProp("summary.stars", 5).
		AssertProp("summary.solved", 2).
		AssertFlash("toast", "Зірки за головоломки, розвʼязані до входу, збережено в акаунті: +3.")
	client.AssertDatabaseHas("puzzle_solves", db.Values{"puzzle_id": second.ID, "user_id": student.ID, "stars": 3, "attempts_count": 2})
	client.AssertDatabaseCount("puzzle_solves", 2)

	// Повторне відкриття нічого не додає.
	guest.Get("/puzzles").AssertOK().AssertProp("summary.stars", 5).AssertFlashMissing("toast")
	guest.Get("/dashboard").AssertOK()
	client.AssertDatabaseCount("puzzle_solves", 2)
	if got := starsOf(t, client, student); got != 5 {
		t.Fatalf("зірок %d, очікувалось 5", got)
	}
}

// Перенесені зірки рахуються за звичайними правилами: відзнака й бонусне заняття.
func TestClaimedStarsGiveBadgesAndABonusLesson(t *testing.T) {
	client := newProblemClient(t)
	setThreshold(t, client, 5)
	student := userWithRole(t, client, access.Student)
	guest := client.NewBrowser()
	for range 3 {
		guestAnswers(guest, puzzleOf(t, client), "4").AssertOK()
	}

	guest = guest.ActingAs(&student)
	guest.Get("/dashboard").AssertOK()

	client.AssertDatabaseHas("user_badges", db.Values{"user_id": student.ID, "badge": "first_puzzle"})
	client.AssertDatabaseHas("bonus_lessons", db.Values{"user_id": student.ID, "stars_threshold": 5})
	client.AssertDatabaseCount("bonus_lessons", 1)
}

// Викладачеві гостьовий прогрес не переноситься; акаунт без ролі його не втрачає.
func TestGuestProgressIsOnlyForStudents(t *testing.T) {
	client := newProblemClient(t)
	puzzle := puzzleOf(t, client)
	teacher := userWithRole(t, client, access.Teacher)

	guest := client.NewBrowser()
	guestAnswers(guest, puzzle, "4").AssertOK()
	guest = guest.ActingAs(&teacher)
	guest.Get("/puzzles").AssertOK().AssertProp("summary", nil)
	client.AssertDatabaseCount("puzzle_solves", 0)

	// Новий акаунт ще без ролі: прогрес чекає в сесії, доки людина не стане учнем.
	seedAccess(t, client)
	newcomer := client.Create(factories.User)
	waiting := client.NewBrowser()
	guestAnswers(waiting, puzzle, "4").AssertOK()
	waiting = waiting.ActingAs(&newcomer)
	waiting.Get("/puzzles").AssertOK().AssertProp("can.solve", false)
	client.AssertDatabaseCount("puzzle_solves", 0)

	if err := access.Assign(client.Context(), newcomer.ID, access.Student); err != nil {
		t.Fatal(err)
	}
	waiting.Get("/puzzles").AssertOK().AssertProp("summary.stars", 2)
	client.AssertDatabaseHas("puzzle_solves", db.Values{"puzzle_id": puzzle.ID, "user_id": newcomer.ID})
}
