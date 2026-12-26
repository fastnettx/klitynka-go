package policies

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"

	"app/access"
	"app/models"
)

// Цікаві задачі (G10). Розділ бачать учні, викладачі й адміністратори; відповідає і
// збирає зірки лише учень. Батьки бачать зірки дитини в її прогресі, а сам розділ — ні.

// PuzzleViewer — що людина може в розділі головоломок.
type PuzzleViewer struct {
	// Solver — учень: відповідає й збирає зірки.
	Solver bool
	// Staff — викладач чи адміністратор: дивиться головоломки без відповіді.
	Staff bool
}

// LoadPuzzleViewer читає глобальні ролі користувача.
func LoadPuzzleViewer(ctx context.Context, userID int64) (PuzzleViewer, error) {
	roles, err := access.RolesOf(ctx, userID)
	if err != nil {
		return PuzzleViewer{}, err
	}

	viewer := PuzzleViewer{}
	for _, role := range roles {
		switch role {
		case access.Student:
			viewer.Solver = true
		case access.Teacher, access.Admin:
			viewer.Staff = true
		}
	}

	return viewer, nil
}

// CanView — учень або персонал.
func (v PuzzleViewer) CanView() bool { return v.Solver || v.Staff }

// CanOpen — опубліковану бачать усі, і гість теж (розділ відкритий); архівну — лише учень, який її
// вже розвʼязав (у списку «Розвʼязані»), і персонал; чернетку — ніхто поза адмінкою.
func (v PuzzleViewer) CanOpen(puzzle *models.Puzzle, solved bool) bool {
	switch puzzle.Status {
	case models.PuzzlePublished:
		return true
	case models.PuzzleArchived:
		return v.Staff || (v.Solver && solved)
	default:
		return false
	}
}

// Puzzles — правило розділу: allowed уже обчислено з PuzzleViewer.
func Puzzles(allowed bool) auth.Ability[models.User] {
	return func(context.Context, *models.User) error { return auth.Allow(allowed) }
}

// ViewLeaderboard — рейтинг курсу бачать його учасники (і той, хто має право
// переглядати курси), як і сам курс.
func ViewLeaderboard(course *models.Course) auth.Ability[models.User] {
	return ViewCourse(course)
}

// RedeemBonusLesson — «Проведено» відмічає викладач курсу, де цей учень вчиться, або
// адміністратор (bonus-lessons.manage). Асистент — ні: заняття проводить викладач.
func RedeemBonusLesson(bonus *models.BonusLesson) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		can, err := access.Can(ctx, user.ID, access.BonusLessonsManage)
		if err != nil {
			return err
		}
		if can {
			return nil
		}

		teaches, err := TeachesStudent(ctx, user.ID, bonus.UserID)
		if err != nil {
			return err
		}

		return auth.Allow(teaches)
	}
}

// TeachesStudent — чи є teacherID викладачем курсу, де studentID записаний учнем.
func TeachesStudent(ctx context.Context, teacherID, studentID int64) (bool, error) {
	return db.Table("enrollments as mine").
		Join("enrollments as theirs", "theirs.course_id", "=", "mine.course_id").
		WhereEq("mine.user_id", teacherID).
		WhereEq("mine.role", models.EnrollmentTeacher).
		WhereEq("theirs.user_id", studentID).
		WhereEq("theirs.role", models.EnrollmentStudent).
		Exists(ctx)
}
