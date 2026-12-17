// Package courseroute — спільний для обробників курсів крок: знайти запис з адреси
// (немає — 404) і перевірити право (немає — 403). Валідація йде вже після цього, тож
// чужий курс відповідає 403, а не помилками полів.
package courseroute

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

// Course — курс з {course}, якщо право дозволяє.
func Course(r *web.Request, ability func(*models.Course) auth.Ability[models.User]) (models.Course, error) {
	return find(r, "course", ability)
}

// CourseFor — курс з {course} і права глядача в ньому, зібрані один раз: сторінка
// перевіряє право й будує свої прапорці «можна / не можна» з того самого CourseViewer.
func CourseFor(r *web.Request, check func(*policies.CourseViewer) bool) (models.Course, *policies.CourseViewer, error) {
	course, err := model.FromRoute[models.Course](r, "course")
	if err != nil {
		return course, nil, err
	}

	viewer, err := policies.LoadCourseViewer(r, course.ID, models.CurrentUser(r).ID)
	if err != nil {
		return course, nil, err
	}

	allowed := func(context.Context, *models.User) error { return auth.Allow(check(viewer)) }

	return course, viewer, auth.Authorize(r, auth.Ability[models.User](allowed))
}

// Topic — тема з {topic}.
func Topic(r *web.Request, ability func(*models.Topic) auth.Ability[models.User]) (models.Topic, error) {
	return find(r, "topic", ability)
}

// Group — група з {group}.
func Group(r *web.Request, ability func(*models.StudyGroup) auth.Ability[models.User]) (models.StudyGroup, error) {
	return find(r, "group", ability)
}

// Invite — запрошення з {invite}.
func Invite(r *web.Request, ability func(*models.CourseInvite) auth.Ability[models.User]) (models.CourseInvite, error) {
	return find(r, "invite", ability)
}

// Note — нотатка з {note}.
func Note(r *web.Request, ability func(*models.StudentNote) auth.Ability[models.User]) (models.StudentNote, error) {
	return find(r, "note", ability)
}

// User — користувач з {user} (учасник курсу в адресах персоналу й учнів).
func User(r *web.Request) (models.User, error) {
	return model.FromRoute[models.User](r, "user")
}

func find[T any](r *web.Request, param string, ability func(*T) auth.Ability[models.User]) (T, error) {
	record, err := model.FromRoute[T](r, param)
	if err != nil {
		return record, err
	}

	return record, auth.Authorize(r, ability(&record))
}
