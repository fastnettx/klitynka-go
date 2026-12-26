// Package puzzles — розділ «Цікаві задачі»: список головоломок із зірками й відзнаками
// та сторінка однієї головоломки. Розділ відкритий і гостю: його прогрес живе в сесії
// й переноситься в акаунт після входу учнем (ClaimGuest).
package puzzles

import (
	"fmt"
	"net/http"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/head/jsonld"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/puzzles"
	"app/models"
	"app/policies"
)

// Visitor — хто відкрив розділ: учень, персонал, інший акаунт (лише перегляд) чи гість.
type Visitor struct {
	// UserID — 0 у гостя.
	UserID int64
	Viewer policies.PuzzleViewer
	// Guest — прогрес гостя із сесії; nil, якщо людина увійшла.
	Guest puzzles.GuestProgress
}

// CanSolve — учень або гість.
func (v Visitor) CanSolve() bool { return v.Viewer.Solver || v.Guest != nil }

// Save кладе прогрес гостя назад у сесію.
func (v Visitor) Save(r *web.Request) {
	if v.Guest != nil {
		r.Session().Put(puzzles.GuestKey, v.Guest.Encode())
	}
}

// VisitorOf читає ролі того, хто увійшов, або прогрес гостя.
func VisitorOf(r *web.Request) (Visitor, error) {
	user := models.CurrentUser(r)
	if user == nil {
		raw, _ := r.Session().Value[string](puzzles.GuestKey)

		return Visitor{Guest: puzzles.DecodeGuest(raw)}, nil
	}

	viewer, err := policies.LoadPuzzleViewer(r, user.ID)

	return Visitor{UserID: user.ID, Viewer: viewer}, err
}

// Index — опубліковані головоломки з фільтрами з адреси. Учень бачить ще свої зірки,
// відзнаки й шлях до бонусного заняття; гість — зірки із сесії; решта — лише список.
func Index(r *web.Request) *web.Response {
	visitor, err := VisitorOf(r)
	if err != nil {
		return web.Fail(err)
	}

	query := r.URL.Query()
	difficulty, _ := strconv.Atoi(query.Get("difficulty"))
	filter := puzzles.NewFilter(query.Get("show"), difficulty)

	cards, err := cardsFor(r, visitor, filter)
	if err != nil {
		return web.Fail(err)
	}

	props := inertia.Props{
		"puzzles": cards,
		"filters": filter,
		"courses": []puzzles.CourseRef{},
		"can":     map[string]bool{"solve": visitor.CanSolve()},
		"guest":   visitor.Guest != nil,
		"summary": nil,
		"bonus":   nil,
	}
	switch {
	case visitor.Guest != nil:
		if props["summary"], err = puzzles.GuestSummary(r, visitor.Guest); err != nil {
			return web.Fail(err)
		}
	default:
		if props["courses"], err = puzzles.CoursesOf(r, visitor.UserID); err != nil {
			return web.Fail(err)
		}
	}
	if visitor.Viewer.Solver {
		summary, err := puzzles.SummaryOf(r, visitor.UserID)
		if err != nil {
			return web.Fail(err)
		}
		bonus, err := puzzles.BonusOf(r, visitor.UserID, summary.Stars)
		if err != nil {
			return web.Fail(err)
		}
		props["summary"], props["bonus"] = summary, bonus
	}

	// Відфільтрований список — та сама сторінка: у пошуку лишається одна адреса.
	if len(query) > 0 {
		head.Merge(r, head.Head{Canonical: head.CanonicalURL("/puzzles")})
	}

	return inertia.Render("Puzzles/Index", props)
}

// cardsFor — список для того, хто дивиться. У гостя «розвʼязано» відоме лише сесії,
// тож фільтр «розвʼязані / нерозвʼязані» накладається вже після запиту.
func cardsFor(r *web.Request, visitor Visitor, filter puzzles.Filter) ([]puzzles.Card, error) {
	if visitor.Guest == nil {
		return puzzles.Index(r, visitor.UserID, filter)
	}

	cards, err := puzzles.Index(r, 0, puzzles.Filter{Show: puzzles.ShowAll, Difficulty: filter.Difficulty})
	if err != nil {
		return nil, err
	}
	visitor.Guest.Mark(cards)
	if filter.Show == puzzles.ShowAll {
		return cards, nil
	}

	shown := []puzzles.Card{}
	for _, card := range cards {
		if card.IsSolved == (filter.Show == puzzles.ShowSolved) {
			shown = append(shown, card)
		}
	}

	return shown, nil
}

// Find — головоломка з {puzzle} (`15` або `15-nazva`), якщо людина може її відкрити:
// чернетка й чужа архівна — 404, ніби їх немає.
func Find(r *web.Request) (models.Puzzle, Visitor, puzzles.State, error) {
	visitor, err := VisitorOf(r)
	if err != nil {
		return models.Puzzle{}, visitor, puzzles.State{}, err
	}

	notFound := &web.Error{Status: http.StatusNotFound}
	id, ok := puzzles.IDFromRoute(r.PathValue("puzzle"))
	if !ok {
		return models.Puzzle{}, visitor, puzzles.State{}, notFound
	}
	puzzle, err := model.Find[models.Puzzle](r, id)
	if db.IsNotFound(err) {
		return puzzle, visitor, puzzles.State{}, notFound
	}
	if err != nil {
		return puzzle, visitor, puzzles.State{}, err
	}

	var state puzzles.State
	if visitor.Guest != nil {
		state = visitor.Guest.State(r, &puzzle)
	} else if state, err = puzzles.StateOf(r, puzzle.ID, visitor.UserID); err != nil {
		return puzzle, visitor, state, err
	}
	if !visitor.Viewer.CanOpen(&puzzle, state.IsSolved) {
		return puzzle, visitor, state, notFound
	}

	return puzzle, visitor, state, nil
}

// Show — умова й поле відповіді. Правильної відповіді в props немає; розвʼязок — лише
// після правильної відповіді, підказка — після першої спроби.
func Show(r *web.Request) *web.Response {
	puzzle, visitor, state, err := Find(r)
	if err != nil {
		return web.Fail(err)
	}
	// Одна адреса на головоломку: стара `/puzzles/15` і адреса зі старою назвою ведуть
	// на канонічну.
	path := puzzles.Path(puzzle.ID, puzzle.Title)
	if r.URL.Path != path {
		// no-cache: назву можуть змінити й повернути, а закешований браузером 301 у
		// обидва боки дав би нескінченне перенаправлення.
		return web.Redirect(path).WithStatus(http.StatusMovedPermanently).WithHeader("Cache-Control", "no-cache")
	}

	view, err := puzzles.Show(r, &puzzle, state, visitor.Viewer.Staff && !visitor.Viewer.Solver)
	if err != nil {
		return web.Fail(err)
	}
	next, err := nextFor(r, visitor, puzzle.ID)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, pageHead(&puzzle))

	return inertia.Render("Puzzles/Show", inertia.Props{
		"puzzle": view,
		"state":  state,
		"next":   next,
		"can":    map[string]bool{"solve": visitor.CanSolve() && !view.IsArchived},
		"guest":  visitor.Guest != nil,
	})
}

// nextFor — наступна нерозвʼязана головоломка.
func nextFor(r *web.Request, visitor Visitor, exceptID int64) (*puzzles.Card, error) {
	if visitor.Guest == nil {
		return puzzles.NextUnsolved(r, visitor.UserID, exceptID)
	}

	cards, err := cardsFor(r, visitor, puzzles.Filter{Show: puzzles.ShowUnsolved})
	if err != nil {
		return nil, err
	}
	for _, card := range cards {
		if card.ID != exceptID {
			return &card, nil
		}
	}

	return nil, nil
}

var difficultyNames = map[int16]string{1: "легка", 2: "середня", 3: "складна"}

// pageHead — заголовок, опис і розмітка сторінки головоломки для пошуку й соцмереж.
// Умови в описі немає: вона з формулами, а відповіді й розвʼязку там не може бути взагалі.
func pageHead(puzzle *models.Puzzle) head.Head {
	level := difficultyNames[puzzle.Difficulty]
	description := fmt.Sprintf(
		"Головоломка з математики «%s» (%s). Розвʼяжіть онлайн — відповідь перевіряється одразу, є підказка й пояснення.",
		puzzle.Title, level)

	page := head.Head{
		Title:       puzzle.Title + " — головоломка з математики",
		Description: description,
		Type:        "article",
		Schemas: []head.Schema{jsonld.Thing{
			"@type":                "LearningResource",
			"name":                 puzzle.Title,
			"description":          description,
			"inLanguage":           "uk",
			"learningResourceType": "Головоломка",
			"educationalLevel":     level,
			"isAccessibleForFree":  true,
			"about":                "Математика",
		}},
	}
	// Архівну бачать лише ті, хто її розвʼязав: у пошуку їй не місце.
	if puzzle.Status != models.PuzzlePublished {
		page.Robots = "noindex, nofollow"
	}

	return page
}

// Enabled закриває розділ, коли адміністратор його вимкнув: сторінки головоломок
// відповідають 404 усім, а керування лишається в адмінці. Рейтинг курсу закриває
// сам обробник leaderboards — він лишається тим, хто відмічає заняття проведеними.
type Enabled struct{}

func (Enabled) Handle(r *web.Request, next web.Next) *web.Response {
	enabled, err := puzzles.Enabled(r)
	if err != nil {
		return web.Fail(err)
	}
	if !enabled {
		return web.Fail(&web.Error{Status: http.StatusNotFound})
	}

	return next(r)
}

// ClaimGuest переносить розвʼязане гостем в акаунт, щойно людина з таким прогресом у
// сесії відкриває сторінку вже учнем. Акаунт без ролі (ще обирає «Хто ви?») прогрес
// не втрачає: він чекає в сесії. Викладачеві й адміністратору він не потрібен.
type ClaimGuest struct{}

func (ClaimGuest) Handle(r *web.Request, next web.Next) *web.Response {
	raw, ok := r.Session().Value[string](puzzles.GuestKey)
	user := models.CurrentUser(r)
	if !ok || user == nil || r.Method != http.MethodGet {
		return next(r)
	}

	viewer, err := policies.LoadPuzzleViewer(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if !viewer.Solver && !viewer.Staff {
		return next(r)
	}
	if !viewer.Solver {
		r.Session().Forget(puzzles.GuestKey)
		return next(r)
	}

	// Ключ прибираємо лише після вдалого перенесення: збій бази не має коштувати зірок.
	claimed, err := puzzles.Claim(r, user.ID, puzzles.DecodeGuest(raw))
	if err != nil {
		return web.Fail(err)
	}
	r.Session().Forget(puzzles.GuestKey)
	if claimed.Stars > 0 {
		inertia.Flash(r, "toast", fmt.Sprintf(
			"Зірки за головоломки, розвʼязані до входу, збережено в акаунті: +%d.", claimed.Stars))
	}

	return next(r)
}
