package assignments

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/input"
	"app/models"
	"app/policies"
)

// validateTargets — отримувачі мають бути з цього курсу й у межах доступу того, хто
// видає: обмежений групами асистент видає лише своїм групам — не курсу цілком і не
// окремим учням (індивідуальних учнів він не бачить).
func validateTargets(ctx context.Context, courseID int64, viewer *policies.CourseViewer, targets Targets) error {
	if !viewer.SeesAllGroups() && (targets.Course || len(targets.StudentIDs) > 0) {
		return input.Invalid("targets", "You can issue assignments only to your groups.")
	}

	if len(targets.GroupIDs) > 0 {
		active, err := model.Query[models.StudyGroup]().
			WhereEq("course_id", courseID).
			WhereIn("id", targets.GroupIDs).
			WhereEq("is_archived", false).
			Pluck[int64](ctx, "id")
		if err != nil {
			return err
		}
		reachable := true
		for _, id := range active {
			reachable = reachable && viewer.SeesGroup(id)
		}
		if len(active) != len(targets.GroupIDs) || !reachable {
			return input.Invalid("targets.group_ids", "Choose active groups of this course.")
		}
	}

	if len(targets.StudentIDs) > 0 {
		students, err := model.Query[models.Enrollment]().
			WhereEq("course_id", courseID).
			WhereEq("role", models.EnrollmentStudent).
			WhereIn("user_id", targets.StudentIDs).
			Count(ctx)
		if err != nil {
			return err
		}
		if students != len(targets.StudentIDs) {
			return input.Invalid("targets.student_ids", "Choose students of this course.")
		}
	}

	return nil
}

// syncTargets записує отримувачів завдання. «Весь курс» — ціль з id курсу.
func syncTargets(ctx context.Context, assignment *models.Assignment, targets Targets) error {
	if _, err := model.Query[models.AssignmentTarget]().WhereEq("assignment_id", assignment.ID).Delete(ctx); err != nil {
		return err
	}

	rows := []models.AssignmentTarget{}
	if targets.Course {
		rows = append(rows, models.AssignmentTarget{TargetType: models.TargetCourse, TargetID: assignment.CourseID})
	}
	for _, id := range targets.GroupIDs {
		rows = append(rows, models.AssignmentTarget{TargetType: models.TargetGroup, TargetID: id})
	}
	for _, id := range targets.StudentIDs {
		rows = append(rows, models.AssignmentTarget{TargetType: models.TargetStudent, TargetID: id})
	}
	for i := range rows {
		rows[i].AssignmentID = assignment.ID
		if err := model.Create(ctx, &rows[i]); err != nil {
			return err
		}
	}

	return nil
}

// recipient — запис учня, якому дійде завдання.
type recipient struct {
	UserID       int64
	StudyGroupID *int64
}

// resolveRecipients — курс / групи / учні → учні курсу без дублів. Учень, що
// потрапляє під кілька способів (група + особисто), отримує одну здачу.
func resolveRecipients(ctx context.Context, courseID int64, targets Targets) ([]recipient, error) {
	if targets.isEmpty() {
		return nil, nil
	}

	query := model.Query[models.Enrollment]().
		WhereEq("course_id", courseID).
		WhereEq("role", models.EnrollmentStudent)
	if !targets.Course {
		var conditions []string
		var args []any
		if len(targets.GroupIDs) > 0 {
			conditions = append(conditions, "study_group_id in (?)")
			args = append(args, db.In(targets.GroupIDs))
		}
		if len(targets.StudentIDs) > 0 {
			conditions = append(conditions, "user_id in (?)")
			args = append(args, db.In(targets.StudentIDs))
		}
		query = query.WhereRaw(fmt.Sprintf("(%s)", strings.Join(conditions, " or ")), args...)
	}

	enrollments, err := query.OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]recipient, len(enrollments))
	for i, e := range enrollments {
		result[i] = recipient{UserID: e.UserID, StudyGroupID: e.StudyGroupID}
	}

	return result, nil
}

func userIDs(recipients []recipient) []int64 {
	ids := make([]int64, len(recipients))
	for i, r := range recipients {
		ids[i] = r.UserID
	}

	return ids
}
