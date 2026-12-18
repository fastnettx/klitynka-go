package feature_test

import (
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	"app/access"
	"app/database/factories"
	"app/models"
)

// Сценарії — з ProblemApiTest PHP-версії (і задачні випадки AssignmentApiTest). JSON
// відповіді API тут — props сторінок Problems/Index і Problems/Editor; 201/204 —
// редірект із флешем toast; 422 — помилки полів у сесії. Відмінності, задумані для
// Inertia: per_page немає (по 15), недійсні фільтри списку ігноруються, а не 422,
// бали й теги обовʼязкові й під час створення, `/api/problems/tags` — prop `tags`.

// ---- створення й типи відповіді -------------------------------------

func TestTeacherCreatesAProblem(t *testing.T) {
	client := newProblemClient(t)
	teacher := userWithRole(t, client, access.Teacher)

	res := post(as(client, teacher), "/problems", problemPayload(nil)).
		AssertOK().
		AssertInertia("Problems/Editor").
		AssertFlash("toast", "Задачу збережено. Тепер можна додати малюнки.").
		AssertProp("problem.title", "Рівняння з дробом").
		AssertProp("problem.subject", "algebra").
		AssertProp("problem.answer_type", "number").
		AssertProp("problem.answer_spec.value", "2").
		AssertProp("problem.default_points", 3).
		AssertProp("problem.difficulty", 2).
		AssertProp("problem.tags", []string{"рівняння", "дроби"}).
		AssertProp("problem.is_archived", false).
		AssertProp("problem.answer_locked", false).
		AssertProp("problem.figures", []any{})

	id := res.Prop[int64]("problem.id")
	res.AssertRedirect(fmt.Sprintf("/problems/%d", id))
	client.AssertDatabaseHas("problems", db.Values{"id": id, "owner_id": teacher.ID, "title": "Рівняння з дробом"})
}

// Назва, складність і розвʼязок необовʼязкові. Бали й теги форма шле завжди, тож,
// на відміну від PHP (де без них ставилися 1 і []), їх пропуск — помилка й тут.
func TestProblemTitleDifficultyAndSolutionAreOptional(t *testing.T) {
	client := newProblemClient(t)
	teacher := userWithRole(t, client, access.Teacher)

	post(as(client, teacher), "/problems", problemPayload(values{"title": "  ", "difficulty": nil, "tags": []string{}}, "solution")).
		AssertValid().
		AssertProp("problem.title", nil).
		AssertProp("problem.difficulty", nil).
		AssertProp("problem.solution", nil).
		AssertProp("problem.tags", []any{})

	post(as(client, teacher), "/problems", problemPayload(nil, "default_points", "tags")).
		AssertInvalid("default_points", "tags")
	post(as(client, teacher), "/problems", problemPayload(values{"default_points": nil})).
		AssertInvalid("default_points")

	client.AssertDatabaseCount("problems", 1)
}

func TestProblemTagsAreTrimmedAndDeduplicatedIgnoringCase(t *testing.T) {
	client := newProblemClient(t)
	teacher := userWithRole(t, client, access.Teacher)

	post(as(client, teacher), "/problems", problemPayload(values{"tags": []string{" Рівняння ", "рівняння", "дроби"}})).
		AssertValid().
		AssertProp("problem.tags", []string{"Рівняння", "дроби"})
}

func TestProblemTagsAreLimited(t *testing.T) {
	client := newProblemClient(t)
	teacher := userWithRole(t, client, access.Teacher)

	tags := make([]string, 11)
	for i := range tags {
		tags[i] = fmt.Sprintf("тег %d", i+1)
	}
	res := post(as(client, teacher), "/problems", problemPayload(values{"tags": tags}))
	assertOnlyMessage(t, res, "tags", "Use no more than 10 tags.")

	res = post(as(client, teacher), "/problems", problemPayload(values{"tags": []string{strings.Repeat("я", 31)}}))
	assertOnlyMessage(t, res, "tags.0", "A tag must be at most 30 characters.")

	client.AssertDatabaseCount("problems", 0)
}

func TestProblemRequiredFieldsAndRangesAreValidated(t *testing.T) {
	client := newProblemClient(t)
	teacher := userWithRole(t, client, access.Teacher)

	post(as(client, teacher), "/problems", values{"answer_type": "essay", "default_points": 0, "difficulty": 6}).
		AssertInvalid("subject", "statement", "answer_type", "answer_spec", "default_points", "difficulty", "tags")

	client.AssertDatabaseCount("problems", 0)
}

// Стандартні англійські тексти Laravel Go трохи інші, ніж у PHP: тест лише показує
// їх (go test -v), щоб звірити з таблицею перекладу resources/js/i18n/errors.uk.js.
func TestProblemDefaultValidationMessages(t *testing.T) {
	client := newProblemClient(t)
	teacher := userWithRole(t, client, access.Teacher)

	res := post(as(client, teacher), "/problems", problemPayload(values{
		"title":          strings.Repeat("я", 121),
		"subject":        "history",
		"statement":      "   ",
		"answer_spec":    nil,
		"default_points": 101,
		"difficulty":     0,
	})).AssertInvalid("title", "subject", "statement", "answer_spec", "default_points", "difficulty")

	errs := fieldErrors(res)
	for _, field := range []string{"title", "subject", "statement", "answer_spec", "default_points", "difficulty"} {
		t.Logf("%s: %q", field, errs[field])
	}
	assertOnlyMessage(t, res, "answer_spec", "The answer spec field must be an array.")
}

// Число, надіслане як JSON float, зберігається звичайними цифрами, а не 1e-07.
func TestNumberAnswerSentAsJSONFloatWithoutExponent(t *testing.T) {
	client := newProblemClient(t)
	teacher := userWithRole(t, client, access.Teacher)

	post(as(client, teacher), "/problems", problemPayload(values{"answer_spec": values{"value": 0.0000001}})).
		AssertValid().
		AssertProp("problem.answer_spec.value", "0.0000001")
}

func TestNumberAnswerAcceptsSchoolFormats(t *testing.T) {
	for name, c := range map[string]struct{ input, stored string }{
		"ціле": {"-2", "-2"},
		"десятковий дріб з комою":       {"0,75", "0,75"},
		"десятковий дріб з крапкою":     {"0.75", "0.75"},
		"звичайний дріб":                {"3/4", "3/4"},
		"пробіли й типографський мінус": {" − 3 / 4 ", "-3/4"},
	} {
		t.Run(name, func(t *testing.T) {
			client := newProblemClient(t)
			teacher := userWithRole(t, client, access.Teacher)

			post(as(client, teacher), "/problems", problemPayload(values{"answer_spec": values{"value": c.input, "tolerance": "0,01"}})).
				AssertValid().
				AssertProp("problem.answer_spec.value", c.stored).
				AssertProp("problem.answer_spec.tolerance", 0.01)
		})
	}
}

func TestInvalidNumberAnswerIsRejected(t *testing.T) {
	for name, c := range map[string]struct {
		spec values
		key  string
	}{
		"не число":          {values{"value": "два"}, "answer_spec.value"},
		"нуль у знаменнику": {values{"value": "1/0"}, "answer_spec.value"},
		"порожньо":          {values{"value": ""}, "answer_spec.value"},
		"відʼємна похибка":  {values{"value": "2", "tolerance": -1}, "answer_spec.tolerance"},
		"похибка не число":  {values{"value": "2", "tolerance": "трохи"}, "answer_spec.tolerance"},
	} {
		t.Run(name, func(t *testing.T) {
			client := newProblemClient(t)
			teacher := userWithRole(t, client, access.Teacher)

			post(as(client, teacher), "/problems", problemPayload(values{"answer_spec": c.spec})).AssertInvalid(c.key)
			client.AssertDatabaseCount("problems", 0)
		})
	}
}

func TestExpressionAnswer(t *testing.T) {
	client := newProblemClient(t)
	teacher := userWithRole(t, client, access.Teacher)

	post(as(client, teacher), "/problems", problemPayload(values{"answer_type": "expression", "answer_spec": values{"value": ` \sqrt{2}x^2 `}})).
		AssertValid().
		AssertProp("problem.answer_spec", values{"value": `\sqrt{2}x^2`})

	res := post(as(client, teacher), "/problems", problemPayload(values{"answer_type": "expression", "answer_spec": values{"value": "   "}}))
	assertOnlyMessage(t, res, "answer_spec.value", "Enter the correct expression.")
}

func TestChoiceAnswer(t *testing.T) {
	client := newProblemClient(t)
	teacher := userWithRole(t, client, access.Teacher)

	post(as(client, teacher), "/problems", problemPayload(values{
		"answer_type": "choice",
		"answer_spec": values{"options": []string{" 1 ", "2", "3"}, "correct": 1},
	})).
		AssertValid().
		AssertProp("problem.answer_spec", values{"options": []string{"1", "2", "3"}, "correct": 1})

	// У формулах регістр має зміст: $S$ і $s$ — різні варіанти.
	post(as(client, teacher), "/problems", problemPayload(values{
		"answer_type": "choice",
		"answer_spec": values{"options": []string{"$S$", "$s$"}, "correct": 0},
	})).AssertValid()

	client.AssertDatabaseCount("problems", 2)
}

func TestInvalidChoiceAnswerIsRejected(t *testing.T) {
	for name, c := range map[string]struct {
		spec         values
		key, message string
	}{
		"один варіант":            {values{"options": []string{"1"}, "correct": 0}, "answer_spec.options", "Add from 2 to 8 options."},
		"девʼять варіантів":       {values{"options": []int{1, 2, 3, 4, 5, 6, 7, 8, 9}, "correct": 0}, "answer_spec.options", "Add from 2 to 8 options."},
		"порожній варіант":        {values{"options": []string{"1", " "}, "correct": 0}, "answer_spec.options", "Every option needs text."},
		"однакові варіанти":       {values{"options": []string{"x", " x "}, "correct": 0}, "answer_spec.options", "Options must be different."},
		"правильний поза списком": {values{"options": []string{"1", "2"}, "correct": 2}, "answer_spec.correct", "Mark the correct option."},
		"правильний не вказано":   {values{"options": []string{"1", "2"}}, "answer_spec.correct", "Mark the correct option."},
	} {
		t.Run(name, func(t *testing.T) {
			client := newProblemClient(t)
			teacher := userWithRole(t, client, access.Teacher)

			res := post(as(client, teacher), "/problems", problemPayload(values{"answer_type": "choice", "answer_spec": c.spec}))
			assertOnlyMessage(t, res, c.key, c.message)
		})
	}
}

func TestMultiChoiceAnswer(t *testing.T) {
	client := newProblemClient(t)
	teacher := userWithRole(t, client, access.Teacher)

	post(as(client, teacher), "/problems", problemPayload(values{
		"answer_type": "multi_choice",
		"answer_spec": values{"options": []string{"a", "b", "c"}, "correct": []int{2, 0, 2}},
	})).
		AssertValid().
		AssertProp("problem.answer_spec.correct", []int{0, 2})

	res := post(as(client, teacher), "/problems", problemPayload(values{
		"answer_type": "multi_choice",
		"answer_spec": values{"options": []string{"a", "b"}, "correct": []int{}},
	}))
	assertOnlyMessage(t, res, "answer_spec.correct", "Mark at least one correct option.")
}

func TestTextAndFileAnswers(t *testing.T) {
	client := newProblemClient(t)
	teacher := userWithRole(t, client, access.Teacher)

	post(as(client, teacher), "/problems", problemPayload(values{"answer_type": "text", "answer_spec": values{"sample": " Кут прямий. "}})).
		AssertValid().
		AssertProp("problem.answer_spec", values{"sample": "Кут прямий."})

	post(as(client, teacher), "/problems", problemPayload(values{"answer_type": "text", "answer_spec": []any{}})).
		AssertValid().
		AssertProp("problem.answer_spec", values{"sample": nil})

	// Зайві поля відповіді не зберігаються: у задачі з файлом відповіді немає.
	id := post(as(client, teacher), "/problems", problemPayload(values{"answer_type": "file", "answer_spec": values{"value": "2"}})).
		AssertValid().
		AssertProp("problem.answer_spec", values{}).
		Prop[int64]("problem.id")

	stored, err := model.Find[models.Problem](client.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	var spec map[string]any
	if err := json.Unmarshal(stored.AnswerSpec.V, &spec); err != nil || len(spec) != 0 {
		t.Fatalf("stored answer_spec of a file problem = %s, want an empty object", stored.AnswerSpec.V)
	}
}

// ---- список і фільтри -----------------------------------------------

// problemIDs — id задач на сторінці банку за адресою path.
func problemIDs(t *testing.T, client *laraveltest.Client, teacher models.User, path string) []int64 {
	t.Helper()
	cards := as(client, teacher).Get(path).
		AssertOK().
		AssertInertia("Problems/Index").
		Prop[[]struct {
		ID int64 `json:"id"`
	}]("problems.data")
	ids := []int64{}
	for _, card := range cards {
		ids = append(ids, card.ID)
	}

	return ids
}

func TestProblemListShowsOnlyOwnActiveProblemsNewestFirst(t *testing.T) {
	client := newProblemClient(t)
	teacher := userWithRole(t, client, access.Teacher)
	other := userWithRole(t, client, access.Teacher)
	older := problemOf(t, client, teacher, func(p *models.Problem) { p.Title = new("Стара") })
	setCreatedAt(t, client, older, client.Now().Add(-24*time.Hour))
	newer := problemOf(t, client, teacher, func(p *models.Problem) { p.Title = new("Нова") })
	problemOf(t, client, teacher, func(p *models.Problem) { p.Title = new("В архіві"); p.ArchivedAt = new(client.Now()) })
	problemOf(t, client, other, func(p *models.Problem) { p.Title = new("Чужа") })

	as(client, teacher).Get("/problems").
		AssertOK().
		AssertInertia("Problems/Index").
		AssertProp("problems.total", 2).
		AssertProp("problems.data.0.id", newer.ID).
		AssertProp("problems.data.1.id", older.ID).
		AssertPropMissing("problems.data.0.answer_locked").
		AssertProp("filters.archived", false)

	as(client, teacher).Get("/problems?archived=1").
		AssertOK().
		AssertProp("problems.total", 1).
		AssertProp("problems.data.0.title", "В архіві").
		AssertProp("problems.data.0.is_archived", true).
		AssertProp("filters.archived", true)
}

func TestProblemListFilters(t *testing.T) {
	client := newProblemClient(t)
	teacher := userWithRole(t, client, access.Teacher)
	quadratic := problemOf(t, client, teacher, func(p *models.Problem) {
		p.Title = nil
		p.Statement = "Знайдіть корені квадратного рівняння."
		p.Subject = models.SubjectAlgebra
		p.Difficulty = new(int16(3))
		p.AnswerType = models.AnswerExpression
		p.AnswerSpec.V = json.RawMessage(`{"value":"x=1"}`)
		p.Tags.V = []string{"рівняння", "корені"}
	})
	triangle := problemOf(t, client, teacher, func(p *models.Problem) {
		p.Title = new("Трикутник")
		p.Statement = "Знайдіть кут."
		p.Subject = models.SubjectGeometry
		p.Difficulty = new(int16(1))
		p.Tags.V = []string{"кути"}
	})

	for query, want := range map[string][]int64{
		"search=" + url.QueryEscape("квадратного"): {quadratic.ID},
		"search=" + url.QueryEscape("Трикут"):      {triangle.ID},
		"search=" + url.QueryEscape("трикут"):      {triangle.ID},
		"subject=geometry":       {triangle.ID},
		"difficulty=3":           {quadratic.ID},
		"answer_type=expression": {quadratic.ID},
		"tags[]=" + url.QueryEscape("рівняння") + "&tags[]=" + url.QueryEscape("корені"): {quadratic.ID},
		"tags[]=" + url.QueryEscape("рівняння") + "&tags[]=" + url.QueryEscape("кути"):   {},
		"tag=" + url.QueryEscape("кути"): {triangle.ID},
	} {
		if got := problemIDs(t, client, teacher, "/problems?"+query); !slices.Equal(got, want) {
			t.Errorf("?%s: ids %v, want %v", query, got, want)
		}
	}

	as(client, teacher).Get("/problems?subject=geometry&difficulty=1&tags[]="+url.QueryEscape("кути")+"&search=+кут+").
		AssertProp("filters.subject", "geometry").
		AssertProp("filters.difficulty", 1).
		AssertProp("filters.tags", []string{"кути"}).
		AssertProp("filters.search", "кут").
		AssertProp("filters.answer_type", "")
}

func TestProblemSearchTreatsPercentAndUnderscoreAsText(t *testing.T) {
	client := newProblemClient(t)
	teacher := userWithRole(t, client, access.Teacher)
	percent := problemOf(t, client, teacher, func(p *models.Problem) {
		p.Title = new("Знижка 50%")
		p.Statement = "Обчисліть ціну."
	})
	problemOf(t, client, teacher, func(p *models.Problem) { p.Title = new("Число 500"); p.Statement = "Округліть." })
	index := problemOf(t, client, teacher, func(p *models.Problem) { p.Title = nil; p.Statement = "Знайдіть x_1 і x_2." })

	if got := problemIDs(t, client, teacher, "/problems?search="+url.QueryEscape("50%")); !slices.Equal(got, []int64{percent.ID}) {
		t.Errorf("search 50%%: %v", got)
	}
	if got := problemIDs(t, client, teacher, "/problems?search="+url.QueryEscape("_")); !slices.Equal(got, []int64{index.ID}) {
		t.Errorf("search _: %v", got)
	}
}

// У PHP недійсні фільтри давали 422. Адресу будує сама сторінка, тож тут недійсне
// значення просто не фільтрує й не потрапляє у filters.
func TestInvalidProblemListFiltersDoNotFilter(t *testing.T) {
	client := newProblemClient(t)
	teacher := userWithRole(t, client, access.Teacher)
	problemOf(t, client, teacher)
	problemOf(t, client, teacher, func(p *models.Problem) { p.Subject = models.SubjectGeometry; p.Difficulty = new(int16(5)) })

	as(client, teacher).Get("/problems?subject=history&difficulty=9&answer_type=essay&tags[]="+strings.Repeat("я", 31)).
		AssertOK().
		AssertValid().
		AssertProp("problems.total", 2).
		AssertProp("filters.subject", "").
		AssertProp("filters.answer_type", "").
		AssertPropMissing("filters.difficulty").
		AssertProp("filters.tags", []any{})
}

// per_page у PHP задавав клієнт; сторінка банку показує по 15. Сторінка за останньою
// — порожня, зі справжнім last_page, щоб сторінка сама перейшла на останню.
func TestProblemListIsPaginatedByFifteen(t *testing.T) {
	client := newProblemClient(t)
	teacher := userWithRole(t, client, access.Teacher)
	for range 16 {
		problemOf(t, client, teacher)
	}

	as(client, teacher).Get("/problems?per_page=1").
		AssertOK().
		AssertPropCount("problems.data", 15).
		AssertProp("problems.per_page", 15).
		AssertProp("problems.total", 16).
		AssertProp("problems.last_page", 2)
	as(client, teacher).Get("/problems?page=2").AssertOK().AssertPropCount("problems.data", 1)
	as(client, teacher).Get("/problems?page=5").
		AssertOK().
		AssertPropCount("problems.data", 0).
		AssertProp("problems.current_page", 5).
		AssertProp("problems.last_page", 2)
}

// Теги — prop `tags` банку й редактора: свої (активні й архівні) задачі, кожен раз.
func TestProblemTagsListOwnTagsOnceSorted(t *testing.T) {
	client := newProblemClient(t)
	teacher := userWithRole(t, client, access.Teacher)
	problemOf(t, client, teacher, func(p *models.Problem) { p.Tags.V = []string{"рівняння", "дроби"} })
	archived := problemOf(t, client, teacher, func(p *models.Problem) {
		p.Tags.V = []string{"дроби", "кути"}
		p.ArchivedAt = new(client.Now())
	})
	problemOf(t, client, userWithRole(t, client, access.Teacher), func(p *models.Problem) { p.Tags.V = []string{"чужий"} })
	want := []string{"дроби", "кути", "рівняння"}

	as(client, teacher).Get("/problems").AssertOK().AssertProp("tags", want)
	as(client, teacher).Get("/problems/create").AssertOK().AssertInertia("Problems/Editor").
		AssertProp("problem", nil).
		AssertProp("tags", want)
	as(client, teacher).Get(problemPath(archived)).AssertOK().AssertProp("tags", want)
}

func TestEveryProblemTagSpellingStaysReachableThroughTheFilter(t *testing.T) {
	client := newProblemClient(t)
	teacher := userWithRole(t, client, access.Teacher)
	upper := problemOf(t, client, teacher, func(p *models.Problem) { p.Tags.V = []string{"Рівняння"} })
	lower := problemOf(t, client, teacher, func(p *models.Problem) { p.Tags.V = []string{"рівняння"} })

	tags := as(client, teacher).Get("/problems").AssertOK().Prop[[]string]("tags")
	slices.Sort(tags)
	if !slices.Equal(tags, []string{"Рівняння", "рівняння"}) {
		t.Fatalf("tags = %v", tags)
	}

	for _, problem := range []models.Problem{upper, lower} {
		as(client, teacher).Get("/problems?tags[]="+url.QueryEscape(problem.Tags.V[0])).
			AssertOK().
			AssertProp("problems.data.0.id", problem.ID).
			AssertProp("problems.total", 1)
	}
}

// ---- перегляд, зміна, дублювання, архів --------------------------------

func TestOwnerViewsAndUpdatesAProblem(t *testing.T) {
	client := newProblemClient(t)
	teacher := userWithRole(t, client, access.Teacher)
	problem := problemOf(t, client, teacher)
	path := problemPath(problem)

	as(client, teacher).Get(path).
		AssertOK().
		AssertInertia("Problems/Editor").
		AssertProp("problem.id", problem.ID).
		AssertProp("problem.answer_locked", false)

	put(as(client, teacher).From(path), path, problemPayload(values{
		"answer_type": "choice",
		"answer_spec": values{"options": []string{"так", "ні"}, "correct": 0},
	})).
		AssertValid().
		AssertRedirect(path).
		AssertFlash("toast", "Зміни збережено").
		AssertProp("problem.answer_type", "choice").
		AssertProp("problem.answer_spec.options", []string{"так", "ні"}).
		AssertProp("problem.title", "Рівняння з дробом")

	put(as(client, teacher).From(path), path, problemPayload(values{"answer_spec": values{"value": "x"}})).
		AssertInvalid("answer_spec.value")

	// Редагування надсилає задачу цілком: пропущені бали й теги — помилка,
	// а не тихе скидання до 1 і порожнього списку.
	put(as(client, teacher).From(path), path, problemPayload(nil, "default_points", "tags")).
		AssertInvalid("default_points", "tags")

	client.AssertDatabaseHas("problems", db.Values{"id": problem.ID, "answer_type": "choice", "default_points": 3})
}

func TestMissingProblemIsNotFound(t *testing.T) {
	client := newProblemClient(t)
	teacher := userWithRole(t, client, access.Teacher)

	as(client, teacher).Get("/problems/999999999").AssertNotFound()
	put(as(client, teacher), "/problems/999999999", problemPayload(nil)).AssertNotFound()
}

func TestDuplicateCopiesEverythingIncludingFigures(t *testing.T) {
	client := newProblemClient(t)
	teacher := userWithRole(t, client, access.Teacher)
	problem := problemOf(t, client, teacher, func(p *models.Problem) {
		p.Title = new("Трикутник")
		p.Tags.V = []string{"кути"}
	})
	figure := addFigure(t, client, teacher, problem, "figure.png")
	post(as(client, teacher), problemPath(problem, "/archive"), nil).AssertValid()

	res := post(as(client, teacher), problemPath(problem, "/copies"), nil).
		AssertOK().
		AssertInertia("Problems/Editor").
		AssertFlash("toast", "Копію створено. Змініть її, як потрібно.").
		AssertProp("problem.title", "Трикутник (копія)").
		AssertProp("problem.tags", []string{"кути"}).
		AssertProp("problem.statement", problem.Statement).
		AssertProp("problem.answer_spec", values{"value": "2", "tolerance": 0}).
		AssertProp("problem.is_archived", false).
		AssertProp("problem.answer_locked", false).
		AssertPropCount("problem.figures", 1).
		AssertProp("problem.figures.0.name", "figure").
		AssertProp("problem.figures.0.file_name", "figure.png")

	copyID := res.Prop[int64]("problem.id")
	res.AssertRedirect(fmt.Sprintf("/problems/%d", copyID))
	if copyID == problem.ID {
		t.Fatal("the copy has the original's id")
	}
	if res.Prop[int64]("problem.figures.0.id") == figure.ID {
		t.Fatal("the copy shares the original's figure")
	}
	client.AssertDatabaseHas("problems", db.Values{"id": copyID, "owner_id": teacher.ID, "archived_at": nil})
	if n := figureCount(t, client, problem); n != 1 {
		t.Fatalf("figures of the original: %d", n)
	}

	copied := latest[models.Attachment](t, client)
	if copied.Path == figure.Path {
		t.Fatal("the copy points at the original's file")
	}
	client.Disk("media").AssertExists(figure.Path).AssertExists(copied.Path)
}

func TestDuplicateWithoutTitleStaysWithoutTitle(t *testing.T) {
	client := newProblemClient(t)
	teacher := userWithRole(t, client, access.Teacher)
	problem := problemOf(t, client, teacher, func(p *models.Problem) { p.Title = nil })

	post(as(client, teacher), problemPath(problem, "/copies"), nil).
		AssertValid().
		AssertProp("problem.title", nil)
}

// Копія — нова задача: у банку вона перша, а не на місці давнього оригіналу.
func TestDuplicateIsNewestInTheBank(t *testing.T) {
	client := newProblemClient(t)
	teacher := userWithRole(t, client, access.Teacher)
	original := problemOf(t, client, teacher, func(p *models.Problem) { p.Title = new("Давня") })
	setCreatedAt(t, client, original, time.Now().AddDate(0, -1, 0))
	problemOf(t, client, teacher, func(p *models.Problem) { p.Title = new("Свіжа") })

	post(as(client, teacher), problemPath(original, "/copies"), nil).AssertValid()

	as(client, teacher).Get("/problems").
		AssertInertia("Problems/Index").
		AssertProp("problems.data.0.title", "Давня (копія)").
		AssertProp("problems.data.2.title", "Давня")
}

// Назва копії разом із « (копія)» — не довша за 120 символів.
func TestDuplicateTitleIsCutToFitTheSuffix(t *testing.T) {
	client := newProblemClient(t)
	teacher := userWithRole(t, client, access.Teacher)
	problem := problemOf(t, client, teacher, func(p *models.Problem) { p.Title = new(strings.Repeat("я", 120)) })

	post(as(client, teacher), problemPath(problem, "/copies"), nil).
		AssertValid().
		AssertProp("problem.title", strings.Repeat("я", 112)+" (копія)")
}

func TestProblemArchiveRestoreAndDelete(t *testing.T) {
	client := newProblemClient(t)
	teacher := userWithRole(t, client, access.Teacher)
	problem := problemOf(t, client, teacher)
	figure := addFigure(t, client, teacher, problem, "figure.png")
	path := problemPath(problem)
	teacherAt := func() *laraveltest.Client { return as(client, teacher).From(path) }

	teacherAt().Delete(path).AssertInvalidMessage("problem", "Archive the problem first.")
	client.AssertDatabaseHas("problems", db.Values{"id": problem.ID})

	post(teacherAt(), path+"/archive", nil).
		AssertRedirect(path).
		AssertFlash("toast", "Задачу перенесено в архів").
		AssertProp("problem.is_archived", true)
	archivedAt := latest[models.Problem](t, client).ArchivedAt

	// Повторний архів нічого не змінює, навіть дату.
	client.Travel(time.Hour)
	post(teacherAt(), path+"/archive", nil).AssertValid().AssertProp("problem.is_archived", true)
	if again := latest[models.Problem](t, client).ArchivedAt; archivedAt == nil || again == nil || !again.Equal(*archivedAt) {
		t.Fatalf("archived_at changed from %v to %v", archivedAt, again)
	}

	teacherAt().Delete(path+"/archive").
		AssertFlash("toast", "Задачу повернуто з архіву").
		AssertProp("problem.is_archived", false)
	post(teacherAt(), path+"/archive", nil).AssertValid()

	as(client, teacher).From("/problems?archived=1").Delete(path).
		AssertValid().
		AssertRedirect("/problems?archived=1").
		AssertFlash("toast", "Задачу видалено")

	client.AssertDatabaseMissing("problems", db.Values{"id": problem.ID})
	client.AssertDatabaseMissing("attachments", db.Values{"id": figure.ID})
	client.AssertDatabaseCount("attachments", 0)
}

// ---- малюнки ---------------------------------------------------------

func TestOwnerUploadsAndDeletesFigures(t *testing.T) {
	client := newProblemClient(t)
	teacher := userWithRole(t, client, access.Teacher)
	problem := problemOf(t, client, teacher)
	path := problemPath(problem)

	as(client, teacher).From(path).
		Upload(path+"/figures", nil, webtest.FakeImage("file", "трикутник.png", 200, 100)).
		AssertValid().
		AssertRedirect(path).
		AssertFlashMissing("toast").
		AssertPropCount("problem.figures", 1).
		AssertProp("problem.figures.0.mime_type", "image/png").
		AssertProp("problem.figures.0.name", "трикутник").
		AssertProp("problem.figures.0.file_name", "трикутник.png")
	figure := latest[models.Attachment](t, client)
	client.Disk("media").AssertExists(figure.Path)

	as(client, teacher).Get(path).
		AssertPropCount("problem.figures", 1).
		AssertProp("problem.figures.0.id", figure.ID)

	as(client, teacher).From(path).Delete(fmt.Sprintf("%s/figures/%d", path, figure.ID)).
		AssertValid().
		AssertFlash("toast", "Малюнок видалено").
		AssertPropCount("problem.figures", 0)

	if n := figureCount(t, client, problem); n != 0 {
		t.Fatalf("figures left: %d", n)
	}
}

func TestFigureTypeAndSizeAreChecked(t *testing.T) {
	client := newProblemClient(t)
	teacher := userWithRole(t, client, access.Teacher)
	problem := problemOf(t, client, teacher)
	path := problemPath(problem, "/figures")
	upload := func(file webtest.File) *webtest.Response {
		return as(client, teacher).From(problemPath(problem)).Upload(path, nil, file)
	}

	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"><rect width="10" height="10"/></svg>`
	res := upload(webtest.File{Field: "file", Name: "figure.svg", Content: []byte(svg)})
	assertOnlyMessage(t, res, "file", "Upload a PNG, JPG or WebP image.")

	// Перейменований SVG теж не пройде: тип перевіряється за вмістом.
	res = upload(webtest.File{Field: "file", Name: "figure.png", Content: []byte(svg)})
	assertOnlyMessage(t, res, "file", "Upload a PNG, JPG or WebP image.")

	res = upload(webtest.File{Field: "file", Name: "figure.jpg", Content: jpegOf(t, 5121)})
	assertOnlyMessage(t, res, "file", "The image must be at most 5 MB.")

	res = upload(webtest.File{Field: "file", Name: "figure.webp", Content: webpBytes(t)}).
		AssertValid().
		AssertProp("problem.figures.0.mime_type", "image/webp")

	res = as(client, teacher).From(problemPath(problem)).Upload(path, url.Values{"other": {"x"}})
	t.Logf("file missing: %q", fieldErrors(res)["file"])
	res.AssertInvalid("file")

	if n := figureCount(t, client, problem); n != 1 {
		t.Fatalf("figures: %d", n)
	}
}

func TestAProblemHasAtMostThreeFigures(t *testing.T) {
	client := newProblemClient(t)
	teacher := userWithRole(t, client, access.Teacher)
	problem := problemOf(t, client, teacher)

	for i := range 3 {
		addFigure(t, client, teacher, problem, fmt.Sprintf("f%d.png", i+1))
	}

	res := as(client, teacher).From(problemPath(problem)).
		Upload(problemPath(problem, "/figures"), nil, webtest.FakeImage("file", "f4.png", 10, 10))
	assertOnlyMessage(t, res, "file", "A problem can have at most 3 images.")

	as(client, teacher).Get(problemPath(problem)).
		AssertPropCount("problem.figures", 3).
		AssertProp("problem.figures.0.file_name", "f1.png").
		AssertProp("problem.figures.2.file_name", "f3.png")

	// Файл четвертого рисунка вже був у сховищі до перевірки ліміту — його прибрано.
	if got := filesIn(t, client, fmt.Sprintf("figures/problem-%d", problem.ID)); got != 3 {
		t.Fatalf("files in storage = %d, want 3", got)
	}
}

// Ім'я файла від клієнта буває будь-якої довжини: зберігаємо обрізане, а не 500.
func TestLongFigureNameIsCutToTheColumn(t *testing.T) {
	client := newProblemClient(t)
	teacher := userWithRole(t, client, access.Teacher)
	problem := problemOf(t, client, teacher)

	figure := addFigure(t, client, teacher, problem, strings.Repeat("я", 300)+".png")

	if got := utf8.RuneCountInString(figure.OriginalName); got != 255 {
		t.Fatalf("original_name has %d characters, want 255", got)
	}
}

func filesIn(t *testing.T, client *laraveltest.Client, dir string) int {
	t.Helper()
	count := 0
	for _, err := range storage.Use("media").Files(client.Context(), dir) {
		if err != nil {
			t.Fatal(err)
		}
		count++
	}

	return count
}

func TestFigureOfAnotherProblemCannotBeDeletedThroughOwnProblem(t *testing.T) {
	client := newProblemClient(t)
	teacher := userWithRole(t, client, access.Teacher)
	own := problemOf(t, client, teacher)
	stranger := userWithRole(t, client, access.Teacher)
	foreign := problemOf(t, client, stranger)
	figure := addFigure(t, client, stranger, foreign, "figure.png")

	res := as(client, teacher).From(problemPath(own)).Delete(fmt.Sprintf("%s/figures/%d", problemPath(own), figure.ID))
	assertOnlyMessage(t, res, "figure", "This image does not belong to the problem.")

	as(client, teacher).Delete(fmt.Sprintf("%s/figures/999999999", problemPath(own))).AssertNotFound()

	if n := figureCount(t, client, foreign); n != 1 {
		t.Fatalf("figures of the foreign problem: %d", n)
	}
}

// ---- доступ ----------------------------------------------------------

func TestAnotherTeacherCannotTouchAProblem(t *testing.T) {
	client := newProblemClient(t)
	teacher := userWithRole(t, client, access.Teacher)
	problem := problemOf(t, client, teacher)
	figure := addFigure(t, client, teacher, problem, "figure.png")
	other := as(client, userWithRole(t, client, access.Teacher))
	path := problemPath(problem)

	other.Get(path).AssertForbidden()
	put(other, path, problemPayload(nil)).AssertForbidden()
	post(other, path+"/copies", nil).AssertForbidden()
	post(other, path+"/archive", nil).AssertForbidden()
	other.Delete(path + "/archive").AssertForbidden()
	other.Delete(path).AssertForbidden()
	other.Upload(path+"/figures", nil, webtest.FakeImage("file", "x.png", 10, 10)).AssertForbidden()
	other.Delete(fmt.Sprintf("%s/figures/%d", path, figure.ID)).AssertForbidden()

	client.AssertDatabaseHas("problems", db.Values{"id": problem.ID, "archived_at": nil, "title": "Задача"})
	client.AssertDatabaseCount("problems", 1)
	if n := figureCount(t, client, problem); n != 1 {
		t.Fatalf("figures: %d", n)
	}
}

func TestAdminCanViewAndFixAnyProblemButNotDuplicateIntoOwnBank(t *testing.T) {
	client := newProblemClient(t)
	teacher := userWithRole(t, client, access.Teacher)
	problem := problemOf(t, client, teacher)
	admin := as(client, userWithRole(t, client, access.Admin))
	path := problemPath(problem)

	admin.Get(path).AssertOK().AssertInertia("Problems/Editor")
	put(admin.From(path), path, problemPayload(values{"title": "Виправлено"})).AssertValid().AssertProp("problem.title", "Виправлено")
	post(admin, path+"/copies", nil).AssertForbidden()

	client.AssertDatabaseHas("problems", db.Values{"id": problem.ID, "owner_id": teacher.ID, "title": "Виправлено"})
	client.AssertDatabaseCount("problems", 1)

	// Список — завжди свій банк, навіть в адміністратора.
	admin.Get("/problems").AssertOK().AssertProp("problems.total", 0)
}

// Без ролі — викладач, чия заявка на розгляді: кабінету, а з ним і банку, ще немає.
func TestOnlyConfirmedTeachersHaveABank(t *testing.T) {
	client := newProblemClient(t)

	for _, role := range []access.Role{access.Student, access.Parent} {
		user := as(client, userWithRole(t, client, role))
		user.Get("/problems").AssertForbidden()
		user.Get("/problems/create").AssertForbidden()
		post(user, "/problems", problemPayload(nil)).AssertForbidden()
	}

	newcomer := as(client, client.Create(factories.User))
	newcomer.Get("/problems").AssertRedirect("/onboarding")
	post(newcomer, "/problems", problemPayload(nil)).AssertRedirect("/onboarding")

	client.AssertDatabaseCount("problems", 0)
}

func TestGuestIsSentToLoginFromTheBank(t *testing.T) {
	client := newProblemClient(t)

	client.Get("/problems").AssertRedirect("/login")
}

// ---- задача в завданнях (з AssignmentApiTest) ----------------------------

// Відповідь задачі з виданого завдання не змінюється: оцінки вже зданих робіт
// перестали б збігатися. Умову виправити можна.
func TestAnswerOfAProblemInAnIssuedAssignmentIsLocked(t *testing.T) {
	const locked = "This problem is already in an issued assignment, so its answer cannot be changed. Duplicate it and change the copy."
	for _, status := range []models.AssignmentStatus{models.AssignmentPublished, models.AssignmentClosed} {
		t.Run(string(status), func(t *testing.T) {
			client := newProblemClient(t)
			teacher := userWithRole(t, client, access.Teacher)
			problem := problemOf(t, client, teacher)
			assignmentWith(t, client, courseOf(t, client, teacher), status, problem)
			path := problemPath(problem)

			as(client, teacher).Get(path).AssertOK().AssertProp("problem.answer_locked", true)

			put(as(client, teacher).From(path), path, problemPayload(values{"statement": "Нова умова: $x + 1 = 3$."})).
				AssertValid().
				AssertProp("problem.statement", "Нова умова: $x + 1 = 3$.").
				AssertProp("problem.answer_locked", true)

			// Той самий спец інакше записаний (похибка рядком) — та сама відповідь.
			put(as(client, teacher).From(path), path, problemPayload(values{"answer_spec": values{"value": "2", "tolerance": "0"}})).
				AssertValid()

			res := put(as(client, teacher).From(path), path, problemPayload(values{"answer_spec": values{"value": "999", "tolerance": 0}}))
			assertOnlyMessage(t, res, "answer_spec", locked)

			res = put(as(client, teacher).From(path), path, problemPayload(values{"answer_type": "text", "answer_spec": []any{}}))
			assertOnlyMessage(t, res, "answer_spec", locked)

			client.AssertDatabaseHas("problems", db.Values{"id": problem.ID, "answer_type": "number"})
			stored, err := model.Find[models.Problem](client.Context(), problem.ID)
			if err != nil {
				t.Fatal(err)
			}
			var spec map[string]any
			if err := json.Unmarshal(stored.AnswerSpec.V, &spec); err != nil || spec["value"] != "2" {
				t.Fatalf("stored answer_spec = %s", stored.AnswerSpec.V)
			}

			// Рисунки додавати можна: учні побачать виправлену умову.
			addFigure(t, client, teacher, problem, "figure.png")
		})
	}
}

func TestDraftOnlyUsageDoesNotLockTheAnswer(t *testing.T) {
	client := newProblemClient(t)
	teacher := userWithRole(t, client, access.Teacher)
	problem := problemOf(t, client, teacher)
	assignmentWith(t, client, courseOf(t, client, teacher), models.AssignmentDraft, problem)
	path := problemPath(problem)

	as(client, teacher).Get(path).AssertOK().AssertProp("problem.answer_locked", false)

	put(as(client, teacher).From(path), path, problemPayload(values{"answer_spec": values{"value": "999", "tolerance": 0}})).
		AssertValid().
		AssertProp("problem.answer_spec.value", "999")
}

// Задачу з будь-якого завдання (навіть із чернетки) не видалити — лише лишити в архіві.
func TestProblemUsedInAnAssignmentCannotBeDeleted(t *testing.T) {
	for _, status := range []models.AssignmentStatus{models.AssignmentDraft, models.AssignmentPublished} {
		t.Run(string(status), func(t *testing.T) {
			client := newProblemClient(t)
			teacher := userWithRole(t, client, access.Teacher)
			problem := problemOf(t, client, teacher, func(p *models.Problem) { p.ArchivedAt = new(client.Now()) })
			assignmentWith(t, client, courseOf(t, client, teacher), status, problem)

			res := as(client, teacher).From("/problems?archived=1").Delete(problemPath(problem))
			assertOnlyMessage(t, res, "problem", "This problem is used in assignments. Keep it in the archive.")

			client.AssertDatabaseHas("problems", db.Values{"id": problem.ID})
		})
	}
}

// ---- видалення курсу прибирає фото відповідей ------------------------------

// Відповіді йдуть з курсом каскадом бази, а їхні фото в attachments — ні (зовнішнього
// ключа немає), тож дія видалення курсу прибирає рядки сама. Файли видаляються в
// db.AfterCommit, а транзакція тестового клієнта ніколи не комітиться, тож тут
// перевіряються лише рядки, не файли.
func TestDeletingAnArchivedCourseRemovesAnswerPhotos(t *testing.T) {
	client := newProblemClient(t)
	teacher := userWithRole(t, client, access.Teacher)
	course := courseOf(t, client, teacher)
	other := courseOf(t, client, teacher, "Геометрія")
	problem := problemOf(t, client, teacher)

	photoIn := func(course models.Course, name string) models.Attachment {
		student := studentIn(t, client, course, nil)
		assignment := assignmentWith(t, client, course, models.AssignmentPublished, problem)
		submission := models.Submission{AssignmentID: assignment.ID, StudentID: student.ID, Status: models.SubmissionSubmitted, Attempt: 1}
		create(t, client, &submission)
		answer := models.Answer{SubmissionID: submission.ID, ProblemID: problem.ID}
		create(t, client, &answer)
		photo := models.Attachment{
			AttachableType: model.MorphName[models.Answer](), AttachableID: answer.ID,
			Collection: models.CollectionPhotos, Disk: "media", Path: "photos/" + name + ".png",
			OriginalName: name + ".png", MimeType: "image/png", Size: 10, Position: 1,
		}
		create(t, client, &photo)

		return photo
	}
	gone := photoIn(course, "gone")
	kept := photoIn(other, "kept")

	put(as(client, teacher), coursePath(course, "/status"), values{"status": "archived"}).AssertValid()
	as(client, teacher).Delete(coursePath(course)).AssertValid().AssertFlash("toast", "Курс видалено")

	client.AssertDatabaseMissing("courses", db.Values{"id": course.ID})
	client.AssertDatabaseMissing("attachments", db.Values{"id": gone.ID})
	client.AssertDatabaseHas("attachments", db.Values{"id": kept.ID})
	client.AssertDatabaseHas("problems", db.Values{"id": problem.ID})
}

// assertOnlyMessage — під полем рівно одна помилка з точним текстом (наші власні тексти).
func assertOnlyMessage(t *testing.T, res *webtest.Response, field, message string) {
	t.Helper()
	res.AssertInvalid(field)
	if got := fieldErrors(res)[field]; !slices.Equal(got, []string{message}) {
		t.Errorf("errors under %q = %q, want [%q] (all: %v)", field, got, message, fieldErrors(res))
	}
}
