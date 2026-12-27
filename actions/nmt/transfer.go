package nmt

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"unicode/utf8"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/str"
	"go.laravel.com/web"

	"app/actions/problems"
	"app/attachments"
	"app/input"
	"app/models"
)

// Перенесення тесту між базами: zip із test.json і рисунками. Тести готують локально,
// а на сервер переносять файлом. Задачу впізнаємо за ключем (problems.nmt_key), який
// вона отримує під час першого експорту.

const (
	formatName    = "klitynka-nmt"
	formatVersion = 1
	documentName  = "test.json"
	// maxDocument — test.json; рисунок — як у банку задач.
	maxDocument = 5 << 20
	maxFigure   = attachments.MaxKilobytes << 10
	// maxEntries — test.json і до трьох рисунків на задачу.
	maxEntries   = 1 + MaxProblems*problems.MaxFigures
	maxKeyLength = 64
	// MaxArchive — розмір файла тесту: Caddy не пропускає запит, більший за 13 МБ.
	MaxArchive = 12 << 20
	// maxUnpacked — усі рисунки разом після розпакування: вони лежать у памʼяті.
	maxUnpacked = 2 * MaxArchive
)

type document struct {
	Format   string            `json:"format"`
	Version  int               `json:"version"`
	Test     documentTest      `json:"test"`
	Problems []documentProblem `json:"problems"`
	// Scale — шкала року тесту; навчальної (демо) у файлі немає.
	Scale *documentScale `json:"scale"`
}

type documentTest struct {
	Key             string             `json:"key"`
	Title           string             `json:"title"`
	Year            int16              `json:"year"`
	Kind            models.NmtTestKind `json:"kind"`
	Topic           *documentTopic     `json:"topic"`
	DurationMinutes int16              `json:"duration_minutes"`
	IsOfficial      bool               `json:"is_official"`
	Source          *string            `json:"source"`
}

type documentTopic struct {
	Name     string            `json:"name"`
	Section  models.NmtSection `json:"section"`
	Position int16             `json:"position"`
}

type documentProblem struct {
	Key           string            `json:"key"`
	Title         *string           `json:"title"`
	Subject       models.Subject    `json:"subject"`
	Statement     string            `json:"statement"`
	Solution      *string           `json:"solution"`
	AnswerType    models.AnswerType `json:"answer_type"`
	AnswerSpec    json.RawMessage   `json:"answer_spec"`
	DefaultPoints int16             `json:"default_points"`
	Difficulty    *int16            `json:"difficulty"`
	Tags          []string          `json:"tags"`
	Topic         *documentTopic    `json:"topic"`
	Points        int16             `json:"points"`
	Figures       []documentFigure  `json:"figures"`
}

type documentFigure struct {
	File string `json:"file"`
	Name string `json:"name"`
}

type documentScale struct {
	Source *string                `json:"source"`
	Points []models.NmtScalePoint `json:"points"`
}

// Export — архів тесту. Ключі тесту й задач створюються тут, якщо їх ще немає.
func Export(ctx context.Context, testID int64) ([]byte, error) {
	var doc document
	var figures map[int64][]models.Attachment
	var items []models.Problem

	err := db.Transaction(ctx, func(ctx context.Context) error {
		test, err := model.Query[models.NmtTest]().WhereEq("id", testID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if test.NmtKey == nil {
			if err := model.Update(ctx, &test, db.Values{"nmt_key": newKey()}); err != nil {
				return err
			}
		}
		rows, err := model.Query[models.NmtTestProblem]().WhereEq("nmt_test_id", testID).OrderBy("position").Get(ctx)
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			return input.Invalid("test", "Add at least one problem.")
		}
		topics, err := model.Query[models.NmtTopic]().Get(ctx)
		if err != nil {
			return err
		}
		topicOf := func(id *int64) *documentTopic {
			for _, topic := range topics {
				if id != nil && topic.ID == *id {
					return &documentTopic{Name: topic.Name, Section: topic.Section, Position: topic.Position}
				}
			}
			return nil
		}

		doc = document{Format: formatName, Version: formatVersion, Test: documentTest{
			Key: *test.NmtKey, Title: test.Title, Year: test.Year, Kind: test.Kind, Topic: topicOf(test.NmtTopicID),
			DurationMinutes: test.DurationMinutes, IsOfficial: test.IsOfficial, Source: test.Source,
		}}
		ids := make([]int64, len(rows))
		for i, row := range rows {
			ids[i] = row.ProblemID
		}
		if err := lockProblems(ctx, ids); err != nil {
			return err
		}
		for _, row := range rows {
			problem, err := model.Query[models.Problem]().WhereEq("id", row.ProblemID).First(ctx)
			if err != nil {
				return err
			}
			if problem.NmtKey == nil {
				if err := model.Update(ctx, &problem, db.Values{"nmt_key": newKey()}); err != nil {
					return err
				}
			}
			items = append(items, problem)
			doc.Problems = append(doc.Problems, documentProblem{
				Key: *problem.NmtKey, Title: problem.Title, Subject: problem.Subject, Statement: problem.Statement,
				Solution: problem.Solution, AnswerType: problem.AnswerType, AnswerSpec: problem.AnswerSpec.V,
				DefaultPoints: problem.DefaultPoints, Difficulty: problem.Difficulty, Tags: problem.Tags.V,
				Topic: topicOf(problem.NmtTopicID), Points: row.Points, Figures: []documentFigure{},
			})
		}
		if figures, err = attachments.ListOf(ctx, model.MorphName[models.Problem](), ids, models.CollectionFigures); err != nil {
			return err
		}
		scale, err := scaleOf(ctx, test.Year)
		if err != nil {
			return err
		}
		if scale != nil && !scale.IsDemo {
			doc.Scale = &documentScale{Source: scale.Source, Points: scale.Points.V}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	size := int64(0)
	for _, list := range figures {
		for _, figure := range list {
			size += figure.Size
		}
	}
	if size > MaxArchive {
		return nil, tooLarge()
	}

	// Файли читаємо після транзакції: сховище не тримає замків.
	var archive bytes.Buffer
	writer := zip.NewWriter(&archive)
	for i, problem := range items {
		for j, figure := range figures[problem.ID] {
			contents, err := storage.Use(attachments.Disk).Get(ctx, figure.Path)
			if err != nil {
				return nil, err
			}
			name := fmt.Sprintf("figures/%02d-%d", i+1, j+1)
			if err := addEntry(writer, name, contents); err != nil {
				return nil, err
			}
			doc.Problems[i].Figures = append(doc.Problems[i].Figures, documentFigure{File: name, Name: figure.OriginalName})
		}
	}
	encoded, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}
	if err := addEntry(writer, documentName, encoded); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}

	if archive.Len() > MaxArchive {
		return nil, tooLarge()
	}

	return archive.Bytes(), nil
}

func tooLarge() error {
	return input.Invalid("export", "The test with its figures is larger than 12 MB, so it could not be imported. Make the figures smaller.")
}

func newKey() string { return strings.ToLower(str.Random(32)) }

func addEntry(writer *zip.Writer, name string, contents []byte) error {
	entry, err := writer.Create(name)
	if err != nil {
		return err
	}
	_, err = entry.Write(contents)

	return err
}

// Imported — що зробив імпорт: повідомлення адміністратору.
type Imported struct {
	TestID     int64
	Created    int
	Reused     int
	ScaleAdded bool
}

func broken() error {
	return input.Invalid("file", "The file is damaged or is not a test exported from Klitynka.")
}

// problemBroken — помилка в задачі number файла; reason — текст правила банку задач.
func problemBroken(number int, reason string) error {
	return input.Invalid("file", fmt.Sprintf("Problem %d in the file: %s", number, reason))
}

// Import створює неопублікований тест із файла. Задача, ключ якої вже є в базі, не
// дублюється й не змінюється: у тест стає наявна. Тест, який уже перенесено, вдруге не
// створюється. Шкала додається, лише якщо для цього року її ще немає.
func Import(ctx context.Context, userID int64, upload *web.Upload) (Imported, error) {
	result := Imported{}
	file, err := upload.Open()
	if err != nil {
		return result, err
	}
	defer file.Close()

	doc, files, err := readArchive(file, upload.Size)
	if err != nil {
		return result, err
	}
	specs, err := doc.check()
	if err != nil {
		return result, err
	}

	// Рядки відкотяться разом із транзакцією, а записані файли — ні: їх прибираємо самі.
	stored := []string{}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		// Той самий порядок, що й у публікації: рік, потім задачі за зростанням id.
		if err := lockYear(ctx, doc.Test.Year); err != nil {
			return err
		}
		keys := make([]string, len(doc.Problems))
		for i, item := range doc.Problems {
			keys[i] = item.Key
		}
		if _, err := db.Select[int64](ctx, `select id from problems where nmt_key in (?) order by id for share`, db.In(keys)); err != nil {
			return err
		}

		exists, err := db.Table("nmt_tests").WhereEq("nmt_key", doc.Test.Key).Exists(ctx)
		if err != nil {
			return err
		}
		if exists {
			return input.Invalid("file", "This test is already here. Delete it to import the file again.")
		}

		topicID, err := topicFor(ctx, doc.Test.Topic)
		if err != nil {
			return err
		}
		test, err := Create(ctx, userID, Fields{
			Title: doc.Test.Title, Year: doc.Test.Year, Kind: doc.Test.Kind, TopicID: topicID,
			DurationMinutes: doc.Test.DurationMinutes, IsOfficial: doc.Test.IsOfficial, Source: doc.Test.Source,
		})
		if err != nil {
			return err
		}
		if err := model.Update(ctx, &test, db.Values{"nmt_key": doc.Test.Key}); err != nil {
			return err
		}
		result.TestID = test.ID

		for i, item := range doc.Problems {
			problemID, created, err := importProblem(ctx, userID, item, specs[i], files, &stored)
			if err != nil {
				return err
			}
			if created {
				result.Created++
			} else {
				result.Reused++
			}
			row := models.NmtTestProblem{NmtTestID: test.ID, ProblemID: problemID, Position: int16(i + 1), Points: item.Points}
			if err := model.Create(ctx, &row); err != nil {
				return err
			}
		}

		if doc.Scale == nil {
			return nil
		}
		scale, err := scaleOf(ctx, doc.Test.Year)
		if err != nil || scale != nil {
			return err
		}
		result.ScaleAdded = true

		return SaveScale(ctx, doc.Test.Year, doc.Scale.Source, false, doc.Scale.Points)
	})
	if err != nil {
		attachments.RemoveFiles(ctx, stored...)
		// Той самий файл імпортували двічі одночасно: другий програв на унікальному ключі.
		if db.IsUniqueViolation(err) {
			return Imported{}, input.Invalid("file", "This test is already here. Delete it to import the file again.")
		}
		return Imported{}, err
	}

	return result, nil
}

func importProblem(ctx context.Context, userID int64, item documentProblem, spec any, files map[string][]byte, stored *[]string) (id int64, created bool, err error) {
	existing, err := model.Query[models.Problem]().WhereEq("nmt_key", item.Key).First(ctx)
	if err == nil {
		// Задачу тут могли переробити на розгорнуту: такий тест усе одно не опублікується.
		return existing.ID, false, nil
	}
	if !db.IsNotFound(err) {
		return 0, false, err
	}

	problem, err := problems.Create(ctx, userID, problems.Fields{
		Title: item.Title, Subject: item.Subject, Statement: item.Statement, Solution: item.Solution,
		AnswerType: item.AnswerType, AnswerSpec: spec, DefaultPoints: item.DefaultPoints,
		Difficulty: item.Difficulty, Tags: item.Tags,
	})
	if err != nil {
		return 0, false, err
	}
	topicID, err := topicFor(ctx, item.Topic)
	if err != nil {
		return 0, false, err
	}
	if err := model.Update(ctx, &problem, db.Values{"nmt_key": item.Key, "nmt_topic_id": topicID}); err != nil {
		return 0, false, err
	}

	for _, figure := range item.Figures {
		file, ok, err := attachments.PutImage(ctx, attachments.Of[models.Problem](problem.ID), models.CollectionFigures, figure.Name, files[figure.File])
		if err != nil {
			return 0, false, err
		}
		if !ok {
			return 0, false, broken()
		}
		*stored = append(*stored, file.Path())
		if _, err := file.Record(ctx); err != nil {
			return 0, false, err
		}
	}

	return problem.ID, true, nil
}

// topicFor — наявна тема з такою назвою в цьому розділі або нова.
func topicFor(ctx context.Context, topic *documentTopic) (*int64, error) {
	if topic == nil {
		return nil, nil
	}
	name := strings.TrimSpace(topic.Name)
	found, err := model.Query[models.NmtTopic]().WhereEq("section", topic.Section).
		WhereRaw("lower(name) = lower(?)", name).First(ctx)
	if err == nil {
		return &found.ID, nil
	}
	if !db.IsNotFound(err) {
		return nil, err
	}
	created := models.NmtTopic{Name: name, Section: topic.Section, Position: topic.Position}

	return &created.ID, model.Create(ctx, &created)
}

// readArchive читає test.json і лише ті файли, на які він посилається. Розміри
// обмежено після розпакування: стиснутий файл може розгорнутися в гігабайти.
func readArchive(file io.ReaderAt, size int64) (document, map[string][]byte, error) {
	doc := document{}
	archive, err := zip.NewReader(file, size)
	if err != nil || len(archive.File) > maxEntries {
		return doc, nil, broken()
	}
	entries := map[string]*zip.File{}
	for _, entry := range archive.File {
		entries[entry.Name] = entry
	}

	encoded, err := readEntry(entries[documentName], maxDocument)
	if err != nil || json.Unmarshal(encoded, &doc) != nil {
		return doc, nil, broken()
	}
	if doc.Format != formatName || doc.Version != formatVersion {
		return doc, nil, broken()
	}

	// Кількість і сумарний розмір перевіряємо ще під час читання: інакше маленький архів
	// розгорнувся б у сотні мегабайтів памʼяті.
	if len(doc.Problems) > MaxProblems {
		return doc, nil, broken()
	}
	files := map[string][]byte{}
	unpacked := 0
	for i, problem := range doc.Problems {
		if len(problem.Figures) > problems.MaxFigures {
			return doc, nil, problemBroken(i+1, "The data is damaged.")
		}
		for _, figure := range problem.Figures {
			if _, repeated := files[figure.File]; repeated {
				return doc, nil, broken()
			}
			contents, err := readEntry(entries[figure.File], maxFigure)
			if err != nil {
				return doc, nil, broken()
			}
			if !attachments.IsImageContent(contents) {
				return doc, nil, problemBroken(i+1, "Upload a PNG, JPG or WebP image.")
			}
			if unpacked += len(contents); unpacked > maxUnpacked {
				return doc, nil, broken()
			}
			files[figure.File] = contents
		}
	}

	return doc, files, nil
}

func readEntry(entry *zip.File, limit int64) ([]byte, error) {
	if entry == nil {
		return nil, io.ErrUnexpectedEOF
	}
	reader, err := entry.Open()
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	contents, err := io.ReadAll(io.LimitReader(reader, limit+1))
	if err == nil && int64(len(contents)) > limit {
		return nil, io.ErrShortBuffer
	}

	return contents, err
}

// check — ті самі межі, що й у форм: файл міг бути змінений руками. Повертає
// розібрані answer_spec задач.
func (d *document) check() ([]any, error) {
	t := &d.Test
	validTopic := func(topic *documentTopic) bool {
		return topic == nil || (fits(topic.Name, 120) && slices.Contains(models.NmtSections, topic.Section))
	}
	if !validKey(t.Key) || !fits(t.Title, 120) || t.Year < MinYear || t.Year > MaxYear ||
		!slices.Contains(models.NmtTestKinds, t.Kind) || !validTopic(t.Topic) ||
		t.DurationMinutes < 1 || t.DurationMinutes > MaxDuration || (t.Source != nil && utf8.RuneCountInString(*t.Source) > 255) ||
		(t.Kind == models.NmtByTopic && t.Topic == nil) || (t.IsOfficial && blankToNil(t.Source) == nil) ||
		len(d.Problems) == 0 {
		return nil, broken()
	}
	if d.Scale != nil {
		if (d.Scale.Source != nil && utf8.RuneCountInString(*d.Scale.Source) > 255) || checkScale(d.Scale.Points) != nil {
			return nil, broken()
		}
	}

	keys := map[string]bool{}
	specs := make([]any, len(d.Problems))
	for i, p := range d.Problems {
		if !validKey(p.Key) || keys[p.Key] || (p.Title != nil && utf8.RuneCountInString(*p.Title) > 120) ||
			!slices.Contains(models.Subjects, p.Subject) || !fits(p.Statement, 10000) ||
			(p.Solution != nil && utf8.RuneCountInString(*p.Solution) > 10000) ||
			!slices.Contains(models.NmtAnswerTypes, p.AnswerType) || p.DefaultPoints < 1 || p.DefaultPoints > 100 ||
			(p.Difficulty != nil && (*p.Difficulty < 1 || *p.Difficulty > 5)) || len(p.Tags) > 10 ||
			slices.ContainsFunc(p.Tags, func(tag string) bool { return utf8.RuneCountInString(tag) > 30 }) ||
			!validTopic(p.Topic) || p.Points < 1 || p.Points > MaxPoints {
			return nil, problemBroken(i+1, "The data is damaged.")
		}
		keys[p.Key] = true
		if json.Unmarshal(p.AnswerSpec, &specs[i]) != nil {
			return nil, problemBroken(i+1, "The data is damaged.")
		}
		if _, err := problems.ValidateAnswerSpec(p.AnswerType, specs[i]); err != nil {
			var invalid *web.InputError
			if errors.As(err, &invalid) && len(invalid.Fields) > 0 && len(invalid.Fields[0].Messages) > 0 {
				return nil, problemBroken(i+1, invalid.Fields[0].Messages[0])
			}
			return nil, err
		}
	}

	return specs, nil
}

func validKey(key string) bool {
	return key != "" && len(key) <= maxKeyLength && !strings.ContainsFunc(key, func(r rune) bool {
		return (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '-'
	})
}

func fits(text string, limit int) bool {
	return strings.TrimSpace(text) != "" && utf8.RuneCountInString(text) <= limit
}
