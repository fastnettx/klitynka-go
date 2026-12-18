package parents

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/courses"
	"app/actions/gradebook"
	"app/models"
	"app/policies"
)

// Форми props замість ресурсів PHP (StudentParentsResource, ChildResource).

// ParentCode — ParentCodeResource: робочий код учня.
type ParentCode struct {
	Code      string    `json:"code"`
	ExpiresAt time.Time `json:"expires_at"`
}

// LinkedParent — LinkedParentResource: привʼязаний акаунт батьків, як його бачить
// учень, — з поштою, щоб упізнати своїх і помітити чужого.
type LinkedParent struct {
	ID       int64     `json:"id"`
	Name     string    `json:"name"`
	Email    string    `json:"email"`
	LinkedAt time.Time `json:"linked_at"`
}

// StudentParents — розділ «Батьки» у профілі учня.
type StudentParents struct {
	Code       *ParentCode    `json:"code"`
	Parents    []LinkedParent `json:"parents"`
	MaxParents int            `json:"max_parents"`
}

// ChildCourse — курс, у якому дитина вчиться; про викладача — лише імʼя й аватар.
type ChildCourse struct {
	ID         int64                `json:"id"`
	Title      string               `json:"title"`
	Subject    models.Subject       `json:"subject"`
	GradeLevel *int16               `json:"grade_level"`
	Color      *string              `json:"color"`
	Status     models.CourseStatus  `json:"status"`
	Teacher    *courses.UserSummary `json:"teacher"`
}

// Child — ChildResource: дитина в кабінеті батьків.
type Child struct {
	ID       int64         `json:"id"`
	Name     string        `json:"name"`
	LinkedAt *time.Time    `json:"linked_at"`
	Courses  []ChildCourse `json:"courses"`
}

// Overview — ParentLinkService::overviewFor: робочий код і хто вже привʼязаний.
func Overview(ctx context.Context, studentID int64) (StudentParents, error) {
	overview := StudentParents{Parents: []LinkedParent{}, MaxParents: MaxParents}

	code, err := pending().
		WhereEq("student_id", studentID).
		Where("expires_at", ">", date.Now(ctx)).
		OrderByDesc("id").
		First(ctx)
	switch {
	case err == nil && code.Code != nil && code.ExpiresAt != nil:
		overview.Code = &ParentCode{Code: *code.Code, ExpiresAt: *code.ExpiresAt}
	case err != nil && !db.IsNotFound(err):
		return overview, err
	}

	links, err := model.Query[models.ParentLink]().
		With("parent").
		WhereEq("student_id", studentID).
		WhereNotNull("confirmed_at").
		WhereNotNull("parent_id").
		OrderBy("confirmed_at").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return overview, err
	}
	for _, link := range links {
		overview.Parents = append(overview.Parents, LinkedParent{
			ID: link.Parent.ID, Name: link.Parent.Name, Email: link.Parent.Email, LinkedAt: *link.ConfirmedAt,
		})
	}

	return overview, nil
}

// ChildrenOf — ParentLinkService::childrenOf: діти з курсами, у яких вони вчаться,
// від найдавнішої привʼязки.
func ChildrenOf(ctx context.Context, parentID int64) ([]Child, error) {
	links, err := model.Query[models.ParentLink]().
		With("student").
		WhereEq("parent_id", parentID).
		WhereNotNull("confirmed_at").
		OrderBy("confirmed_at").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	children := make([]Child, len(links))
	ids := make([]int64, len(links))
	for i, link := range links {
		children[i] = Child{ID: link.Student.ID, Name: link.Student.Name, LinkedAt: link.ConfirmedAt, Courses: []ChildCourse{}}
		ids[i] = link.StudentID
	}
	if len(ids) == 0 {
		return children, nil
	}

	enrollments, err := model.Query[models.Enrollment]().
		With("course.teacher").
		WhereIn("user_id", ids).
		WhereEq("role", models.EnrollmentStudent).
		Get(ctx)
	if err != nil {
		return nil, err
	}
	byChild := map[int64][]ChildCourse{}
	for _, e := range enrollments {
		c := e.Course
		course := ChildCourse{
			ID: c.ID, Title: c.Title, Subject: c.Subject, GradeLevel: c.GradeLevel, Color: c.Color, Status: c.Status,
		}
		if c.Teacher != nil {
			course.Teacher = &courses.UserSummary{ID: c.Teacher.ID, Name: c.Teacher.Name, AvatarURL: c.Teacher.AvatarURL}
		}
		byChild[e.UserID] = append(byChild[e.UserID], course)
	}
	for i := range children {
		if list := byChild[children[i].ID]; list != nil {
			sortCourses(list)
			children[i].Courses = list
		}
	}

	return children, nil
}

// Selection — що відкрито в кабінеті батьків: дитина й курс з `?child=&course=`.
// Без них — перша дитина й її перший курс, як у PHP ParentHome.
type Selection struct {
	Child  *int64
	Course *int64
}

// Select обирає дитину й курс. Невідомий курс дає перший курс дитини (як сторінка
// прогресу), а id дитини, яка не привʼязана до цих батьків, — 403: чужий прогрес за
// прямою адресою не відкрити.
func Select(children []Child, childParam, courseParam string) (Selection, error) {
	var selection Selection
	if len(children) == 0 && childParam == "" {
		return selection, nil
	}

	var child *Child
	if childParam == "" {
		child = &children[0]
	} else {
		requested, err := strconv.ParseInt(childParam, 10, 64)
		if err != nil {
			return selection, auth.Allow(false)
		}
		for i := range children {
			if children[i].ID == requested {
				child = &children[i]
			}
		}
		if child == nil {
			return selection, auth.Allow(false)
		}
	}
	selection.Child = &child.ID

	if len(child.Courses) == 0 {
		return selection, nil
	}
	selection.Course = &child.Courses[0].ID
	if requested, err := strconv.ParseInt(courseParam, 10, 64); err == nil {
		for i := range child.Courses {
			if child.Courses[i].ID == requested {
				selection.Course = &child.Courses[i].ID
			}
		}
	}

	return selection, nil
}

// ParentView — props `parent` кабінету батьків: обрані дитина й курс і прогрес дитини
// в ньому (StudentProgress, той самий, що бачить учень).
type ParentView struct {
	Child    *int64              `json:"child"`
	Course   *int64              `json:"course"`
	Progress *gradebook.Progress `json:"progress"`
}

// Home — кабінет батьків: діти з курсами й прогрес обраної дитини. Право на прогрес
// перевіряється тим самим правилом, що й деінде (CoursePolicy::viewProgress).
func Home(ctx context.Context, parentID int64, childParam, courseParam string) ([]Child, ParentView, error) {
	var view ParentView

	children, err := ChildrenOf(ctx, parentID)
	if err != nil {
		return nil, view, err
	}
	selection, err := Select(children, childParam, courseParam)
	if err != nil {
		return nil, view, err
	}
	view.Child, view.Course = selection.Child, selection.Course
	if view.Child == nil || view.Course == nil {
		return children, view, nil
	}

	if err := auth.Authorize(ctx, policies.ViewProgress(*view.Course, *view.Child)); err != nil {
		return nil, view, err
	}
	course, err := model.Find[models.Course](ctx, *view.Course)
	if err != nil {
		return nil, view, err
	}
	child, err := model.Find[models.User](ctx, *view.Child)
	if err != nil {
		return nil, view, err
	}
	if view.Progress, err = gradebook.StudentProgress(ctx, &course, &child); err != nil {
		return nil, view, err
	}

	return children, view, nil
}
