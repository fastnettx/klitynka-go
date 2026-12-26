package admin

import (
	"context"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"app/models"
)

// CourseRow — рядок списку курсів.
type CourseRow struct {
	ID            int64               `json:"id"`
	Title         string              `json:"title"`
	Subject       Option              `json:"subject"`
	GradeLevel    *int16              `json:"grade_level"`
	Teacher       *TeacherProps       `json:"teacher"`
	Status        models.CourseStatus `json:"status"`
	StatusLabel   string              `json:"status_label"`
	StudentsCount int                 `json:"students_count"`
	TopicsCount   int                 `json:"topics_count"`
	CreatedAt     time.Time           `json:"created_at"`
	CanDelete     bool                `json:"can_delete"`
}

// TeacherProps — викладач курсу.
type TeacherProps struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// CourseSortColumns — sortable колонки CourseResource.
var CourseSortColumns = []string{"title", "subject", "grade_level", "teacher", "status", "students_count", "topics_count", "created_at"}

var courseSortExpressions = map[string]string{
	"title":          "title",
	"subject":        "subject",
	"grade_level":    "grade_level",
	"teacher":        "(select u.name from users u where u.id = courses.teacher_id)",
	"status":         "status",
	"students_count": "(select count(*) from enrollments e where e.course_id = courses.id and e.role = 'student')",
	"topics_count":   "(select count(*) from topics t where t.course_id = courses.id)",
	"created_at":     "created_at",
}

// CourseStatusLabel — «Активний» / «В архіві», як у CourseResource.
func CourseStatusLabel(status models.CourseStatus) string {
	if status == models.CourseActive {
		return "Активний"
	}

	return "В архіві"
}

// Courses — CourseResource::table: пошук за назвою й викладачем, лічильники учнів і тем.
func Courses(ctx context.Context, list List, page pagination.Page, canDelete func(*models.Course) bool) (*pagination.Paginator[CourseRow], error) {
	query := model.Query[models.Course]().
		With("teacher").
		WithCountWhere("enrollments", func(q *model.Builder[models.Enrollment]) *model.Builder[models.Enrollment] {
			return q.WhereEq("role", models.EnrollmentStudent)
		}).
		WithCount("topics")
	if list.Search != "" {
		pattern := likePattern(list.Search)
		query = query.WhereRaw(`(title ilike ? escape '!' or exists (select 1 from users u
			where u.id = courses.teacher_id and u.name ilike ? escape '!'))`, pattern, pattern)
	}

	courses, err := query.OrderByRaw(list.order(courseSortExpressions[list.Column])).Paginate(ctx, page)
	if err != nil {
		return nil, err
	}

	return courses.Map[CourseRow](func(course models.Course) CourseRow {
		row := CourseRow{
			ID:            course.ID,
			Title:         course.Title,
			Subject:       Option{Value: course.Subject, Label: course.Subject.Label()},
			GradeLevel:    course.GradeLevel,
			Status:        course.Status,
			StatusLabel:   CourseStatusLabel(course.Status),
			StudentsCount: deref(course.EnrollmentsCount),
			TopicsCount:   deref(course.TopicsCount),
			CreatedAt:     course.CreatedAt,
			CanDelete:     canDelete(&course),
		}
		if course.Teacher != nil {
			row.Teacher = &TeacherProps{ID: course.Teacher.ID, Name: course.Teacher.Name}
		}

		return row
	}), nil
}

func deref(n *int) int {
	if n == nil {
		return 0
	}

	return *n
}

// CourseForm — курс у формі адмінки.
type CourseForm struct {
	ID          int64               `json:"id"`
	Title       string              `json:"title"`
	Subject     models.Subject      `json:"subject"`
	GradeLevel  *int16              `json:"grade_level"`
	TeacherID   int64               `json:"teacher_id"`
	Status      models.CourseStatus `json:"status"`
	Description *string             `json:"description"`
	IsOpen      bool                `json:"is_open"`
	CanDelete   bool                `json:"can_delete"`
}

// EditCourse — дані форми курсу.
func EditCourse(course *models.Course, canDelete bool) CourseForm {
	return CourseForm{
		ID:          course.ID,
		Title:       course.Title,
		Subject:     course.Subject,
		GradeLevel:  course.GradeLevel,
		TeacherID:   course.TeacherID,
		Status:      course.Status,
		Description: course.Description,
		IsOpen:      course.IsOpen,
		CanDelete:   canDelete,
	}
}

// SubjectOptions — предмети для форми курсу.
func SubjectOptions() []Option {
	options := make([]Option, len(models.Subjects))
	for i, subject := range models.Subjects {
		options[i] = Option{Value: subject, Label: subject.Label()}
	}

	return options
}

// CourseStatusOptions — стани для форми курсу.
func CourseStatusOptions() []Option {
	return []Option{
		{Value: models.CourseActive, Label: CourseStatusLabel(models.CourseActive)},
		{Value: models.CourseArchived, Label: CourseStatusLabel(models.CourseArchived)},
	}
}

// TeacherOptions — хто може вести курс: користувачі з роллю викладача чи
// адміністратора, за іменем.
func TeacherOptions(ctx context.Context) ([]Option, error) {
	teachers, err := model.Query[models.User]().
		WhereRaw(`exists (select 1 from user_roles ur join roles r on r.id = ur.role_id
			where ur.user_id = users.id and r.name in ('teacher', 'admin'))`).
		OrderBy("name").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	options := make([]Option, len(teachers))
	for i, teacher := range teachers {
		options[i] = Option{Value: teacher.ID, Label: teacher.Name}
	}

	return options, nil
}

// CourseOptions — курси для фільтра груп, за назвою.
func CourseOptions(ctx context.Context) ([]Option, error) {
	courses, err := model.Query[models.Course]().OrderBy("title").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}

	options := make([]Option, len(courses))
	for i, course := range courses {
		options[i] = Option{Value: course.ID, Label: course.Title}
	}

	return options, nil
}
