package feature_test

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/access"
	"app/models"
)

// Підготовка до НМТ в адмінці (G14): теми, шкала, складач, публікація, перенесення.

type nmtWorld struct {
	t      *testing.T
	client *laraveltest.Client
	admin  models.User
	http   *laraveltest.Client
}

func newNmtWorld(t *testing.T) *nmtWorld {
	t.Helper()
	client := newProblemClient(t)
	admin := userWithRole(t, client, access.Admin)

	return &nmtWorld{t: t, client: client, admin: admin, http: as(client, admin)}
}

func nmtForm(overrides values) values {
	form := values{"title": "Тест", "year": 2025, "kind": "full", "nmt_topic_id": nil, "duration_minutes": 60, "is_official": false, "source": nil}
	for key, value := range overrides {
		form[key] = value
	}

	return form
}

func (w *nmtWorld) test(overrides values) models.NmtTest {
	w.t.Helper()
	post(w.http, "/admin/nmt/tests", nmtForm(overrides)).AssertValid()
	id, err := db.Table("nmt_tests").OrderByDesc("id").Value[int64](w.client.Context(), "id")
	if err != nil {
		w.t.Fatal(err)
	}

	return w.client.Find[models.NmtTest](id)
}

func (w *nmtWorld) topic(name string) int64 {
	w.t.Helper()
	topic := models.NmtTopic{Name: name, Section: models.NmtAlgebra, Position: 1}
	create(w.t, w.client, &topic)

	return topic.ID
}

func (w *nmtWorld) scale(year int, text string) {
	w.t.Helper()
	post(w.http, "/admin/nmt/scales", values{"year": year, "source": "Документ", "points": text}).AssertValid()
}

func (w *nmtWorld) compose(test models.NmtTest, items ...values) *webtest.Response {
	return put(w.http, pathf("/admin/nmt/tests/%d/problems", test.ID), values{"problems": items})
}

func (w *nmtWorld) publish(test models.NmtTest, published bool) *webtest.Response {
	return put(w.http, pathf("/admin/nmt/tests/%d/publication", test.ID), values{"published": published})
}

func nmtItem(problem models.Problem, points int, topic any) values {
	return values{"id": problem.ID, "points": points, "nmt_topic_id": topic}
}

func TestOnlyTheAdministratorManagesNmt(t *testing.T) {
	w := newNmtWorld(t)
	test := w.test(nil)
	topic := w.topic("Числа")
	paths := []string{"/admin/nmt", "/admin/nmt/topics", "/admin/nmt/scales", "/admin/nmt/tests/create", pathf("/admin/nmt/tests/%d/edit", test.ID)}
	for _, path := range paths {
		w.http.Get(path).AssertOK()
	}

	teacher := userWithRole(t, w.client, access.Teacher)
	// Право на іншу сторінку адмінки: панель відкрита, розділ НМТ — ні.
	grant(t, w.client, access.Teacher, access.UsersView)
	browser := as(w.client, teacher).WithoutRedirects()
	for _, path := range append(paths, pathf("/admin/nmt/tests/%d/export", test.ID)) {
		browser.Get(path).AssertForbidden()
	}
	for _, res := range []*webtest.Response{
		put(browser, "/admin/nmt/section", values{"enabled": true}),
		post(browser, "/admin/nmt/topics", values{"name": "Х", "section": "algebra", "position": 1}),
		put(browser, pathf("/admin/nmt/topics/%d", topic), values{"name": "Х", "section": "algebra", "position": 1}),
		browser.Delete(pathf("/admin/nmt/topics/%d", topic)),
		post(browser, "/admin/nmt/scales", values{"year": 2025, "source": "Х", "points": "1 100\n2 200"}),
		post(browser, "/admin/nmt/imports", nil),
		post(browser, "/admin/nmt/tests", nmtForm(nil)),
		put(browser, pathf("/admin/nmt/tests/%d", test.ID), nmtForm(nil)),
		put(browser, pathf("/admin/nmt/tests/%d/problems", test.ID), values{"problems": []values{}}),
		put(browser, pathf("/admin/nmt/tests/%d/publication", test.ID), values{"published": true}),
		browser.Delete(pathf("/admin/nmt/tests/%d", test.ID)),
	} {
		res.AssertForbidden()
	}
	w.client.AssertDatabaseCount("nmt_tests", 1).AssertDatabaseCount("nmt_scales", 0)
}

func TestNmtSectionIsOffUntilTheAdministratorTurnsItOn(t *testing.T) {
	w := newNmtWorld(t)
	w.http.Get("/admin/nmt").AssertProp("enabled", false)
	put(w.http, "/admin/nmt/section", values{"enabled": true}).AssertProp("enabled", true)
	put(w.http, "/admin/nmt/section", values{"enabled": false}).AssertProp("enabled", false)
}

func TestNmtTopics(t *testing.T) {
	w := newNmtWorld(t)
	// Дія повертає на сторінку, з якої її викликали.
	w.http.Get("/admin/nmt/topics")
	form := values{"name": " Функції ", "section": "algebra", "position": 2}
	post(w.http, "/admin/nmt/topics", form).AssertValid().AssertProp("topics.0.name", "Функції")
	assertOnlyMessage(t, post(w.http, "/admin/nmt/topics", form), "name", "There is already a topic with this name.")
	// У геометрії така назва вільна.
	post(w.http, "/admin/nmt/topics", values{"name": "Функції", "section": "geometry", "position": 1}).AssertValid().AssertPropCount("topics", 2)

	id := w.http.Get("/admin/nmt/topics").Prop[int64]("topics.0.id")
	put(w.http, pathf("/admin/nmt/topics/%d", id), values{"name": "Графіки", "section": "algebra", "position": 5}).
		AssertProp("topics.0.name", "Графіки").AssertProp("topics.0.position", 5)

	test := w.test(values{"kind": "topic", "nmt_topic_id": id})
	assertOnlyMessage(t, w.http.Delete(pathf("/admin/nmt/topics/%d", id)), "topic", "There are tests on this topic. Delete them first.")
	w.http.Delete(pathf("/admin/nmt/tests/%d", test.ID)).AssertValid()
	w.http.Get("/admin/nmt/topics")
	w.http.Delete(pathf("/admin/nmt/topics/%d", id)).AssertValid().AssertPropCount("topics", 1)
}

func TestNmtTestDescriptionRules(t *testing.T) {
	w := newNmtWorld(t)
	send := func(overrides values) *webtest.Response { return post(w.http, "/admin/nmt/tests", nmtForm(overrides)) }
	assertOnlyMessage(t, send(values{"is_official": true, "source": " "}), "source", "Name the source of the official problems.")
	assertOnlyMessage(t, send(values{"kind": "topic"}), "nmt_topic_id", "Choose the topic of the test.")
	assertOnlyMessage(t, send(values{"kind": "topic", "nmt_topic_id": 999}), "nmt_topic_id", "Choose the topic of the test.")
	send(values{"title": "", "year": 1990, "duration_minutes": 0}).AssertInvalid("title", "year", "duration_minutes")
	w.client.AssertDatabaseCount("nmt_tests", 0)

	// Повний тест теми не має, навіть якщо її прислали.
	test := w.test(values{"nmt_topic_id": w.topic("Числа"), "is_official": true, "source": "Збірник"})
	if test.NmtTopicID != nil || !test.IsOfficial || test.IsPublished {
		t.Errorf("test = %+v", test)
	}
}

func TestNmtComposition(t *testing.T) {
	w := newNmtWorld(t)
	test := w.test(nil)
	topic := w.topic("Числа")
	first, second := problemOf(t, w.client, w.admin), problemOf(t, w.client, w.admin)
	text := problemOf(t, w.client, w.admin, func(p *models.Problem) {
		p.AnswerType, p.AnswerSpec = models.AnswerText, db.JSON[json.RawMessage]{V: json.RawMessage(`{"sample":null}`)}
	})
	foreign := problemOf(t, w.client, userWithRole(t, w.client, access.Teacher))

	w.http.Get(pathf("/admin/nmt/tests/%d/edit", test.ID)).AssertPropCount("bank", 2)
	w.http.Get(pathf("/admin/nmt/tests/%d/edit?search=%%25", test.ID)).AssertPropCount("bank", 0)

	w.compose(test, nmtItem(second, 2, topic), nmtItem(first, 1, nil)).AssertValid().
		AssertProp("test.problems.0.id", second.ID).AssertProp("test.problems.0.nmt_topic_id", topic).
		AssertProp("test.problems.1.points", 1)

	const refused = "Add active problems with automatic checking from your own bank."
	assertOnlyMessage(t, w.compose(test, nmtItem(text, 1, nil)), "problems", refused)
	assertOnlyMessage(t, w.compose(test, nmtItem(foreign, 1, nil)), "problems", refused)
	assertOnlyMessage(t, w.compose(test, nmtItem(first, 1, nil), nmtItem(first, 1, nil)), "problems", "Each problem can be added only once.")
	assertOnlyMessage(t, w.compose(test, nmtItem(first, 1, 999)), "problems", "One of the topics no longer exists. Reload the page.")
	assertOnlyMessage(t, w.compose(test, nmtItem(first, 21, nil)), "problems.0.points", "Points for a problem must be from 1 to 20.")
	w.client.AssertDatabaseCount("nmt_test_problems", 2)

	// Архівна задача, яка вже в тесті, лишається; порожній склад теж дозволено.
	db.Exec(w.client.Context(), "update problems set archived_at = now() where id = ?", first.ID)
	w.compose(test, nmtItem(first, 3, nil)).AssertValid().AssertPropCount("test.problems", 1)
	w.compose(test).AssertValid().AssertPropCount("test.problems", 0)
	assertOnlyMessage(t, w.compose(test, nmtItem(first, 1, nil)), "problems", refused)
}

func TestNmtPublication(t *testing.T) {
	w := newNmtWorld(t)
	test := w.test(nil)
	problem := problemOf(t, w.client, w.admin)

	assertOnlyMessage(t, w.publish(test, true), "test", "Add at least one problem.")
	w.compose(test, nmtItem(problem, 3, nil)).AssertValid()
	assertOnlyMessage(t, w.publish(test, true), "test", "Add the score scale for the year of the test first.")
	w.scale(2025, "1 100\n2 200")
	assertOnlyMessage(t, w.publish(test, true), "test", "The total score of the test must equal the maximum score of the scale.")
	w.scale(2025, "1 100\n2 150\n3 200")
	w.publish(test, true).AssertValid().AssertProp("test.is_published", true)

	// Опублікований тест, його шкалу й відповідь задачі під ним не змінити.
	const locked = "The test is published. Unpublish it to make changes."
	assertOnlyMessage(t, w.compose(test), "test", locked)
	assertOnlyMessage(t, put(w.http, pathf("/admin/nmt/tests/%d", test.ID), nmtForm(nil)), "test", locked)
	assertOnlyMessage(t, w.http.Delete(pathf("/admin/nmt/tests/%d", test.ID)), "test", locked)
	assertOnlyMessage(t, post(w.http, "/admin/nmt/scales", values{"year": 2025, "source": "Інша", "points": "1 100\n2 200"}),
		"points", "This scale does not fit the published tests of this year: their maximum score is different.")
	scale := w.http.Get("/admin/nmt/scales").Prop[int64]("scales.0.id")
	assertOnlyMessage(t, w.http.Delete(pathf("/admin/nmt/scales/%d", scale)), "scale", "Published tests use this scale. Unpublish them first.")
	path := pathf("/problems/%d", problem.ID)
	changed := problemPayload(values{"answer_spec": values{"value": "7", "tolerance": 0}})
	assertOnlyMessage(t, put(w.http, path, changed), "answer_spec",
		"This problem is in an NMT test that is published or already taken, so its answer cannot be changed. Duplicate it and change the copy.")
	w.http.Get(path).AssertProp("problem.answer_locked", true)

	w.publish(test, false).AssertValid()
	put(w.http, path, changed).AssertValid()
	db.Exec(w.client.Context(), "update problems set archived_at = now() where id = ?", problem.ID)
	assertOnlyMessage(t, w.http.Delete(path), "problem", "This problem is used in an NMT test. Remove it from the test first.")
	w.http.Delete(pathf("/admin/nmt/scales/%d", scale)).AssertValid()
	w.http.Delete(pathf("/admin/nmt/tests/%d", test.ID)).AssertValid()
	w.http.Delete(path).AssertValid()
}

// Шкала має лише цілі бали, а частковий бал ділиться між рядками порівну.
func TestMatchingPointsInAFullTestMustSplitEvenly(t *testing.T) {
	w := newNmtWorld(t)
	test := w.test(nil)
	matching := problemOf(t, w.client, w.admin, func(p *models.Problem) {
		p.AnswerType, p.AnswerSpec = models.AnswerMatching, db.JSON[json.RawMessage]{V: json.RawMessage(matchingSpec)}
	})
	w.scale(2025, "1 100\n2 200")
	w.compose(test, nmtItem(matching, 2, nil)).AssertValid()
	assertOnlyMessage(t, w.publish(test, true), "test", "The points of a matching problem must be divisible by the number of its rows.")
	w.scale(2025, "2 100\n3 200")
	w.compose(test, nmtItem(matching, 3, nil)).AssertValid()
	w.publish(test, true).AssertValid()
}

func TestTooLargeNmtTestIsNotExported(t *testing.T) {
	w := newNmtWorld(t)
	test, _ := w.exported()
	db.Exec(w.client.Context(), "update attachments set size = 13000000")
	w.http.Get(pathf("/admin/nmt/tests/%d/edit", test.ID))
	assertOnlyMessage(t, w.http.Get(pathf("/admin/nmt/tests/%d/export", test.ID)), "export",
		"The test with its figures is larger than 12 MB, so it could not be imported. Make the figures smaller.")
}

func TestTopicTestIsPublishedWithoutAScale(t *testing.T) {
	w := newNmtWorld(t)
	test := w.test(values{"kind": "topic", "nmt_topic_id": w.topic("Числа")})
	w.compose(test, nmtItem(problemOf(t, w.client, w.admin), 1, nil)).AssertValid()
	w.publish(test, true).AssertValid().AssertProp("test.is_published", true)
}

func TestNmtTestWithAttemptsIsFrozen(t *testing.T) {
	w := newNmtWorld(t)
	test := w.test(nil)
	db.Exec(w.client.Context(), "insert into nmt_attempts (nmt_test_id, guest_key, started_at) values (?, 'x', now())", test.ID)
	const frozen = "Students have already taken this test, so it cannot be changed or deleted."
	assertOnlyMessage(t, w.compose(test), "test", frozen)
	assertOnlyMessage(t, w.http.Delete(pathf("/admin/nmt/tests/%d", test.ID)), "test", frozen)

	// Тест приховано, але за відповіддю його задачі вже пораховано бали.
	problem := problemOf(t, w.client, w.admin)
	row := models.NmtTestProblem{NmtTestID: test.ID, ProblemID: problem.ID, Position: 1, Points: 1}
	create(t, w.client, &row)
	w.http.Get(pathf("/problems/%d", problem.ID)).AssertProp("problem.answer_locked", true)
}

func TestUserWithProblemsInNmtTestsIsNotDeleted(t *testing.T) {
	w := newNmtWorld(t)
	other := userWithRole(t, w.client, access.Admin)
	test := w.test(nil)
	row := models.NmtTestProblem{NmtTestID: test.ID, ProblemID: problemOf(t, w.client, other).ID, Position: 1, Points: 1}
	create(t, w.client, &row)
	w.http.Delete(userPath(other))
	w.client.AssertModelExists(&other).AssertDatabaseCount("nmt_test_problems", 1)
}

// exported — тест із двох задач (одна з рисунком і темою) і його файл.
func (w *nmtWorld) exported() (models.NmtTest, []byte) {
	w.t.Helper()
	test := w.test(values{"title": "Перенесення", "is_official": true, "source": "Збірник"})
	plain := problemOf(w.t, w.client, w.admin)
	matching := problemOf(w.t, w.client, w.admin, func(p *models.Problem) {
		p.Title, p.AnswerType = new("Пари"), models.AnswerMatching
		p.AnswerSpec = db.JSON[json.RawMessage]{V: json.RawMessage(matchingSpec)}
	})
	w.http.Upload(pathf("/problems/%d/figures", matching.ID), nil, webtest.FakeImage("file", "трикутник.png", 20, 10)).AssertValid()
	w.compose(test, nmtItem(matching, 3, w.topic("Числа")), nmtItem(plain, 1, nil)).AssertValid()
	w.scale(2025, "3 100\n4 200")

	return test, []byte(w.http.Get(pathf("/admin/nmt/tests/%d/export", test.ID)).AssertOK().Body)
}

func (w *nmtWorld) imports(contents []byte) *webtest.Response {
	return w.http.Upload("/admin/nmt/imports", nil, webtest.File{Field: "file", Name: "nmt.zip", Content: contents})
}

func TestNmtTestMovesToAnotherDatabase(t *testing.T) {
	w := newNmtWorld(t)
	test, file := w.exported()
	assertOnlyMessage(t, w.imports(file), "file", "This test is already here. Delete it to import the file again.")

	// «Інша база»: ні тесту, ні задач, ні шкали.
	w.http.Delete(pathf("/admin/nmt/tests/%d", test.ID)).AssertValid()
	for _, query := range []string{"delete from nmt_scales", "delete from attachments", "delete from problems", "delete from nmt_topics"} {
		if _, err := db.Exec(w.client.Context(), query); err != nil {
			t.Fatal(err)
		}
	}
	res := w.imports(file).AssertValid().AssertInertia("Admin/Nmt/Test").
		AssertProp("test.title", "Перенесення").AssertProp("test.is_published", false).
		AssertProp("test.is_official", true).AssertProp("test.source", "Збірник").AssertProp("test.scale_max", 4).
		AssertPropCount("test.problems", 2).
		AssertProp("test.problems.0.title", "Пари").AssertProp("test.problems.0.points", 3)
	if res.Prop[*int64]("test.problems.0.nmt_topic_id") == nil {
		t.Error("тема не перенеслася")
	}
	problem := w.http.Get(pathf("/problems/%d", res.Prop[int64]("test.problems.0.id"))).
		AssertPropCount("problem.figures", 1).AssertProp("problem.answer_spec.correct", []int{0, 1, 2})
	problem.AssertProp("problem.figures.0.name", "трикутник")
	w.client.AssertDatabaseHas("attachments", values{"original_name": "трикутник.png", "mime_type": "image/png"})
	put(w.http, pathf("/admin/nmt/tests/%d/publication", res.Prop[int64]("test.id")), values{"published": true}).AssertValid()

	// Удруге — після видалення тесту: задачі впізнано за ключем і не продубльовано.
	put(w.http, pathf("/admin/nmt/tests/%d/publication", res.Prop[int64]("test.id")), values{"published": false}).AssertValid()
	w.http.Delete(pathf("/admin/nmt/tests/%d", res.Prop[int64]("test.id"))).AssertValid()
	w.imports(file).AssertValid().AssertPropCount("test.problems", 2)
	w.client.AssertDatabaseCount("problems", 2).AssertDatabaseCount("attachments", 1)
}

func TestDemoScaleIsNotExported(t *testing.T) {
	w := newNmtWorld(t)
	test, _ := w.exported()
	db.Exec(w.client.Context(), "update nmt_scales set is_demo = true")
	file := []byte(w.http.Get(pathf("/admin/nmt/tests/%d/export", test.ID)).AssertOK().Body)
	if doc := readNmtFile(t, file); doc["scale"] != nil {
		t.Errorf("scale = %v", doc["scale"])
	}
	// Збережена з форми шкала вже не навчальна.
	w.scale(2025, "3 100\n4 200")
	w.http.Get("/admin/nmt/scales").AssertProp("scales.0.is_demo", false)
}

func readNmtFile(t *testing.T, file []byte) map[string]any {
	t.Helper()
	archive, err := zip.NewReader(bytes.NewReader(file), int64(len(file)))
	if err != nil {
		t.Fatal(err)
	}
	reader, err := archive.Open("test.json")
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	doc := map[string]any{}
	if err := json.NewDecoder(reader).Decode(&doc); err != nil {
		t.Fatal(err)
	}

	return doc
}

// zipOf — архів із заданих файлів.
func zipOf(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	var out bytes.Buffer
	writer := zip.NewWriter(&out)
	for name, contents := range files {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.Copy(entry, bytes.NewReader(contents)); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	return out.Bytes()
}

func TestDamagedNmtFilesAreRefused(t *testing.T) {
	w := newNmtWorld(t)
	test, file := w.exported()
	w.http.Delete(pathf("/admin/nmt/tests/%d", test.ID)).AssertValid()
	db.Exec(w.client.Context(), "update problems set nmt_key = null")
	const broken = "The file is damaged or is not a test exported from Klitynka."

	// changed — той самий файл, у якому змінено одне місце.
	changed := func(change func(doc map[string]any), figure string) []byte {
		doc := readNmtFile(t, file)
		change(doc)
		encoded, _ := json.Marshal(doc)
		return zipOf(t, map[string][]byte{"test.json": encoded, "figures/01-1": []byte(figure)})
	}
	problem := func(doc map[string]any, i int) map[string]any { return doc["problems"].([]any)[i].(map[string]any) }
	image := string(webtest.FakeImage("file", "a.png", 5, 5).Content)

	for name, c := range map[string]struct {
		file    []byte
		message string
	}{
		"не архів":        {[]byte("просто текст"), broken},
		"без test.json":   {zipOf(t, map[string][]byte{"інше.json": []byte("{}")}), broken},
		"чужий формат":    {changed(func(d map[string]any) { d["format"] = "інший" }, image), broken},
		"новіша версія":   {changed(func(d map[string]any) { d["version"] = 2 }, image), broken},
		"без задач":       {changed(func(d map[string]any) { d["problems"] = []any{} }, image), broken},
		"погана шкала":    {changed(func(d map[string]any) { d["scale"].(map[string]any)["points"] = []any{} }, image), broken},
		"без теми":        {changed(func(d map[string]any) { d["test"].(map[string]any)["kind"] = "topic" }, image), broken},
		"без джерела":     {changed(func(d map[string]any) { d["test"].(map[string]any)["source"] = " " }, image), broken},
		"рисунок двічі":   {changed(func(d map[string]any) { problem(d, 1)["figures"] = problem(d, 0)["figures"] }, image), broken},
		"немає рисунка":   {changed(func(d map[string]any) { problem(d, 0)["figures"].([]any)[0].(map[string]any)["file"] = "../etc" }, image), broken},
		"рисунок — не те": {changed(func(map[string]any) {}, "<script>alert(1)</script>"), "Problem 1 in the file: Upload a PNG, JPG or WebP image."},
		"тип без автоперевірки": {changed(func(d map[string]any) { problem(d, 1)["answer_type"] = "text" }, image),
			"Problem 2 in the file: The data is damaged."},
		"зайві бали":  {changed(func(d map[string]any) { problem(d, 1)["points"] = 21 }, image), "Problem 2 in the file: The data is damaged."},
		"дубль ключа": {changed(func(d map[string]any) { problem(d, 1)["key"] = problem(d, 0)["key"] }, image), "Problem 2 in the file: The data is damaged."},
		"погана відповідь": {changed(func(d map[string]any) {
			problem(d, 0)["answer_spec"].(map[string]any)["rows"] = []any{"один"}
		}, image), "Problem 1 in the file: Add from 2 to 5 rows."},
	} {
		t.Run(name, func(t *testing.T) {
			assertOnlyMessage(t, w.imports(c.file), "file", c.message)
		})
	}
	w.http.Upload("/admin/nmt/imports", nil).AssertInvalid("file")
	w.client.AssertDatabaseCount("nmt_tests", 0).AssertDatabaseCount("problems", 2).AssertDatabaseCount("attachments", 1)

	// Незмінений файл проходить: перевірки вище відмовляють саме через зміну.
	w.imports(changed(func(map[string]any) {}, image)).AssertValid()
	w.client.AssertDatabaseCount("nmt_tests", 1)
}

func TestDemoSeederPreparesPublishedNmtTests(t *testing.T) {
	client := newProblemClient(t)
	client.Seed("demo")
	// Навчальну шкалу зі старих демо-даних повторний засів замінює офіційною.
	db.Exec(client.Context(), `update nmt_scales set is_demo = true, points = '[{"score":5,"result":100},{"score":32,"result":200}]'`)
	client.Seed("demo")
	if n, err := db.Table("nmt_scales").WhereRaw("json_array_length(points) = 28").Count(client.Context()); err != nil || n != 1 {
		t.Errorf("офіційних шкал = %d, %v", n, err)
	}
	rows, err := db.Select[struct {
		Title       string
		IsPublished bool
		Points      int
	}](client.Context(), `select t.title, t.is_published, (select sum(points) from nmt_test_problems p where p.nmt_test_id = t.id)::int as points
		from nmt_tests t order by t.id`)
	if err != nil || len(rows) != 3 || rows[0].Points != 32 {
		t.Fatalf("tests = %+v, %v", rows, err)
	}
	for _, row := range rows {
		if !row.IsPublished {
			t.Errorf("%s не опубліковано", row.Title)
		}
	}
	client.AssertDatabaseHas("nmt_scales", values{"year": 2026, "is_demo": false}).AssertDatabaseCount("nmt_topics", 7).
		AssertDatabaseHas("nmt_coefficients", values{"year": 2026})
	// Адміністратор видалив тест: повторний засів відновлює його з тих самих задач.
	db.Exec(client.Context(), "delete from nmt_tests where title = ?", rows[0].Title)
	client.Seed("demo").AssertDatabaseCount("nmt_tests", 3).AssertDatabaseCount("problems", 26)
}
