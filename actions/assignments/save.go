package assignments

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/input"
	"app/models"
	"app/policies"
)

// Create — нове завдання, завжди чернетка: учні його не бачать, доки не опублікують.
func Create(ctx context.Context, course *models.Course, viewer *policies.CourseViewer, fields Fields) (models.Assignment, error) {
	var assignment models.Assignment
	if err := ensureStaff(viewer); err != nil {
		return assignment, err
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		// Під замком курсу тема й отримувачі не зникнуть до кінця збереження.
		if err := lockRoster(ctx, course.ID); err != nil {
			return err
		}
		if err := assertTopic(ctx, course.ID, fields.TopicID); err != nil {
			return err
		}
		if err := validateTargets(ctx, course.ID, viewer, fields.Targets); err != nil {
			return err
		}

		assignment = models.Assignment{
			CourseID:         course.ID,
			TopicID:          fields.TopicID,
			Title:            fields.Title,
			Instructions:     fields.Instructions,
			Kind:             fields.Kind,
			Status:           models.AssignmentDraft,
			DueAt:            fields.DueAt,
			AllowLate:        fields.AllowLate,
			AttemptsLimit:    fields.AttemptsLimit,
			ShowAnswersAfter: fields.ShowAnswersAfter,
			CreatedBy:        &viewer.UserID,
		}
		if err := model.Create(ctx, &assignment); err != nil {
			return err
		}
		if err := syncItems(ctx, &assignment, viewer.UserID, fields.Items); err != nil {
			return err
		}

		return syncTargets(ctx, &assignment, fields.Targets)
	})

	return assignment, err
}

// Update — чернетка змінюється повністю. Після публікації — лише назва, інструкція,
// тема, дедлайн і дозвіл здавати пізніше; задачі, бали, вид, спроби й показ відповідей
// уже зафіксовані, бо учні працюють саме з ними. Отримувачів після публікації можна
// лише додати — і нові отримують завдання одразу.
func Update(ctx context.Context, assignment *models.Assignment, viewer *policies.CourseViewer, fields Fields) error {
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
		if err := assertTopic(ctx, locked.CourseID, fields.TopicID); err != nil {
			return err
		}

		current, err := targetsOf(ctx, locked.ID)
		if err != nil {
			return err
		}
		targetsChanged := !current.equals(fields.Targets)
		// У чернетці перевіряємо весь новий список. Після публікації — лише доданих:
		// уже видану групу могли відтоді перенести в архів.
		if targetsChanged {
			check := fields.Targets
			if locked.Status != models.AssignmentDraft {
				check = fields.Targets.without(current)
			}
			if err := validateTargets(ctx, locked.CourseID, viewer, check); err != nil {
				return err
			}
		}

		values := db.Values{
			"topic_id":     fields.TopicID,
			"title":        fields.Title,
			"instructions": fields.Instructions,
			"due_at":       fields.DueAt,
			"allow_late":   fields.AllowLate,
		}

		if locked.Status == models.AssignmentDraft {
			values["kind"] = fields.Kind
			values["attempts_limit"] = fields.AttemptsLimit
			values["show_answers_after"] = fields.ShowAnswersAfter
			if err := model.Update(ctx, &locked, values); err != nil {
				return err
			}
			if err := syncItems(ctx, &locked, viewer.UserID, fields.Items); err != nil {
				return err
			}

			return syncTargets(ctx, &locked, fields.Targets)
		}

		if err := assertFrozenFieldsKept(ctx, &locked, fields); err != nil {
			return err
		}
		dueChanged := !sameMoment(locked.DueAt, fields.DueAt)
		if err := model.Update(ctx, &locked, values); err != nil {
			return err
		}
		// Нагадування — про конкретний дедлайн: перенесли його — учні, які ще не здали,
		// отримають нагадування й перед новим.
		if dueChanged {
			if _, err := model.Query[models.Submission]().
				WhereEq("assignment_id", locked.ID).
				WhereNotNull("deadline_reminded_at").
				Update(ctx, db.Values{"deadline_reminded_at": nil}); err != nil {
				return err
			}
		}
		if targetsChanged {
			return addRecipients(ctx, &locked, current, fields.Targets)
		}

		return nil
	})
}

// sameMoment — як isDirty у Laravel для дат: порівнюються секунди, не наносекунди.
func sameMoment(a, b *time.Time) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}

	return a.Truncate(time.Second).Equal(b.Truncate(time.Second))
}

func assertFrozenFieldsKept(ctx context.Context, assignment *models.Assignment, fields Fields) error {
	items, err := model.Query[models.AssignmentProblem]().
		WhereEq("assignment_id", assignment.ID).
		OrderBy("position").
		Get(ctx)
	if err != nil {
		return err
	}

	sameItems := len(items) == len(fields.Items)
	for i := 0; sameItems && i < len(items); i++ {
		sameItems = items[i].ProblemID == fields.Items[i].ProblemID && items[i].Points == fields.Items[i].Points
	}

	changed := []string{}
	if !sameItems {
		changed = append(changed, "problems")
	}
	if assignment.Kind != fields.Kind {
		changed = append(changed, "kind")
	}
	if assignment.AttemptsLimit != fields.AttemptsLimit {
		changed = append(changed, "attempts_limit")
	}
	if assignment.ShowAnswersAfter != fields.ShowAnswersAfter {
		changed = append(changed, "show_answers_after")
	}
	if len(changed) > 0 {
		return invalidMany(changed, "After publishing only the title, instructions, topic and deadline can change.")
	}

	return nil
}

func addRecipients(ctx context.Context, assignment *models.Assignment, current, targets Targets) error {
	if !targets.covers(current) {
		return input.Invalid("targets", "Recipients cannot be removed after publishing.")
	}
	if assignment.Status != models.AssignmentPublished {
		return input.Invalid("targets", "The assignment is closed. Recipients cannot be added.")
	}
	if err := syncTargets(ctx, assignment, targets); err != nil {
		return err
	}

	recipients, err := resolveRecipients(ctx, assignment.CourseID, targets)
	if err != nil {
		return err
	}

	return issue(ctx, assignment, userIDs(recipients))
}
