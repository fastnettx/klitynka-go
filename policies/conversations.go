package policies

import (
	"context"
	"net/http"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Розмова учня з викладачами курсу (G16). Читають і пишуть сам учень та персонал
// курсу, який бачить цього учня (викладач; асистент — за своїми групами, як у
// перевірці робіт). Батьки учня розмову лише читають. Адміністратор, не записаний у
// курс, розмови не бачить: чужу розмову він відкриває тільки зі скарги в адмінці.
// Сторонньому — 404, а не 403: навіть існування розмови не розкриваємо.

// ConversationSide — з якого боку людина в розмові.
type ConversationSide string

const (
	SideStudent ConversationSide = "student"
	SideStaff   ConversationSide = "staff"
	SideParent  ConversationSide = "parent"
)

// ConversationViewer — рішення про одну розмову й одного користувача.
type ConversationViewer struct {
	UserID int64
	Side   ConversationSide
	// Open — учень досі в курсі, а курс активний: у розмову можна писати.
	Open bool
	// ClosedReason — чому писати не можна (для підпису на сторінці): "left" | "archived".
	ClosedReason string
	// Reviewer — не персонал курсу, а той, хто взяв роботу учня з черги відкритих
	// курсів (G17): пише як персонал, але учня бачить лише на імʼя.
	Reviewer bool
}

// CanWrite — пишуть учень і персонал, поки розмова відкрита. Батьки — ніколи.
func (v *ConversationViewer) CanWrite() bool {
	return v.Open && (v.Side == SideStudent || v.Side == SideStaff)
}

// LoadConversationViewer — хто цей користувач у розмові. Сторонній — помилка 404.
func LoadConversationViewer(ctx context.Context, conversation *models.Conversation, user *models.User) (*ConversationViewer, error) {
	viewer := &ConversationViewer{UserID: user.ID}

	status, err := db.Table("courses").WhereEq("id", conversation.CourseID).Value[models.CourseStatus](ctx, "status")
	if err != nil {
		return nil, err
	}
	enrolled, groupID, err := studentEnrollment(ctx, conversation.CourseID, conversation.StudentID)
	if err != nil {
		return nil, err
	}
	switch {
	case !enrolled:
		viewer.ClosedReason = "left"
	case status != models.CourseActive:
		viewer.ClosedReason = "archived"
	default:
		viewer.Open = true
	}

	if user.ID == conversation.StudentID {
		viewer.Side = SideStudent

		return viewer, nil
	}

	course, err := LoadCourseViewer(ctx, conversation.CourseID, user.ID)
	if err != nil {
		return nil, err
	}
	if course.teachesStudent(enrolled, groupID) {
		viewer.Side = SideStaff

		return viewer, nil
	}
	// Відкритий курс (G17): з боку курсу ще й ті, хто брав роботи цього учня з черги.
	reviewer, err := TookWorkOf(ctx, conversation.CourseID, conversation.StudentID, user)
	if err != nil {
		return nil, err
	}
	if reviewer {
		viewer.Side, viewer.Reviewer = SideStaff, true

		return viewer, nil
	}

	parent, err := IsParentOf(ctx, user.ID, conversation.StudentID)
	if err != nil {
		return nil, err
	}
	if parent {
		viewer.Side = SideParent

		return viewer, nil
	}

	return nil, &web.Error{Status: http.StatusNotFound}
}

// teachesStudent — викладач курсу або асистент, що бачить учня. Саме запис у курсі,
// а не глобальне право: адміністратор без запису в курсі листування не веде. Учня,
// який вибув, бачать викладач і асистент без обмеження групами.
func (v *CourseViewer) teachesStudent(enrolled bool, groupID *int64) bool {
	switch {
	case v.isTeacher():
		return true
	case !v.isAssistant():
		return false
	case len(v.assistantGroups) == 0:
		return true
	}

	return enrolled && groupID != nil && slices.Contains(v.assistantGroups, *groupID)
}

// CanMessageStudent — чи може цей персонал курсу почати розмову з учнем курсу.
func CanMessageStudent(ctx context.Context, courseID, studentID int64, user *models.User) (bool, error) {
	enrolled, groupID, err := studentEnrollment(ctx, courseID, studentID)
	if err != nil || !enrolled {
		return false, err
	}
	course, err := LoadCourseViewer(ctx, courseID, user.ID)
	if err != nil {
		return false, err
	}

	if course.teachesStudent(true, groupID) {
		return true, nil
	}

	return TookWorkOf(ctx, courseID, studentID, user)
}

// IsStudentOf — чи записаний користувач у курс учнем.
func IsStudentOf(ctx context.Context, courseID, userID int64) (bool, error) {
	enrolled, _, err := studentEnrollment(ctx, courseID, userID)

	return enrolled, err
}

func studentEnrollment(ctx context.Context, courseID, studentID int64) (bool, *int64, error) {
	enrollment, err := model.Query[models.Enrollment]().
		WhereEq("course_id", courseID).
		WhereEq("user_id", studentID).
		WhereEq("role", models.EnrollmentStudent).
		First(ctx)
	if db.IsNotFound(err) {
		return false, nil, nil
	}
	if err != nil {
		return false, nil, err
	}

	return true, enrollment.StudyGroupID, nil
}

// CanMessageStudents — чи веде цей учасник курсу розмови з учнями: викладач або
// асистент (кого саме з учнів він бачить, вирішує CanMessageStudent).
func (v *CourseViewer) CanMessageStudents() bool { return v.isTeacher() || v.isAssistant() }
