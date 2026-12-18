// Package assignments — завдання курсу: чернетка, зміна, публікація (видача учням),
// закриття, видалення й видача новачкам. Еталон — app/Services/Assignment у PHP-версії.
package assignments

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/input"
	"app/models"
	"app/policies"
)

// Межі завдання — як константи Assignment і AssignmentFieldsRequest у PHP.
const (
	MaxProblems           = 50
	MaxPoints             = 100
	MaxAttempts           = 5
	MaxTitleLength        = 160
	MaxInstructionsLength = 10000
)

// Kinds і ShowAnswersAfters — допустимі значення полів форми.
var (
	Kinds             = []models.AssignmentKind{models.AssignmentHomework, models.AssignmentTest, models.AssignmentClasswork}
	ShowAnswersAfters = []models.ShowAnswersAfter{models.ShowAnswersNever, models.ShowAnswersAfterDue, models.ShowAnswersAfterGrade}
)

// Fields — поля завдання, однакові для створення й зміни (AssignmentData). Що з них
// можна змінити після публікації, вирішує Update.
type Fields struct {
	Title            string
	Instructions     *string
	TopicID          *int64
	Kind             models.AssignmentKind
	DueAt            *time.Time
	AllowLate        bool
	AttemptsLimit    int16
	ShowAnswersAfter models.ShowAnswersAfter
	Items            []Item
	Targets          Targets
}

// Item — задача в завданні: яка й скільки балів. Порядок — порядок у списку.
type Item struct {
	ProblemID int64
	Points    int16
}

// Targets — отримувачі (AssignmentTargetsData). Весь курс охоплює всі групи й
// індивідуальних учнів, зокрема тих, хто приєднається пізніше.
type Targets struct {
	Course     bool
	GroupIDs   []int64
	StudentIDs []int64
}

func targetsFrom(rows []models.AssignmentTarget) Targets {
	t := Targets{GroupIDs: []int64{}, StudentIDs: []int64{}}
	for _, row := range rows {
		switch row.TargetType {
		case models.TargetCourse:
			t.Course = true
		case models.TargetGroup:
			t.GroupIDs = append(t.GroupIDs, row.TargetID)
		case models.TargetStudent:
			t.StudentIDs = append(t.StudentIDs, row.TargetID)
		}
	}
	slices.Sort(t.GroupIDs)
	slices.Sort(t.StudentIDs)

	return t
}

func targetsOf(ctx context.Context, assignmentID int64) (Targets, error) {
	rows, err := model.Query[models.AssignmentTarget]().WhereEq("assignment_id", assignmentID).Get(ctx)
	if err != nil {
		return Targets{}, err
	}

	return targetsFrom(rows), nil
}

// covers — чи входить у ці отримувачі все, що є в other (після публікації
// отримувачів можна лише додавати). Весь курс охоплює будь-які групи й учнів.
func (t Targets) covers(other Targets) bool {
	if t.Course {
		return true
	}

	return !other.Course && subset(other.GroupIDs, t.GroupIDs) && subset(other.StudentIDs, t.StudentIDs)
}

// equals — ті самі отримувачі, без огляду на порядок id.
func (t Targets) equals(other Targets) bool {
	return t.Course == other.Course && sameSet(t.GroupIDs, other.GroupIDs) && sameSet(t.StudentIDs, other.StudentIDs)
}

// without — лише те, чого немає в other: нових отримувачів після публікації
// перевіряємо, а вже видані групи могли відтоді потрапити в архів.
func (t Targets) without(other Targets) Targets {
	return Targets{
		Course:     t.Course && !other.Course,
		GroupIDs:   minus(t.GroupIDs, other.GroupIDs),
		StudentIDs: minus(t.StudentIDs, other.StudentIDs),
	}
}

func (t Targets) isEmpty() bool {
	return !t.Course && len(t.GroupIDs) == 0 && len(t.StudentIDs) == 0
}

func subset(small, big []int64) bool {
	for _, id := range small {
		if !slices.Contains(big, id) {
			return false
		}
	}

	return true
}

func sameSet(a, b []int64) bool {
	a, b = slices.Clone(a), slices.Clone(b)
	slices.Sort(a)
	slices.Sort(b)

	return slices.Equal(a, b)
}

func minus(from, remove []int64) []int64 {
	result := []int64{}
	for _, id := range from {
		if !slices.Contains(remove, id) {
			result = append(result, id)
		}
	}

	return result
}

// lockRoster — замок складу курсу, той самий, що в actions/courses (LockCourseRosterService).
// Видача завдання й вступ (чи перевід) учня мають іти по черзі: інакше публікація не
// бачить ще не збереженого новачка, а новачок — ще не опубліковане завдання, і здачі не
// отримує ніхто. FOR NO KEY UPDATE, а не FOR UPDATE: вступ уже тримає KEY SHARE на курсі
// (вставка в enrollments), і з FOR UPDATE двоє учнів, що вступають одночасно, чекали б
// один одного. Замок береться першим, ще до рядка завдання: вступ видає здачі на вже
// опубліковані завдання, і зворотний порядок зациклив би очікування.
func lockRoster(ctx context.Context, courseID int64) error {
	_, err := db.Select[int64](ctx, `select id from courses where id = ? for no key update`, courseID)

	return err
}

func lockAssignment(ctx context.Context, id int64) (models.Assignment, error) {
	return model.Query[models.Assignment]().WhereEq("id", id).LockForUpdate().First(ctx)
}

// ensureStaff — захист на випадок виклику дії повз політику маршруту (abort_if 403 у PHP).
func ensureStaff(viewer *policies.CourseViewer) error {
	if viewer == nil || !viewer.CanManageAssignments() {
		return auth.Allow(false)
	}

	return nil
}

// assertTopic — тему перевіряє ще валідація, але її могли видалити, поки завдання
// зберігалося. Повторюємо під замком курсу: видалення теми блокує той самий рядок.
func assertTopic(ctx context.Context, courseID int64, topicID *int64) error {
	if topicID == nil {
		return nil
	}
	exists, err := model.Query[models.Topic]().WhereEq("course_id", courseID).WhereEq("id", *topicID).Exists(ctx)
	if err != nil {
		return err
	}
	if !exists {
		return input.Invalid("topic_id", "Choose a topic of this course.")
	}

	return nil
}

// invalidMany — одна відмова під кількома полями з тим самим текстом.
func invalidMany(fields []string, message string) error {
	errs := validation.Errors{}
	for _, field := range fields {
		errs = append(errs, validation.FieldError{Field: field, Messages: []string{message}})
	}

	return &web.InputError{Fields: errs}
}
