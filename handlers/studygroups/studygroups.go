// Package studygroups — групи курсу: створити, змінити назву й колір, видалити порожню.
package studygroups

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/courses"
	"app/handlers/courseroute"
	"app/models"
	"app/policies"
)

const nameTaken = "A group with this name already exists in the course."

type Form struct {
	Name  string            `json:"name"`
	Color models.GroupColor `json:"color"`
}

// Rules — назва унікальна в курсі; при зміні сама група не рахується. Курс береться
// з адреси: {course} для нової групи, {group} — для зміни.
func (f *Form) Rules(r *web.Request) (validation.Rules, error) {
	unique := model.Unique[models.StudyGroup]()
	if r.PathValue("group") != "" {
		group, err := model.FromRoute[models.StudyGroup](r, "group")
		if err != nil {
			return validation.Rules{}, err
		}
		unique = unique.Where("course_id", group.CourseID).Ignore(group)
	} else {
		course, err := model.FromRoute[models.Course](r, "course")
		if err != nil {
			return validation.Rules{}, err
		}
		unique = unique.Where("course_id", course.ID)
	}

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(60), rule.Message(unique, nameTaken)),
		rule.Field(&f.Color, rule.Required, rule.In(models.GroupColors...)),
	), nil
}

func Store(r *web.Request) *web.Response {
	course, err := courseroute.Course(r, policies.ManageStudents)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	group, err := courses.CreateGroup(r, &course, form.Name, form.Color)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Групу «"+group.Name+"» створено")

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	group, err := courseroute.Group(r, policies.ManageGroup)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	if err := courses.UpdateGroup(r, &group, form.Name, form.Color); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Зміни збережено")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	group, err := courseroute.Group(r, policies.ManageGroup)
	if err != nil {
		return web.Fail(err)
	}

	if err := courses.DeleteGroup(r, &group); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Групу видалено")

	return web.Back()
}
