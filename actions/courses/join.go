package courses

import (
	"context"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/access"
	"app/input"
	"app/models"
)

const (
	codeDoesNotWork = "This code does not work. Check it with your teacher."
	courseArchived  = "This course is archived. Ask your teacher."
	alreadyInCourse = "You are already in this course."
)

// Joined — куди потрапив учень: курс і група (nil — індивідуально).
type Joined struct {
	Course models.Course
	Group  *models.StudyGroup
}

// Join записує учня в курс за кодом групи або індивідуальним запрошенням. Спершу
// шукається група, потім запрошення. Невідомий код і код архівної групи дають одну
// й ту саму відповідь, щоб перебором не дізнатися, які коди були. Невдала спроба
// запрошення не витрачає.
func Join(ctx context.Context, user *models.User, code string) (Joined, error) {
	var joined Joined

	student, err := access.HasRole(ctx, user.ID, access.Student)
	if err != nil {
		return joined, err
	}
	if !student {
		return joined, input.Invalid("code", "Only student accounts can join a course.")
	}

	code = NormalizeCode(code)

	err = db.Transaction(ctx, func(ctx context.Context) error {
		group, err := model.Query[models.StudyGroup]().WhereEq("invite_code", code).LockForUpdate().First(ctx)
		if err == nil {
			joined.Group = &group

			return joinGroup(ctx, user, &group, &joined.Course)
		}
		if !db.IsNotFound(err) {
			return err
		}

		invite, err := model.Query[models.CourseInvite]().WhereEq("code", code).LockForUpdate().First(ctx)
		if db.IsNotFound(err) {
			return input.Invalid("code", codeDoesNotWork)
		}
		if err != nil {
			return err
		}

		return joinByInvite(ctx, user, &invite, &joined.Course)
	})
	if db.IsUniqueViolation(err) {
		// Друга вкладка встигла першою: запис у курс уже є.
		return joined, input.Invalid("code", alreadyInCourse)
	}

	return joined, err
}

func joinGroup(ctx context.Context, user *models.User, group *models.StudyGroup, course *models.Course) error {
	if group.IsArchived {
		return input.Invalid("code", codeDoesNotWork)
	}

	var err error
	if *course, err = model.Find[models.Course](ctx, group.CourseID); err != nil {
		return err
	}
	if course.Status == models.CourseArchived {
		return input.Invalid("code", courseArchived)
	}

	return enroll(ctx, user, course.ID, &group.ID)
}

// joinByInvite — порядок перевірок як у PHP: архівний курс раніше за «використане».
func joinByInvite(ctx context.Context, user *models.User, invite *models.CourseInvite, course *models.Course) error {
	var err error
	if *course, err = model.Find[models.Course](ctx, invite.CourseID); err != nil {
		return err
	}

	if course.Status == models.CourseArchived {
		return input.Invalid("code", courseArchived)
	}
	if invite.UsedAt != nil {
		return input.Invalid("code", "This invite has already been used. Ask your teacher for a new one.")
	}
	if InviteStatus(ctx, invite) == InviteExpired {
		return input.Invalid("code", "This invite has expired. Ask your teacher for a new one.")
	}
	if invite.Email != nil && !strings.EqualFold(*invite.Email, user.Email) {
		return input.Invalid("code", "This invite was issued for another account.")
	}

	if err := enroll(ctx, user, course.ID, nil); err != nil {
		return err
	}

	return model.Update(ctx, invite, db.Values{"used_at": date.Now(ctx), "used_by": user.ID})
}

// enroll записує учня; якщо він уже в курсі в будь-якій ролі — відмова.
func enroll(ctx context.Context, user *models.User, courseID int64, groupID *int64) error {
	member, err := model.Query[models.Enrollment]().
		WhereEq("course_id", courseID).
		WhereEq("user_id", user.ID).
		Exists(ctx)
	if err != nil {
		return err
	}
	if member {
		return input.Invalid("code", alreadyInCourse)
	}

	enrollment := models.Enrollment{
		CourseID:     courseID,
		UserID:       user.ID,
		Role:         models.EnrollmentStudent,
		StudyGroupID: groupID,
		JoinedAt:     date.Now(ctx),
	}
	if err := model.Create(ctx, &enrollment); err != nil {
		return err
	}

	return grantOpenAssignments(ctx, &enrollment)
}
