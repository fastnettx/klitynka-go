// Package courses — курси в адмінці (CourseResource): список, створення, зміна з
// передачею викладачу, видалення курсу з архіву.
package courses

import (
	"context"
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/actions/admin"
	courseActions "app/actions/courses"
	"app/handlers/admin/panel"
	"app/models"
)

const perPage = 20

// Index — пошук за назвою й викладачем, сортування; нові курси першими.
func Index(r *web.Request) *web.Response {
	viewer := panel.Viewer(r)
	if err := panel.Authorize(r, viewer.CanViewCourses()); err != nil {
		return web.Fail(err)
	}

	sort := panel.ParseSort(r, admin.CourseSortColumns, panel.Sort{Column: "created_at", Direction: "desc"})
	search := panel.Search(r)
	page, err := admin.Courses(r, admin.List{Search: search, Column: sort.Column, Desc: sort.Desc()}, r.Page(perPage),
		viewer.CanDeleteCourse)
	if err != nil {
		return web.Fail(err)
	}

	return panel.Render(r, "Admin/Courses/Index", inertia.Props{
		"items":   page.WithQueryString(),
		"filters": inertia.Props{"search": panel.Nullable(search)},
		"sort":    sort,
	}, map[string]bool{
		"create": viewer.CanCreateCourse(),
		"edit":   viewer.CanEditCourse(),
		"delete": viewer.CanDeleteCourses(),
	})
}

// Create — порожня форма.
func Create(r *web.Request) *web.Response {
	viewer := panel.Viewer(r)
	if err := panel.Authorize(r, viewer.CanCreateCourse()); err != nil {
		return web.Fail(err)
	}

	return form(r, nil, map[string]bool{"delete": false})
}

// Edit — форма курсу.
func Edit(r *web.Request) *web.Response {
	viewer := panel.Viewer(r)
	if err := panel.Authorize(r, viewer.CanEditCourse()); err != nil {
		return web.Fail(err)
	}
	course, err := model.FromRoute[models.Course](r, "course")
	if err != nil {
		return web.Fail(err)
	}

	edit := admin.EditCourse(&course, viewer.CanDeleteCourse(&course))

	return form(r, &edit, map[string]bool{"delete": edit.CanDelete, "open": viewer.CanManageOpenCourses()})
}

func form(r *web.Request, course *admin.CourseForm, can map[string]bool) *web.Response {
	teachers, err := admin.TeacherOptions(r)
	if err != nil {
		return web.Fail(err)
	}

	return panel.Render(r, "Admin/Courses/Form", inertia.Props{
		"course":   course,
		"subjects": admin.SubjectOptions(),
		"statuses": admin.CourseStatusOptions(),
		"teachers": teachers,
	}, can)
}

// Form — CourseResource::form.
type Form struct {
	Title       string              `json:"title"`
	Subject     models.Subject      `json:"subject"`
	GradeLevel  *int16              `json:"grade_level"`
	TeacherID   int64               `json:"teacher_id"`
	Status      models.CourseStatus `json:"status"`
	Description *string             `json:"description"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Subject, rule.Required, rule.In(models.Subjects...)),
		rule.Field(&f.GradeLevel, rule.Between[int16](1, 11)),
		rule.Field(&f.TeacherID, rule.Required, teacherRule{}),
		rule.Field(&f.Status, rule.Required, rule.In(models.CourseActive, models.CourseArchived)),
		rule.Field(&f.Description, rule.Max(5000)),
	)
}

// teacherRule — викладачем може бути лише користувач із роллю викладача чи
// адміністратора (варіанти списку у Filament).
type teacherRule struct{}

func (teacherRule) Validate(ctx context.Context, field validation.Field) error {
	id, ok := field.Value.(int64)
	if !ok {
		return field.Fail("The selected :attribute is invalid.")
	}
	teacher, err := access.HasRole(ctx, id, access.Teacher)
	if err != nil {
		return err
	}
	admin, err := access.HasRole(ctx, id, access.Admin)
	if err != nil {
		return err
	}
	if !teacher && !admin {
		return field.Fail("The selected :attribute is invalid.")
	}

	return nil
}

func (f *Form) fields() courseActions.AdminFields {
	return courseActions.AdminFields{
		Title: f.Title, Subject: f.Subject, GradeLevel: f.GradeLevel, Description: f.Description,
		TeacherID: f.TeacherID, Status: f.Status,
	}
}

func editPath(id int64) string {
	return fmt.Sprintf("/admin/courses/%d/edit", id)
}

// Store — новий курс для обраного викладача.
func Store(r *web.Request) *web.Response {
	viewer := panel.Viewer(r)
	if err := panel.Authorize(r, viewer.CanCreateCourse()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	course, err := courseActions.CreateByAdmin(r, form.fields())
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Створено")

	return web.Redirect(editPath(course.ID))
}

// Update — збереження; попередній викладач лишається асистентом.
func Update(r *web.Request) *web.Response {
	viewer := panel.Viewer(r)
	if err := panel.Authorize(r, viewer.CanEditCourse()); err != nil {
		return web.Fail(err)
	}
	course, err := model.FromRoute[models.Course](r, "course")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	if err := courseActions.UpdateByAdmin(r, course.ID, form.fields()); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Збережено")

	return web.Back()
}

// Destroy — DeleteCourseService: лише курс в архіві, разом із фото розвʼязків.
func Destroy(r *web.Request) *web.Response {
	viewer := panel.Viewer(r)
	if err := panel.Authorize(r, viewer.CanDeleteCourses()); err != nil {
		return web.Fail(err)
	}
	course, err := model.FromRoute[models.Course](r, "course")
	if err != nil {
		return web.Fail(err)
	}

	if err := courseActions.Delete(r, &course); err != nil {
		if _, ok := panel.RuleBroken(err); ok {
			return panel.Refuse(r, "Курс не видалено. Спершу заархівуйте курс: видалення не скасувати.")
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Видалено")

	return web.Redirect("/admin/courses")
}
