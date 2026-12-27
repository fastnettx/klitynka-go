// Package problems — банк задач викладача: створення, зміна, архів, дублювання,
// видалення й рисунки. Еталон — сервіси app/Services/Problem у PHP-версії.
package problems

import (
	"context"
	"encoding/json"
	"strings"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/attachments"
	"app/input"
	"app/models"
)

const (
	// MaxFigures — рисунків у задачі не більше трьох.
	MaxFigures = 3
	// copySuffix дописується до назви копії; назва разом із ним — не довша за 120.
	copySuffix     = " (копія)"
	maxTitleLength = 120
)

// Fields — поля задачі з форми; AnswerSpec ще не перевірений.
type Fields struct {
	Title         *string
	Subject       models.Subject
	Statement     string
	Solution      *string
	AnswerType    models.AnswerType
	AnswerSpec    any
	DefaultPoints int16
	Difficulty    *int16
	Tags          []string
}

// NormalizeTags: обрізати пробіли, викинути порожні, прибрати повтори без
// урахування регістру — лишається перше написання на першому місці.
func NormalizeTags(tags []string) []string {
	result := []string{}
	seen := map[string]bool{}
	for _, tag := range tags {
		tag = strings.TrimSpace(tag)
		key := strings.ToLower(tag)
		if tag == "" || seen[key] {
			continue
		}
		seen[key] = true
		result = append(result, tag)
	}

	return result
}

func blankToNil(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}

	return &trimmed
}

func (f Fields) values(spec json.RawMessage) db.Values {
	return db.Values{
		"title":          blankToNil(f.Title),
		"subject":        f.Subject,
		"statement":      strings.TrimSpace(f.Statement),
		"solution":       blankToNil(f.Solution),
		"answer_type":    f.AnswerType,
		"answer_spec":    db.JSON[json.RawMessage]{V: spec},
		"default_points": f.DefaultPoints,
		"difficulty":     f.Difficulty,
		"tags":           db.JSON[[]string]{V: NormalizeTags(f.Tags)},
	}
}

// Create — нова задача в банку автора.
func Create(ctx context.Context, ownerID int64, fields Fields) (models.Problem, error) {
	spec, err := ValidateAnswerSpec(fields.AnswerType, fields.AnswerSpec)
	if err != nil {
		return models.Problem{}, err
	}

	problem := models.Problem{
		OwnerID:       ownerID,
		Title:         blankToNil(fields.Title),
		Subject:       fields.Subject,
		Statement:     strings.TrimSpace(fields.Statement),
		Solution:      blankToNil(fields.Solution),
		AnswerType:    fields.AnswerType,
		AnswerSpec:    db.JSON[json.RawMessage]{V: spec},
		DefaultPoints: fields.DefaultPoints,
		Difficulty:    fields.Difficulty,
		Tags:          db.JSON[[]string]{V: NormalizeTags(fields.Tags)},
	}

	return problem, model.Create(ctx, &problem)
}

// Update замінює всі поля. Відповідь задачі з виданого завдання не змінюється:
// інакше оцінки вже зданих робіт перестануть збігатися. Архівну задачу міняти можна.
func Update(ctx context.Context, problem *models.Problem, fields Fields) error {
	spec, err := ValidateAnswerSpec(fields.AnswerType, fields.AnswerSpec)
	if err != nil {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		locked, err := lock(ctx, problem.ID)
		if err != nil {
			return err
		}

		if !sameAnswer(&locked, fields.AnswerType, spec) {
			issued, err := IsInIssuedAssignment(ctx, problem.ID)
			if err != nil {
				return err
			}
			if issued {
				return input.Invalid("answer_spec", "This problem is already in an issued assignment, so its answer cannot be changed. Duplicate it and change the copy.")
			}
			locked, err := IsLockedByNmtTest(ctx, problem.ID)
			if err != nil {
				return err
			}
			if locked {
				return input.Invalid("answer_spec", "This problem is in an NMT test that is published or already taken, so its answer cannot be changed. Duplicate it and change the copy.")
			}
		}

		return model.Update(ctx, problem, fields.values(spec))
	})
}

func lock(ctx context.Context, id int64) (models.Problem, error) {
	return model.Query[models.Problem]().WhereEq("id", id).LockForUpdate().First(ctx)
}

// IsInIssuedAssignment — чи є задача в опублікованому або закритому завданні.
// Чернетка відповідь не блокує.
func IsInIssuedAssignment(ctx context.Context, problemID int64) (bool, error) {
	return db.Table("assignment_problems").
		Join("assignments", "assignments.id", "=", "assignment_problems.assignment_id").
		WhereEq("assignment_problems.problem_id", problemID).
		WhereNe("assignments.status", models.AssignmentDraft).
		Exists(ctx)
}

// IsLockedByNmtTest — чи є задача в тесті НМТ (G14), який опубліковано або вже
// проходили: за її відповіддю рахують чи вже порахували бали.
func IsLockedByNmtTest(ctx context.Context, problemID int64) (bool, error) {
	return db.Table("nmt_test_problems").
		Join("nmt_tests", "nmt_tests.id", "=", "nmt_test_problems.nmt_test_id").
		WhereEq("nmt_test_problems.problem_id", problemID).
		WhereRaw("(nmt_tests.is_published or exists (select 1 from nmt_attempts a where a.nmt_test_id = nmt_tests.id))").
		Exists(ctx)
}

// Duplicate — копія з новими файлами рисунків; копія завжди активна.
func Duplicate(ctx context.Context, problem *models.Problem, ownerID int64) (models.Problem, error) {
	// Нова модель з полів, а не копія структури: інакше копія отримує дати
	// створення й зміни оригіналу і в банку стоїть на його місці, а не першою.
	copy := models.Problem{
		OwnerID:       ownerID,
		Subject:       problem.Subject,
		Statement:     problem.Statement,
		Solution:      problem.Solution,
		AnswerType:    problem.AnswerType,
		AnswerSpec:    problem.AnswerSpec,
		DefaultPoints: problem.DefaultPoints,
		Difficulty:    problem.Difficulty,
		Tags:          problem.Tags,
	}
	if problem.Title != nil {
		title := copyTitle(*problem.Title)
		copy.Title = &title
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		// Під замком оригіналу: рисунок, який саме додають чи видаляють, не зламає копію.
		if _, err := lock(ctx, problem.ID); err != nil {
			return err
		}
		if err := model.Create(ctx, &copy); err != nil {
			return err
		}

		_, err := attachments.CopyAll(ctx,
			attachments.Of[models.Problem](problem.ID),
			attachments.Of[models.Problem](copy.ID),
			models.CollectionFigures)

		return err
	})

	return copy, err
}

// copyTitle — `Str::limit(title, 112, ”) . ' (копія)'`: обрізана назва без кінцевих
// пробілів і суфікс, разом не довше 120 символів.
func copyTitle(title string) string {
	limit := maxTitleLength - utf8.RuneCountInString(copySuffix)
	if utf8.RuneCountInString(title) > limit {
		title = strings.TrimRight(string([]rune(title)[:limit]), " \t\n\r\x00\x0B")
	}

	return title + copySuffix
}

// Archive ховає задачу з активних; повторний архів не змінює дату.
func Archive(ctx context.Context, problem *models.Problem) error {
	if problem.ArchivedAt != nil {
		return nil
	}

	return model.Update(ctx, problem, db.Values{"archived_at": date.Now(ctx)})
}

// Restore повертає задачу з архіву.
func Restore(ctx context.Context, problem *models.Problem) error {
	return model.Update(ctx, problem, db.Values{"archived_at": nil})
}

// Delete — лише з архіву й лише задачу, якої немає в жодному завданні (навіть у
// чернетці). Рисунки йдуть разом із нею, файли — після коміту.
func Delete(ctx context.Context, problem *models.Problem) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		// Той самий замок, що й AddFigure: рисунок, що саме завантажується, або
		// встигне до видалення, або побачить, що задачі вже немає. Інакше лишився б
		// рядок без задачі й файл у бакеті назавжди.
		locked, err := lock(ctx, problem.ID)
		if err != nil {
			return err
		}
		if locked.ArchivedAt == nil {
			return input.Invalid("problem", "Archive the problem first.")
		}

		used, err := db.Table("assignment_problems").WhereEq("problem_id", problem.ID).Exists(ctx)
		if err != nil {
			return err
		}
		if used {
			return input.Invalid("problem", "This problem is used in assignments. Keep it in the archive.")
		}
		used, err = db.Table("nmt_test_problems").WhereEq("problem_id", problem.ID).Exists(ctx)
		if err != nil {
			return err
		}
		if used {
			return input.Invalid("problem", "This problem is used in an NMT test. Remove it from the test first.")
		}

		if err := attachments.DeleteOf(ctx, model.MorphName[models.Problem](),
			db.Table("problems").Select("id").WhereEq("id", problem.ID)); err != nil {
			return err
		}

		return model.Delete(ctx, &locked)
	})
}
