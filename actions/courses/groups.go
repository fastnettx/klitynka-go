package courses

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/input"
	"app/models"
)

const groupNameTaken = "A group with this name already exists in the course."

// CreateGroup — нова група зі своїм кодом для вступу. Однакову назву в курсі ловить
// і валідація, і унікальний індекс (дві вкладки одночасно). Унікальний і код: якщо
// паралельна вставка встигла взяти той самий код, пробуємо з новим, а не кажемо
// про зайняту назву.
func CreateGroup(ctx context.Context, course *models.Course, name string, color models.GroupColor) (models.StudyGroup, error) {
	for range codeAttempts {
		group := models.StudyGroup{CourseID: course.ID, Name: name, Color: color}

		err := db.Transaction(ctx, func(ctx context.Context) error {
			code, err := generateCode(ctx, groupCodeLength)
			if err != nil {
				return err
			}
			group.InviteCode = code

			return model.Create(ctx, &group)
		})
		if !db.IsUniqueViolation(err) {
			return group, err
		}

		taken, err := groupNameExists(ctx, course.ID, name)
		if err != nil {
			return group, err
		}
		if taken {
			return group, input.Invalid("name", groupNameTaken)
		}
	}

	return models.StudyGroup{}, errNoUniqueCode
}

func groupNameExists(ctx context.Context, courseID int64, name string) (bool, error) {
	return model.Query[models.StudyGroup]().WhereEq("course_id", courseID).WhereEq("name", name).Exists(ctx)
}

// UpdateGroup змінює назву й колір (і архівної групи теж).
func UpdateGroup(ctx context.Context, group *models.StudyGroup, name string, color models.GroupColor) error {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		return model.Update(ctx, group, db.Values{"name": name, "color": color})
	})
	if db.IsUniqueViolation(err) {
		return input.Invalid("name", groupNameTaken)
	}

	return err
}

// RegenerateCode дає групі новий код; старий перестає діяти одразу. Збіг коду з
// паралельно створеним — нова спроба, як у CreateGroup.
func RegenerateCode(ctx context.Context, group *models.StudyGroup) error {
	for range codeAttempts {
		err := db.Transaction(ctx, func(ctx context.Context) error {
			code, err := generateCode(ctx, groupCodeLength)
			if err != nil {
				return err
			}

			return model.Update(ctx, group, db.Values{"invite_code": code})
		})
		if !db.IsUniqueViolation(err) {
			return err
		}
	}

	return errNoUniqueCode
}

func lockGroup(ctx context.Context, groupID int64) (models.StudyGroup, error) {
	return model.Query[models.StudyGroup]().WhereEq("id", groupID).LockForUpdate().First(ctx)
}

// ArchiveGroup переносить групу в архів, а її учнів — в іншу активну групу курсу або
// в індивідуальні (moveTo == nil). Блокування: група → цільова група → записи учнів,
// як у переводі учня. Обмеження асистента групою лишається.
func ArchiveGroup(ctx context.Context, group *models.StudyGroup, moveTo *int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		fresh, err := lockGroup(ctx, group.ID)
		if err != nil {
			return err
		}
		if fresh.IsArchived {
			return input.Invalid("group", "The group is already archived.")
		}

		if moveTo != nil {
			target, err := model.Query[models.StudyGroup]().
				WhereEq("id", *moveTo).
				WhereEq("course_id", fresh.CourseID).
				WhereNe("id", fresh.ID).
				LockForUpdate().
				First(ctx)
			if db.IsNotFound(err) || err == nil && target.IsArchived {
				return input.Invalid("move_to_group_id", "Choose another active group of this course.")
			}
			if err != nil {
				return err
			}
		}

		students, err := model.Query[models.Enrollment]().
			WhereEq("study_group_id", fresh.ID).
			WhereEq("role", models.EnrollmentStudent).
			LockForUpdate().
			Get(ctx)
		if err != nil {
			return err
		}

		for i := range students {
			if err := model.Update(ctx, &students[i], db.Values{"study_group_id": moveTo}); err != nil {
				return err
			}
			if err := grantOpenAssignments(ctx, &students[i]); err != nil {
				return err
			}
		}

		if err := model.Update(ctx, &fresh, db.Values{"is_archived": true}); err != nil {
			return err
		}
		*group = fresh

		return nil
	})
}

// RestoreGroup повертає групу з архіву порожньою: код знову діє, учнів переводять вручну.
func RestoreGroup(ctx context.Context, group *models.StudyGroup) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		fresh, err := lockGroup(ctx, group.ID)
		if err != nil {
			return err
		}
		if err := model.Update(ctx, &fresh, db.Values{"is_archived": false}); err != nil {
			return err
		}
		*group = fresh

		return nil
	})
}

// DeleteGroup видаляє лише порожню групу, до якої не привʼязаний асистент: каскад
// зробив би обмеженого асистента необмеженим.
func DeleteGroup(ctx context.Context, group *models.StudyGroup) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		fresh, err := lockGroup(ctx, group.ID)
		if err != nil {
			return err
		}

		hasStudents, err := model.Query[models.Enrollment]().
			WhereEq("study_group_id", fresh.ID).
			WhereEq("role", models.EnrollmentStudent).
			Exists(ctx)
		if err != nil {
			return err
		}
		if hasStudents {
			return input.Invalid("group", "Archive the group instead: it still has students.")
		}

		limitsAssistant, err := db.Table("assistant_groups").WhereEq("study_group_id", fresh.ID).Exists(ctx)
		if err != nil {
			return err
		}
		if limitsAssistant {
			return input.Invalid("group", "An assistant is limited to this group. Change their access first.")
		}

		return model.Delete(ctx, &fresh)
	})
}
