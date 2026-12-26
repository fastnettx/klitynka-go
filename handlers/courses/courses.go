// Package courses — список курсів, створення, сторінка курсу з вкладками, зміна, видалення.
package courses

import (
	"slices"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/actions/assignments"
	"app/actions/courses"
	"app/actions/freelearning"
	"app/actions/gradebook"
	"app/handlers/courseroute"
	"app/models"
	"app/policies"
)

const perPage = 15

// Index — «Курси» викладача й адміністратора, «Мої курси» учня.
func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	page, err := courses.Index(r, user.ID, r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}
	canCreate, err := auth.Can(r, policies.CreateCourse())
	if err != nil {
		return web.Fail(err)
	}
	canJoin, err := access.HasRole(r, user.ID, access.Student)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Courses/Index", inertia.Props{
		"courses":   page,
		"canCreate": canCreate,
		"canJoin":   canJoin,
	})
}

// Form — поля курсу. Зміна курсу — повна заміна: чого не надіслали, те стає порожнім.
type Form struct {
	Title       string         `json:"title"`
	Subject     models.Subject `json:"subject"`
	GradeLevel  *int16         `json:"grade_level"`
	Description *string        `json:"description"`
	Color       *string        `json:"color"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Subject, rule.Required, rule.In(models.Subjects...)),
		rule.Field(&f.GradeLevel, rule.Between[int16](1, 11)),
		rule.Field(&f.Description, rule.Max(5000)),
		rule.Field(&f.Color, rule.Regex(`^#[0-9a-fA-F]{6}$`)),
	)
}

func (f *Form) fields() courses.Fields {
	return courses.Fields{
		Title: f.Title, Subject: f.Subject, GradeLevel: f.GradeLevel,
		Description: f.Description, Color: f.Color,
	}
}

// Store — новий курс; автор стає викладачем і потрапляє на сторінку курсу.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.CreateCourse()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	course, err := courses.Create(r, models.CurrentUser(r).ID, form.fields())
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Курс створено")

	return web.Redirect(coursePath(course.ID, ""))
}

// Вкладки сторінки курсу по порядку.
const (
	tabOverview    = "overview"
	tabGroups      = "groups"
	tabIndividuals = "individuals"
	tabStaff       = "staff"
	tabSettings    = "settings"
)

// Show — сторінка курсу. Дані вкладки приходять лише для відкритої вкладки, як у
// PHP-версії вони вантажилися при відкритті.
func Show(r *web.Request) *web.Response {
	course, viewer, err := courseroute.CourseFor(r, (*policies.CourseViewer).CanView)
	if err != nil {
		return web.Fail(err)
	}

	card, err := courses.ShowCard(r, course.ID, viewer)
	if err != nil {
		return web.Fail(err)
	}
	topics, err := courses.Topics(r, course.ID)
	if err != nil {
		return web.Fail(err)
	}

	tabs := []string{tabOverview}
	if viewer.CanViewStudents() {
		tabs = append(tabs, tabGroups)
	}
	if viewer.CanManageInvites() {
		tabs = append(tabs, tabIndividuals)
	}
	if viewer.CanViewMembers() {
		tabs = append(tabs, tabStaff)
	}
	if viewer.CanUpdate() || viewer.CanArchive() || viewer.CanDelete() {
		tabs = append(tabs, tabSettings)
	}
	tab := r.URL.Query().Get("tab")
	if !slices.Contains(tabs, tab) {
		tab = tabOverview
	}

	props := inertia.Props{
		"course": card,
		"topics": topics,
		"tab":    tab,
		"tabs":   tabs,
		"can": map[string]bool{
			"update":         viewer.CanUpdate(),
			"archive":        viewer.CanArchive(),
			"delete":         viewer.CanDelete(),
			"manageTopics":   viewer.CanManageTopics(),
			"viewMembers":    viewer.CanViewMembers(),
			"manageMembers":  viewer.CanManageMembers(),
			"viewStudents":   viewer.CanViewStudents(),
			"manageStudents": viewer.CanManageStudents(),
			"manageInvites":  viewer.CanManageInvites(),
			// Завдання курсу — лише персоналу; обмежений асистент бачить досяжні йому.
			"manageAssignments": viewer.CanManageAssignments(),
			// Журнал — той самий персонал (G6); шкалу змінює викладач чи адміністратор.
			"viewGradebook":      viewer.CanViewGradebook(),
			"manageGradingScale": viewer.CanManageGradingScale(),
		},
		"assignments": []assignments.Summary{},
		"freeUsage":   nil,
	}
	// Відкритий курс (G17): учень бачить, скільки ручних перевірок лишилося цього місяця.
	if course.IsOpen && card.MyRole != nil && *card.MyRole == models.EnrollmentStudent {
		usage, err := freelearning.UsageOf(r, models.CurrentUser(r).ID)
		if err != nil {
			return web.Fail(err)
		}
		props["freeUsage"] = usage
	}
	if viewer.CanManageAssignments() {
		list, err := assignments.ListForCourse(r, course.ID, viewer)
		if err != nil {
			return web.Fail(err)
		}
		props["assignments"] = list
	}

	switch tab {
	case tabGroups:
		groups, err := courses.Groups(r, course.ID, viewer)
		if err != nil {
			return web.Fail(err)
		}
		props["groups"] = groups
	case tabIndividuals:
		individuals, err := courses.Individuals(r, course.ID, viewer)
		if err != nil {
			return web.Fail(err)
		}
		invites, err := courses.Invites(r, course.ID)
		if err != nil {
			return web.Fail(err)
		}
		props["individuals"], props["invites"] = individuals, invites
	case tabStaff:
		members, groups, err := courses.Members(r, course.ID)
		if err != nil {
			return web.Fail(err)
		}
		props["members"], props["staffGroups"] = members, groups
	case tabSettings:
		if viewer.CanViewGradebook() {
			scale, err := gradebook.Scale(r, &course)
			if err != nil {
				return web.Fail(err)
			}
			props["gradingScale"] = scale
		}
	}

	return inertia.Render("Courses/Show", props)
}

// Update змінює поля курсу (і архівного теж).
func Update(r *web.Request) *web.Response {
	course, err := courseroute.Course(r, policies.UpdateCourse)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	if err := courses.Update(r, &course, form.fields()); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Зміни збережено")

	return web.Back()
}

// Destroy видаляє курс з архіву.
func Destroy(r *web.Request) *web.Response {
	course, err := courseroute.Course(r, policies.DeleteCourse)
	if err != nil {
		return web.Fail(err)
	}

	if err := courses.Delete(r, &course); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Курс видалено")

	return web.Redirect("/courses")
}

func coursePath(id int64, tab string) string {
	path := "/courses/" + strconv.FormatInt(id, 10)
	if tab != "" {
		path += "?tab=" + tab
	}

	return path
}
