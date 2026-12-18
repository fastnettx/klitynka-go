package policies

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"

	"app/models"
)

// Завдання — як AssignmentPolicy і CoursePolicy::manageAssignments у PHP. Складає й
// видає персонал курсу: викладач, асистент (обмежений — у межах своїх груп) і
// адміністратор (право courses.members.manage). Окремого «адмін може все» немає.
// Учень отримує завдання через свої здачі, а не тут.

// CanManageAssignments — персонал курсу: викладач, будь-який асистент, адміністратор.
// Обмеженого асистента далі звужують ReachableAssignments і перевірки дій.
func (v *CourseViewer) CanManageAssignments() bool { return v.isStaff() }

// ManageAssignments — список завдань курсу й створення нового.
func ManageAssignments(course *models.Course) auth.Ability[models.User] {
	return Course(course.ID, (*CourseViewer).CanManageAssignments)
}

// ReachableAssignments — умова SQL (про таблицю assignments) для завдань, до яких
// дотягується персонал курсу; порожній рядок — усі. Асистент, обмежений групами, бачить
// лише ті, де немає отримувачів поза його групами (інакше він побачив би чужих учнів):
// свої чернетки й завдання, видані лише його групам. Чернетка — робочий матеріал
// автора: інші обмежені асистенти її не бачать, навіть якщо вона адресована їхнім групам.
func ReachableAssignments(viewer *CourseViewer) (string, []any) {
	if viewer.SeesAllGroups() {
		return "", nil
	}

	groupIDs := viewer.VisibleGroupIDs()
	if len(groupIDs) == 0 {
		// Як whereNotIn([]) у Laravel: кожна ціль «поза групами», тож нічого не досяжно.
		return "false", nil
	}

	return `not exists (
			select 1 from assignment_targets
			where assignment_targets.assignment_id = assignments.id
			  and (assignment_targets.target_type <> ? or assignment_targets.target_id not in (?))
		)
		and (
			assignments.created_by = ?
			or (assignments.status <> ? and exists (
				select 1 from assignment_targets where assignment_targets.assignment_id = assignments.id
			))
		)`, []any{models.TargetGroup, db.In(groupIDs), viewer.UserID, models.AssignmentDraft}
}

// ViewAssignment — той, хто бачить завдання. Ним же перевіряються зміна, публікація,
// закриття й видалення чернетки: що саме дозволено зараз, вирішують дії.
func ViewAssignment(assignment *models.Assignment) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		viewer, err := LoadCourseViewer(ctx, assignment.CourseID, user.ID)
		if err != nil {
			return err
		}
		reachable, err := CanReachAssignment(ctx, viewer, assignment.ID)
		if err != nil {
			return err
		}

		return auth.Allow(reachable)
	}
}

// UpdateAssignment — змінити, опублікувати чи закрити.
func UpdateAssignment(assignment *models.Assignment) auth.Ability[models.User] {
	return ViewAssignment(assignment)
}

// DeleteAssignment — видалити чернетку.
func DeleteAssignment(assignment *models.Assignment) auth.Ability[models.User] {
	return ViewAssignment(assignment)
}

// CanReachAssignment — чи персонал курсу дотягується до завдання.
func CanReachAssignment(ctx context.Context, viewer *CourseViewer, assignmentID int64) (bool, error) {
	if !viewer.CanManageAssignments() {
		return false, nil
	}
	clause, args := ReachableAssignments(viewer)
	if clause == "" {
		return true, nil
	}

	found, err := db.Select[bool](ctx,
		"select exists (select 1 from assignments where assignments.id = ? and "+clause+")",
		append([]any{assignmentID}, args...)...)
	if err != nil {
		return false, err
	}

	return len(found) == 1 && found[0], nil
}
