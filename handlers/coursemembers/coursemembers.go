// Package coursemembers — персонал курсу: додати асистента, обмежити групами, вилучити
// асистента чи учня.
package coursemembers

import (
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/courses"
	"app/handlers/courseroute"
	"app/models"
	"app/policies"
)

type AddForm struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *AddForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email))
}

// Store додає асистента за поштою; поле role у запиті ігнорується.
func Store(r *web.Request) *web.Response {
	course, err := courseroute.Course(r, policies.ManageMembers)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[AddForm]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := courses.AddAssistant(r, &course, form.Email)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", user.Name+" — асистент курсу")

	return web.Back()
}

type LimitForm struct {
	StudyGroupIDs []int64 `json:"study_group_ids"`
}

func (f *LimitForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.StudyGroupIDs, rule.Present, rule.Max(100), rule.Each(rule.Integer, rule.Distinct)),
	)
}

// Update обмежує асистента групами; порожній список — бачить усіх.
func Update(r *web.Request) *web.Response {
	course, err := courseroute.Course(r, policies.ManageMembers)
	if err != nil {
		return web.Fail(err)
	}
	user, err := courseroute.User(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[LimitForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := courses.LimitAssistant(r, &course, user.ID, form.StudyGroupIDs); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Доступ асистента змінено")

	return web.Back()
}

// Destroy вилучає асистента або учня. Учня вилучають з його картки, тож після цього —
// на вкладку груп курсу: картки вже немає.
func Destroy(r *web.Request) *web.Response {
	course, err := courseroute.Course(r, policies.ManageMembers)
	if err != nil {
		return web.Fail(err)
	}
	user, err := courseroute.User(r)
	if err != nil {
		return web.Fail(err)
	}

	removed, err := courses.RemoveMember(r, &course, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", user.Name+" більше не в курсі")

	if removed.Role == models.EnrollmentStudent {
		return web.Redirect("/courses/" + strconv.FormatInt(course.ID, 10) + "?tab=groups")
	}

	return web.Back()
}
