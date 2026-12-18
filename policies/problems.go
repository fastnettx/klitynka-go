package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/access"
	"app/models"
)

// Задачі — як ProblemPolicy у PHP: банк особистий; адміністратор (problems.manage)
// може відкрити й виправити будь-яку задачу, але дублювати — лише власник. Відмова —
// завжди 403, без маскування під 404.

func allowedTo(permission access.Permission) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		can, err := access.Can(ctx, user.ID, permission)
		if err != nil {
			return err
		}

		return auth.Allow(can)
	}
}

// ViewProblems — свій банк (список, теги) і створення задач.
func ViewProblems() auth.Ability[models.User] { return allowedTo(access.ProblemsCreate) }

// CreateProblem — те саме право, що й банк.
func CreateProblem() auth.Ability[models.User] { return allowedTo(access.ProblemsCreate) }

// UpdateProblem — власник або адміністратор банку; ним же перевіряються перегляд,
// архів, видалення й рисунки.
func UpdateProblem(problem *models.Problem) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if problem.OwnerID == user.ID {
			return nil
		}

		return allowedTo(access.ProblemsManage)(ctx, user)
	}
}

// DuplicateProblem — лише власник, який досі може мати банк.
func DuplicateProblem(problem *models.Problem) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if problem.OwnerID != user.ID {
			return auth.Allow(false)
		}

		return allowedTo(access.ProblemsCreate)(ctx, user)
	}
}
