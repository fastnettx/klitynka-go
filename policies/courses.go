// Package policies — хто що може в курсах. Дві осі, як у PHP-версії: глобальне право
// (адміністратор) і роль у конкретному курсі (викладач, асистент, учень).
package policies

import (
	"context"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/access"
	"app/models"
)

// CourseViewer — усе, що потрібно для рішень про один курс і одного користувача:
// глобальні права й запис у курсі. Збирається одним викликом LoadCourseViewer, тож
// сторінка курсу рахує десяток прапорців «можна / не можна» без зайвих запитів.
type CourseViewer struct {
	UserID      int64
	permissions []access.Permission
	// Enrollment — запис користувача в курсі або nil.
	Enrollment *models.Enrollment
	// assistantGroups — групи, якими обмежено асистента; порожньо — без обмежень.
	assistantGroups []int64
}

// LoadCourseViewer читає права користувача і його запис у курсі разом із групами асистента.
func LoadCourseViewer(ctx context.Context, courseID, userID int64) (*CourseViewer, error) {
	permissions, err := access.PermissionsOf(ctx, userID)
	if err != nil {
		return nil, err
	}

	viewer := &CourseViewer{UserID: userID, permissions: permissions}

	enrollment, err := model.Query[models.Enrollment]().
		WhereEq("course_id", courseID).
		WhereEq("user_id", userID).
		First(ctx)
	if db.IsNotFound(err) {
		return viewer, nil
	}
	if err != nil {
		return nil, err
	}
	viewer.Enrollment = &enrollment

	if enrollment.Role == models.EnrollmentAssistant {
		viewer.assistantGroups, err = db.Table("assistant_groups").
			WhereEq("enrollment_id", enrollment.ID).
			OrderBy("study_group_id").
			Pluck[int64](ctx, "study_group_id")
		if err != nil {
			return nil, err
		}
	}

	return viewer, nil
}

func (v *CourseViewer) can(permission access.Permission) bool {
	return slices.Contains(v.permissions, permission)
}

// Role — роль у курсі або "" для того, хто в курсі не записаний.
func (v *CourseViewer) Role() models.EnrollmentRole {
	if v.Enrollment == nil {
		return ""
	}

	return v.Enrollment.Role
}

func (v *CourseViewer) isTeacher() bool   { return v.Role() == models.EnrollmentTeacher }
func (v *CourseViewer) isAssistant() bool { return v.Role() == models.EnrollmentAssistant }

func (v *CourseViewer) CanView() bool {
	return v.can(access.CoursesView) || v.Enrollment != nil
}

func (v *CourseViewer) CanUpdate() bool  { return v.can(access.CoursesUpdate) || v.isTeacher() }
func (v *CourseViewer) CanDelete() bool  { return v.can(access.CoursesDelete) || v.isTeacher() }
func (v *CourseViewer) CanArchive() bool { return v.can(access.CoursesArchive) || v.isTeacher() }

// CanManageTopics — теми веде і асистент, навіть обмежений групами.
func (v *CourseViewer) CanManageTopics() bool {
	return v.can(access.TopicsManage) || v.isTeacher() || v.isAssistant()
}

func (v *CourseViewer) CanViewMembers() bool {
	return v.can(access.CoursesMembersManage) || v.isTeacher() || v.isAssistant()
}

func (v *CourseViewer) CanManageMembers() bool {
	return v.can(access.CoursesMembersManage) || v.isTeacher()
}

// isStaff — адміністратор, викладач або будь-який асистент: бачать групи й учнів.
func (v *CourseViewer) isStaff() bool {
	return v.can(access.CoursesMembersManage) || v.isTeacher() || v.isAssistant()
}

// actsAsTeacher — адміністратор або викладач курсу: керують групами й учнями.
// Нотатки — окремо: їх бачить лише викладач курсу (CanManageNotes).
func (v *CourseViewer) actsAsTeacher() bool {
	return v.can(access.CoursesMembersManage) || v.isTeacher()
}

// SeesAllGroups — усі групи й індивідуальні учні; обмежений асистент — ні.
func (v *CourseViewer) SeesAllGroups() bool {
	return v.actsAsTeacher() || v.isAssistant() && len(v.assistantGroups) == 0
}

// VisibleGroupIDs — групи, якими обмежено асистента; nil — бачить усі.
func (v *CourseViewer) VisibleGroupIDs() []int64 {
	if v.SeesAllGroups() {
		return nil
	}

	return v.assistantGroups
}

// AssistantGroupIDs — групи асистента, як їх показують учаснику (порожньо — без обмежень).
func (v *CourseViewer) AssistantGroupIDs() []int64 {
	if v.assistantGroups == nil {
		return []int64{}
	}

	return v.assistantGroups
}

// SeesGroup — чи бачить персонал курсу цю групу.
func (v *CourseViewer) SeesGroup(groupID int64) bool {
	return v.isStaff() && (v.SeesAllGroups() || slices.Contains(v.assistantGroups, groupID))
}

// SeesStudentIn — чи бачить учня з такою групою (nil — індивідуальний).
func (v *CourseViewer) SeesStudentIn(groupID *int64) bool {
	if groupID == nil {
		return v.isStaff() && v.SeesAllGroups()
	}

	return v.SeesGroup(*groupID)
}

func (v *CourseViewer) CanViewStudents() bool   { return v.isStaff() }
func (v *CourseViewer) CanManageStudents() bool { return v.actsAsTeacher() }

// CanManageNotes — лише викладач курсу. Адміністратор нотаток не бачить.
func (v *CourseViewer) CanManageNotes() bool { return v.isTeacher() }

// CanManageInvites — той, хто бачить індивідуальних учнів.
func (v *CourseViewer) CanManageInvites() bool { return v.isStaff() && v.SeesAllGroups() }

// CreateCourse — схвалений викладач або адміністратор.
func CreateCourse() auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		can, err := access.Can(ctx, user.ID, access.CoursesCreate)
		if err != nil {
			return err
		}

		return auth.Allow(can)
	}
}

// Course повертає правило курсу: check вирішує за зібраним CourseViewer.
func Course(courseID int64, check func(*CourseViewer) bool) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		viewer, err := LoadCourseViewer(ctx, courseID, user.ID)
		if err != nil {
			return err
		}

		return auth.Allow(check(viewer))
	}
}

func ViewCourse(course *models.Course) auth.Ability[models.User] {
	return Course(course.ID, (*CourseViewer).CanView)
}

func UpdateCourse(course *models.Course) auth.Ability[models.User] {
	return Course(course.ID, (*CourseViewer).CanUpdate)
}

func DeleteCourse(course *models.Course) auth.Ability[models.User] {
	return Course(course.ID, (*CourseViewer).CanDelete)
}

func ArchiveCourse(course *models.Course) auth.Ability[models.User] {
	return Course(course.ID, (*CourseViewer).CanArchive)
}

func ManageTopics(course *models.Course) auth.Ability[models.User] {
	return Course(course.ID, (*CourseViewer).CanManageTopics)
}

func ManageMembers(course *models.Course) auth.Ability[models.User] {
	return Course(course.ID, (*CourseViewer).CanManageMembers)
}

func ViewStudents(course *models.Course) auth.Ability[models.User] {
	return Course(course.ID, (*CourseViewer).CanViewStudents)
}

func ManageStudents(course *models.Course) auth.Ability[models.User] {
	return Course(course.ID, (*CourseViewer).CanManageStudents)
}

func ManageNotes(course *models.Course) auth.Ability[models.User] {
	return Course(course.ID, (*CourseViewer).CanManageNotes)
}

func ManageInvites(course *models.Course) auth.Ability[models.User] {
	return Course(course.ID, (*CourseViewer).CanManageInvites)
}

// ManageTopic — тема рахується від свого курсу: чужу тему за id не змінити.
func ManageTopic(topic *models.Topic) auth.Ability[models.User] {
	return Course(topic.CourseID, (*CourseViewer).CanManageTopics)
}

// ManageGroup — змінити, заархівувати, повернути, видалити: адміністратор або викладач.
func ManageGroup(group *models.StudyGroup) auth.Ability[models.User] {
	return Course(group.CourseID, (*CourseViewer).CanManageStudents)
}

// RegenerateGroupCode — і асистент, але лише своєї групи.
func RegenerateGroupCode(group *models.StudyGroup) auth.Ability[models.User] {
	return Course(group.CourseID, func(v *CourseViewer) bool { return v.SeesGroup(group.ID) })
}

func DeleteInvite(invite *models.CourseInvite) auth.Ability[models.User] {
	return Course(invite.CourseID, (*CourseViewer).CanManageInvites)
}

// DeleteStudentNote — автор нотатки, поки він викладач цього курсу.
func DeleteStudentNote(note *models.StudentNote) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if note.AuthorID == nil || *note.AuthorID != user.ID {
			return auth.Allow(false)
		}

		enrollment, err := model.Find[models.Enrollment](ctx, note.EnrollmentID)
		if err != nil {
			return err
		}

		return Course(enrollment.CourseID, (*CourseViewer).CanManageNotes)(ctx, user)
	}
}
