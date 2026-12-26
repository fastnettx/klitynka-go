// Package conversations — сторінка «Повідомлення»: список розмов, відкрита розмова й
// початок нової (G16).
package conversations

import (
	"strconv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	actions "app/actions/conversations"
	"app/models"
	"app/policies"
)

// Path — адреса розмови.
func Path(id int64) string {
	return "/messages/" + strconv.FormatInt(id, 10)
}

// Find — розмова з {conversation} і роль користувача в ній; сторонньому — 404.
func Find(r *web.Request) (models.Conversation, *policies.ConversationViewer, error) {
	conversation, err := model.FromRoute[models.Conversation](r, "conversation")
	if err != nil {
		return conversation, nil, err
	}
	viewer, err := policies.LoadConversationViewer(r, &conversation, models.CurrentUser(r))

	return conversation, viewer, err
}

func lists(r *web.Request, user *models.User) (inertia.Props, error) {
	roles, err := access.RolesOf(r, user.ID)
	if err != nil {
		return nil, err
	}
	isParent, isStudent := false, false
	for _, role := range roles {
		isParent = isParent || role == access.Parent
		isStudent = isStudent || role == access.Student
	}

	items, err := actions.List(r, user, isParent)
	if err != nil {
		return nil, err
	}
	courses := []actions.CourseOption{}
	if isStudent {
		if courses, err = actions.StudentCourses(r, user.ID); err != nil {
			return nil, err
		}
	}

	return inertia.Props{
		"conversations": items,
		"courses":       courses,
		"active":        nil,
		"limits":        inertia.Props{"length": actions.MaxLength, "photos": actions.MaxPhotos},
	}, nil
}

// Index — список розмов; учневі ще й курси, де можна написати викладачу.
func Index(r *web.Request) *web.Response {
	props, err := lists(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Messages/Index", props)
}

// showsThread — чи отримає сторінка prop active: повне завантаження або часткове, де
// його просять.
func showsThread(r *web.Request) bool {
	only := r.Header.Get("X-Inertia-Partial-Data")
	if only == "" {
		return true
	}
	for _, name := range strings.Split(only, ",") {
		if strings.TrimSpace(name) == "active" {
			return true
		}
	}

	return false
}

// Show — розмова з повідомленнями. Учасник, відкривши її, дочитує до кінця; батьки
// лише дивляться, тож позначки про прочитання не лишають.
func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	conversation, viewer, err := Find(r)
	if err != nil {
		return web.Fail(err)
	}
	// Прочитаною розмову робить показ її повідомлень. Часткове оновлення, що просить лише
	// лічильники (дзвіночок раз на хвилину), нічого не показує — і не позначає.
	if viewer.Side != policies.SideParent && showsThread(r) {
		if err := actions.MarkRead(r, &conversation, user.ID); err != nil {
			return web.Fail(err)
		}
	}

	props, err := lists(r, user)
	if err != nil {
		return web.Fail(err)
	}
	// Спільний лічильник меню пораховано до цього обробника — ще з непрочитаною
	// розмовою. Віддаємо свіжий, інакше позначка в меню зникла б лише з наступною сторінкою.
	if props["messages_unread"], err = actions.UnreadCount(r, user.ID); err != nil {
		return web.Fail(err)
	}
	summary, err := actions.Summary(r, &conversation, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	thread, err := actions.Thread(r, &conversation, viewer, date.Now(r))
	if err != nil {
		return web.Fail(err)
	}
	props["active"] = inertia.Props{
		"conversation":  summary,
		"messages":      thread,
		"side":          viewer.Side,
		"can_write":     viewer.CanWrite(),
		"closed_reason": viewer.ClosedReason,
	}

	return inertia.Render("Messages/Index", props)
}

// Form — з ким почати розмову: учень вказує курс, персонал курсу — ще й учня.
type Form struct {
	CourseID  int64  `json:"course_id"`
	StudentID *int64 `json:"student_id"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.CourseID, rule.Required))
}

// Store — відкрити розмову (наявну чи нову) й перейти до неї. Учень — зі своїм курсом;
// викладач чи асистент — з учнем, якого бачить. Решті — 404.
func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	studentID := user.ID
	var allowed bool
	if form.StudentID != nil && *form.StudentID != user.ID {
		studentID = *form.StudentID
		allowed, err = policies.CanMessageStudent(r, form.CourseID, studentID, user)
	} else {
		allowed, err = policies.IsStudentOf(r, form.CourseID, user.ID)
	}
	if err != nil {
		return web.Fail(err)
	}
	if !allowed {
		return web.Fail(&web.Error{Status: 404})
	}

	conversation, err := actions.Open(r, form.CourseID, studentID)
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(Path(conversation.ID))
}
