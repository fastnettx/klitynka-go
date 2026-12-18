package assignments

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/input"
	"app/models"
	"app/policies"
)

// Publish видає завдання: кожен отримувач отримує здачу `assigned`. Отримувачів
// перевіряємо ще раз — від збереження чернетки групу могли заархівувати, а публікує,
// можливо, інша людина.
func Publish(ctx context.Context, assignment *models.Assignment, viewer *policies.CourseViewer) error {
	if err := ensureStaff(viewer); err != nil {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := lockRoster(ctx, assignment.CourseID); err != nil {
			return err
		}
		locked, err := lockAssignment(ctx, assignment.ID)
		if err != nil {
			return err
		}
		if locked.Status != models.AssignmentDraft {
			return input.Invalid("assignment", "The assignment is already published.")
		}

		problemIDs, err := model.Query[models.AssignmentProblem]().
			WhereEq("assignment_id", locked.ID).
			OrderBy("position").
			Pluck[int64](ctx, "problem_id")
		if err != nil {
			return err
		}
		if len(problemIDs) == 0 {
			return input.Invalid("problems", "Add at least one problem.")
		}
		if locked.DueAt != nil && locked.DueAt.Before(date.Now(ctx)) {
			return input.Invalid("due_at", "The deadline has already passed. Choose a later one.")
		}

		targets, err := targetsOf(ctx, locked.ID)
		if err != nil {
			return err
		}
		if targets.isEmpty() {
			return input.Invalid("targets", "Choose who gets the assignment.")
		}
		if err := validateTargets(ctx, locked.CourseID, viewer, targets); err != nil {
			return err
		}

		// Відповіді задач фіксуються з публікацією: блокуємо задачі, щоб одночасна
		// зміна відповіді в банку (вона бере FOR UPDATE) не проскочила повз перевірку.
		// Спільного замка досить, і він не конфліктує з KEY SHARE, який бере вставка
		// відповіді учня: FOR UPDATE тут чекав би на здачу, що сама чекає на курс.
		if _, err := model.Query[models.Problem]().WhereIn("id", problemIDs).OrderBy("id").SharedLock().Get(ctx); err != nil {
			return err
		}

		if err := model.Update(ctx, &locked, db.Values{
			"status":       models.AssignmentPublished,
			"published_at": date.Now(ctx),
		}); err != nil {
			return err
		}

		recipients, err := resolveRecipients(ctx, locked.CourseID, targets)
		if err != nil {
			return err
		}

		return issue(ctx, &locked, userIDs(recipients))
	})
}

// Close — закрите завдання більше не приходить новачкам і не приймає здач.
func Close(ctx context.Context, assignment *models.Assignment) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		locked, err := lockAssignment(ctx, assignment.ID)
		if err != nil {
			return err
		}
		if locked.Status != models.AssignmentPublished {
			return input.Invalid("assignment", "Only a published assignment can be closed.")
		}

		return model.Update(ctx, &locked, db.Values{
			"status":    models.AssignmentClosed,
			"closed_at": date.Now(ctx),
		})
	})
}

// Delete — лише чернетку: опубліковане завдання вже має здачі учнів, тож його тільки
// закривають. Задачі й цілі йдуть каскадом у базі.
func Delete(ctx context.Context, assignment *models.Assignment) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		locked, err := lockAssignment(ctx, assignment.ID)
		if err != nil {
			return err
		}
		if locked.Status != models.AssignmentDraft {
			return input.Invalid("assignment", "Only a draft can be deleted. Close a published assignment instead.")
		}

		return model.Delete(ctx, &locked)
	})
}
