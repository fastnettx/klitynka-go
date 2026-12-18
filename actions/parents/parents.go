// Package parents — привʼязки батьків до дітей (розділ 11 PHP-версії): учень видає
// одноразовий код, батьки вводять його й бачать оцінки, роботи й прогрес дитини лише
// для читання. Відвʼязати може будь-яка сторона, будь-коли. Поведінка й тексти
// відмов — як у PHP (сервіси ParentLink/*).
package parents

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/access"
	"app/actions/courses"
	"app/actions/notify"
	"app/input"
	"app/models"
	"app/policies"
)

const (
	// MaxParents — скільки батьківських акаунтів може бути в одного учня (рішення
	// замовника, розділ 11).
	MaxParents = 4
	// CodeLength — вісім символів: легко продиктувати двома частинами.
	CodeLength   = 8
	CodeLifetime = 7 * 24 * time.Hour
	codeAttempts = 10
)

const (
	codeDoesNotWork = "This code does not work. Ask your child for a new one."
	codeExpired     = "This code has expired. Ask your child for a new one."
	alreadyLinked   = "This child is already linked to your account."
	childIsFull     = "This child already has the maximum number of linked parents."
	parentsAreFull  = "You already have the maximum number of linked parents. Unlink someone first."
)

// errNoUniqueCode — після десяти збігів поспіль щось не так; 500, як у PHP.
var errNoUniqueCode = errors.New("could not generate a unique parent code")

// notifyParentLinked — сповіщення учневі «Батьків привʼязано» (ParentLinkedNotification),
// після коміту; помилка сповіщення не відкочує привʼязку.
var notifyParentLinked = notify.ParentLinked

// GenerateCode — GenerateParentCodeService: одноразовий код на 7 днів. Новий код
// скасовує попередній невикористаний, тож у учня не більше одного робочого коду.
// Коли привʼязано вже чотирьох батьків, коду немає: спершу треба когось відвʼязати.
func GenerateCode(ctx context.Context, studentID int64) (models.ParentLink, error) {
	var link models.ParentLink

	err := db.Transaction(ctx, func(ctx context.Context) error {
		// Дві вкладки не видадуть два робочі коди: рядок учня — замок на його коди.
		if _, err := model.Query[models.User]().WhereEq("id", studentID).LockForUpdate().First(ctx); err != nil {
			return err
		}

		linked, err := confirmed(studentID).Count(ctx)
		if err != nil {
			return err
		}
		if linked >= MaxParents {
			return input.Invalid("code", parentsAreFull)
		}

		if _, err := pending().WhereEq("student_id", studentID).Delete(ctx); err != nil {
			return err
		}

		code, err := uniqueCode(ctx)
		if err != nil {
			return err
		}
		link = models.ParentLink{
			StudentID: studentID,
			Code:      &code,
			ExpiresAt: new(date.Now(ctx).Add(CodeLifetime)),
		}

		return model.Create(ctx, &link)
	})

	return link, err
}

func uniqueCode(ctx context.Context) (string, error) {
	for range codeAttempts {
		code, err := courses.RandomCode(CodeLength)
		if err != nil {
			return "", err
		}
		taken, err := db.Table("parent_links").WhereEq("code", code).Exists(ctx)
		if err != nil {
			return "", err
		}
		if !taken {
			return code, nil
		}
	}

	return "", errNoUniqueCode
}

// Link — LinkChildService: батьки вводять код дитини. Код одноразовий: після
// привʼязки він стирається. Код, яким нічого не вийшло (дитина вже привʼязана, ліміт
// батьків), не згорає — його можна віддати іншому з батьків. Усі відмови — під
// ключем code. Повертає id привʼязаної дитини.
func Link(ctx context.Context, parent *models.User, code string) (models.User, error) {
	var student models.User
	code = courses.NormalizeCode(code)

	err := db.Transaction(ctx, func(ctx context.Context) error {
		var err error
		student, err = link(ctx, parent, code)

		return err
	})
	if db.IsUniqueViolation(err) {
		// Той самий код надіслали з двох вкладок одночасно.
		return student, input.Invalid("code", alreadyLinked)
	}

	return student, err
}

func link(ctx context.Context, parent *models.User, code string) (models.User, error) {
	found, err := pending().WhereEq("code", code).First(ctx)
	if db.IsNotFound(err) {
		return models.User{}, input.Invalid("code", codeDoesNotWork)
	}
	if err != nil {
		return models.User{}, err
	}

	// Замки в тому ж порядку, що й у GenerateCode: спершу рядок учня, потім його коди.
	// Інакше «Новий код» у ту саму мить дає взаємне блокування.
	student, err := model.Query[models.User]().WhereEq("id", found.StudentID).LockForUpdate().First(ctx)
	if err != nil {
		return student, err
	}
	link, err := pending().WhereEq("id", found.ID).WhereEq("code", code).LockForUpdate().First(ctx)
	if db.IsNotFound(err) {
		// Код щойно використали: той самий код із двох вкладок або подвійне натискання.
		parentOf, err := policies.IsParentOf(ctx, parent.ID, student.ID)
		if err != nil {
			return student, err
		}
		if parentOf {
			return student, input.Invalid("code", alreadyLinked)
		}

		return student, input.Invalid("code", codeDoesNotWork)
	}
	if err != nil {
		return student, err
	}

	now := date.Now(ctx)
	if link.ExpiresAt == nil || link.ExpiresAt.Before(now) {
		return student, input.Invalid("code", codeExpired)
	}

	// Учень, що став викладачем, дитиною в «Клітинці» вже не є.
	isStudent, err := access.HasRole(ctx, student.ID, access.Student)
	if err != nil {
		return student, err
	}
	if !isStudent || student.ID == parent.ID {
		return student, input.Invalid("code", codeDoesNotWork)
	}

	already, err := confirmed(student.ID).WhereEq("parent_id", parent.ID).Exists(ctx)
	if err != nil {
		return student, err
	}
	if already {
		return student, input.Invalid("code", alreadyLinked)
	}
	linked, err := confirmed(student.ID).Count(ctx)
	if err != nil {
		return student, err
	}
	if linked >= MaxParents {
		return student, input.Invalid("code", childIsFull)
	}

	if err := model.Update(ctx, &link, db.Values{
		"parent_id":    parent.ID,
		"code":         nil,
		"expires_at":   nil,
		"confirmed_at": now,
	}); err != nil {
		return student, err
	}

	linkID := link.ID

	return student, db.AfterCommit(ctx, func(ctx context.Context) error {
		notifyParentLinked(ctx, linkID)
		return nil
	})
}

// Unlink — DeleteParentLinkService: відвʼязати батьків від дитини. Може і учень, і
// батьки; доступ зникає одразу. Чужої привʼязки «не існує» — 404.
func Unlink(ctx context.Context, parentID, studentID int64) error {
	deleted, err := confirmed(studentID).WhereEq("parent_id", parentID).Delete(ctx)
	if err != nil {
		return err
	}
	if deleted == 0 {
		return &web.Error{Status: http.StatusNotFound}
	}

	return nil
}

// confirmed — підтверджені привʼязки учня (scopeConfirmed).
func confirmed(studentID int64) *db.Query {
	return db.Table("parent_links").
		WhereEq("student_id", studentID).
		WhereNotNull("confirmed_at").
		WhereNotNull("parent_id")
}

// pending — ще не використані коди (scopePending).
func pending() *model.Builder[models.ParentLink] {
	return model.Query[models.ParentLink]().WhereNull("confirmed_at").WhereNull("parent_id")
}

// sortCourses — курси дитини за назвою, як `orderBy('courses.title')` у PHP.
func sortCourses(list []ChildCourse) {
	slices.SortStableFunc(list, func(a, b ChildCourse) int {
		return cmp.Or(cmp.Compare(a.Title, b.Title), cmp.Compare(a.ID, b.ID))
	})
}
