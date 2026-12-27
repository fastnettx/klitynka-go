package users

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/access"
	"app/actions/notify"
	"app/attachments"
	"app/input"
	"app/models"
)

// Відмови DeleteUserService і UpdateUserActivationService — англійською, як у PHP;
// адмінка показує їх українською (обробник).
const (
	CannotDeleteSelf     = "You cannot delete your own account."
	TeachesActiveCourses = "This user teaches active courses. Archive them or deactivate the account instead."
	OwnsIssuedProblems   = "This user's problems are used in issued assignments. Deactivate the account instead."
	CannotDeactivateSelf = "You cannot deactivate your own account."
)

// EmailTaken — правило emailIsFree форми Filament: свій український текст.
const EmailTaken = "Ця пошта вже зайнята іншим користувачем."

// NewUser — службовий акаунт, який створює адміністратор (CreateUser у Filament).
type NewUser struct {
	Name       string
	Email      string
	Password   string
	VerifiedAt time.Time
	// Roles застосовуються лише з правом users.roles.update (SetRoles).
	Roles    []access.Role
	SetRoles bool
}

// CreateByAdmin — CreateUser: пошта вважається підтвердженою (дату задає форма),
// інакше такий акаунт не зміг би увійти.
func CreateByAdmin(ctx context.Context, form NewUser) (models.User, error) {
	hashed, err := hash.Make(ctx, form.Password)
	if err != nil {
		return models.User{}, err
	}

	user := models.User{Name: form.Name, Email: form.Email, Password: &hashed, EmailVerifiedAt: &form.VerifiedAt}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &user); err != nil {
			if db.IsUniqueViolation(err) {
				return input.Invalid("email", EmailTaken)
			}
			return err
		}
		if !form.SetRoles {
			return nil
		}

		return access.Sync(ctx, user.ID, form.Roles)
	})

	return user, err
}

// UserChanges — збереження форми користувача. Profile — nil, якщо в адміна немає
// права users.update; Roles — nil, якщо ролі не змінюються (немає права або це він сам).
type UserChanges struct {
	Profile *ProfileChanges
	Roles   []access.Role
}

// ProfileChanges — поля профілю з форми. Password — nil, якщо пароль лишається.
// VerifiedAtSent — чи форма надіслала email_verified_at (null знімає підтвердження).
type ProfileChanges struct {
	Name           string
	Email          string
	VerifiedAt     *time.Time
	VerifiedAtSent bool
	Password       *string
}

// UpdateByAdmin — EditUser::handleRecordUpdate і afterSave. Рядок користувача
// блокується першим, як і в рішенні щодо заявки викладача: зміна ролей не
// перетнеться зі схваленням. Новий пароль виводить людину з усіх пристроїв: сесії
// тримають відбиток хеша пароля. Свій пароль адмін змінює через auth.UpdatePassword
// в обробнику, щоб лишитися в поточній сесії, — тут його пропускаємо (ownPassword).
func UpdateByAdmin(ctx context.Context, userID, actorID int64, changes UserChanges) (ownPassword *string, err error) {
	err = db.Transaction(ctx, func(ctx context.Context) error {
		user, err := model.Query[models.User]().WhereEq("id", userID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}

		if profile := changes.Profile; profile != nil {
			values := db.Values{"name": profile.Name, "email": profile.Email}
			if profile.VerifiedAtSent {
				values["email_verified_at"] = profile.VerifiedAt
			}
			if profile.Password != nil {
				if userID == actorID {
					ownPassword = profile.Password
				} else {
					hashed, err := hash.Make(ctx, *profile.Password)
					if err != nil {
						return err
					}
					values["password"] = hashed
				}
			}
			if err := model.Update(ctx, &user, values); err != nil {
				if db.IsUniqueViolation(err) {
					return input.Invalid("email", EmailTaken)
				}
				return err
			}
		}

		// Свої ролі змінити не можна: так легко втратити доступ до адмінки.
		if changes.Roles == nil || userID == actorID {
			return nil
		}

		// Sync прибирає й привʼязки батьків втраченої ролі (DropParentLinksOfLostRolesService).
		return access.Sync(ctx, userID, changes.Roles)
	})

	return ownPassword, err
}

// SetActive — UpdateUserActivationService: свій акаунт вимкнути не можна. Вимкнений
// виходить на наступному запиті (accounts.EnsureActive).
func SetActive(ctx context.Context, userID, actorID int64, active bool) error {
	if !active && userID == actorID {
		return input.Invalid("is_active", CannotDeactivateSelf)
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		user, err := model.Query[models.User]().WhereEq("id", userID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}

		return model.Update(ctx, &user, db.Values{"is_active": active})
	})
}

// DeleteByAdmin — DeleteUserService: не себе, не викладача неархівних курсів (вони
// пішли б каскадом зі здачами учнів) і не автора задач у виданих завданнях (учні
// втратили б задачі, які вже розвʼязують). Фото відповідей, що підуть каскадом, і
// рисунки задач автора прибираються: рядки зараз, файли після коміту.
//
// Блокування: рядок користувача, далі його курси й задачі — у порядку курс → задача,
// як скрізь. Так архівний курс не повернеться в роботу, а рисунок не додасться до
// задачі, поки акаунт видаляється.
func DeleteByAdmin(ctx context.Context, userID, actorID int64) error {
	if userID == actorID {
		return input.Invalid("user", CannotDeleteSelf)
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		user, err := model.Query[models.User]().WhereEq("id", userID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}

		courses, err := model.Query[models.Course]().WhereEq("teacher_id", userID).OrderBy("id").LockForUpdate().Get(ctx)
		if err != nil {
			return err
		}
		for _, course := range courses {
			if course.Status != models.CourseArchived {
				return input.Invalid("user", TeachesActiveCourses)
			}
		}

		if _, err := model.Query[models.Problem]().WhereEq("owner_id", userID).OrderBy("id").LockForUpdate().Get(ctx); err != nil {
			return err
		}
		issued, err := db.Table("assignment_problems").
			Join("problems", "problems.id", "=", "assignment_problems.problem_id").
			Join("assignments", "assignments.id", "=", "assignment_problems.assignment_id").
			WhereEq("problems.owner_id", userID).
			WhereNe("assignments.status", string(models.AssignmentDraft)).
			Exists(ctx)
		if err != nil {
			return err
		}
		if issued {
			return input.Invalid("user", OwnsIssuedProblems)
		}
		// Каскад мовчки викреслив би задачі з тестів НМТ (G14), навіть опублікованих.
		inTests, err := db.Table("nmt_test_problems").
			Join("problems", "problems.id", "=", "nmt_test_problems.problem_id").
			WhereEq("problems.owner_id", userID).Exists(ctx)
		if err != nil {
			return err
		}
		if inTests {
			return input.Invalid("user", "The problems of this user are used in NMT tests. Remove them from the tests first.")
		}

		// Відповіді, що зникнуть каскадом: власні як учня й усіх учнів його курсів.
		answers := db.Table("answers").Select("answers.id").
			Join("submissions", "submissions.id", "=", "answers.submission_id").
			Join("assignments", "assignments.id", "=", "submissions.assignment_id").
			Join("courses", "courses.id", "=", "assignments.course_id").
			WhereRaw("(submissions.student_id = ? or courses.teacher_id = ?)", userID, userID)
		if err := attachments.DeleteOf(ctx, model.MorphName[models.Answer](), answers); err != nil {
			return err
		}
		// Розмови, що зникнуть каскадом: власні як учня й усі розмови його курсів.
		messages := db.Table("messages").Select("messages.id").
			Join("conversations", "conversations.id", "=", "messages.conversation_id").
			Join("courses", "courses.id", "=", "conversations.course_id").
			WhereRaw("(conversations.student_id = ? or courses.teacher_id = ?)", userID, userID)
		if err := attachments.DeleteOf(ctx, model.MorphName[models.Message](), messages); err != nil {
			return err
		}
		problems := db.Table("problems").Select("id").WhereEq("owner_id", userID)
		if err := attachments.DeleteOf(ctx, model.MorphName[models.Problem](), problems); err != nil {
			return err
		}

		// Сповіщення привʼязані поліморфно, без зовнішнього ключа — каскаду немає.
		if err := notify.DeleteAllOf(ctx, userID); err != nil {
			return err
		}

		return model.Delete(ctx, &user)
	})
}
