package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/access"
	"app/actions/notify"
	"app/actions/users"
	"app/mails"
	"app/models"
	"app/tests"
)

// Розмови учня з викладачами курсу (G16). PHP-відповідника немає.

type msgWorld struct {
	t      *testing.T
	client *laraveltest.Client

	teacher, student, classmate, loner models.User
	// helper бачить лише групу 8-А, free — усіх.
	helper, free models.User
	parent       models.User
	course       models.Course
	groupA       models.StudyGroup
	groupB       models.StudyGroup
}

func newMsgWorld(t *testing.T) *msgWorld {
	client := tests.New(t, laraveltest.FakeDisk("media", "media_public"))
	w := &msgWorld{t: t, client: client}
	w.teacher = userWithRole(t, client, access.Teacher)
	w.course = courseOf(t, client, w.teacher)
	w.groupA = groupIn(t, client, w.course, "8-А", "AAAAA1", false)
	w.groupB = groupIn(t, client, w.course, "8-Б", "BBBBB1", false)
	w.student = studentIn(t, client, w.course, &w.groupA)
	w.classmate = studentIn(t, client, w.course, &w.groupB)
	w.loner = studentIn(t, client, w.course, nil)
	w.helper = assistantIn(t, client, w.course, w.groupA)
	w.free = assistantIn(t, client, w.course)
	w.parent = userWithRole(t, client, access.Parent)
	now := client.Now()
	create(t, client, &models.ParentLink{ParentID: &w.parent.ID, StudentID: w.student.ID, ConfirmedAt: &now})

	return w
}

// open — учень відкриває розмову у своєму курсі; персонал — з учнем.
func (w *msgWorld) open(user models.User, student ...models.User) *webtest.Response {
	body := values{"course_id": w.course.ID}
	if len(student) > 0 {
		body["student_id"] = student[0].ID
	}

	return post(as(w.client, user), "/messages", body)
}

func (w *msgWorld) conversationOf(student models.User) models.Conversation {
	w.t.Helper()
	conversation, err := model.Query[models.Conversation]().
		WhereEq("course_id", w.course.ID).WhereEq("student_id", student.ID).First(w.client.Context())
	if err != nil {
		w.t.Fatal(err)
	}

	return conversation
}

func msgPath(conversation models.Conversation, suffix ...string) string {
	path := fmt.Sprintf("/messages/%d", conversation.ID)
	for _, s := range suffix {
		path += s
	}

	return path
}

func (w *msgWorld) send(user models.User, conversation models.Conversation, body string) *webtest.Response {
	return post(as(w.client, user).From(msgPath(conversation)), msgPath(conversation, "/messages"), values{"body": body})
}

func (w *msgWorld) show(user models.User, conversation models.Conversation) *webtest.Response {
	return as(w.client, user).Get(msgPath(conversation))
}

func (w *msgWorld) lastMessage() models.Message {
	return latest[models.Message](w.t, w.client)
}

func unreadOf(res *webtest.Response) int {
	return int(res.Prop[float64]("messages_unread"))
}

func TestStudentAndTeacherTalk(t *testing.T) {
	w := newMsgWorld(t)

	w.open(w.student).AssertOK().AssertInertia("Messages/Index").
		AssertProp("active.side", "student").
		AssertProp("active.can_write", true).
		AssertPropCount("active.messages", 0)
	conversation := w.conversationOf(w.student)
	// Повторне «Написати» розмову не подвоює.
	w.open(w.student).AssertOK()
	w.client.AssertDatabaseCount("conversations", 1)

	w.send(w.student, conversation, "  Не розумію дроби $\\frac12$  ").AssertOK().
		AssertProp("active.messages.0.body", "Не розумію дроби $\\frac12$").
		AssertProp("active.messages.0.mine", true).
		AssertProp("active.messages.0.is_staff", false).
		AssertProp("active.messages.0.can_remove", true)

	// Викладач бачить непрочитане в меню й у списку; відкривши — дочитує.
	list := as(w.client, w.teacher).Get("/messages").AssertOK().
		AssertPropCount("conversations", 1).
		AssertProp("conversations.0.unread", true).
		AssertProp("conversations.0.with", w.student.Name)
	if got := unreadOf(list); got != 1 {
		t.Fatalf("непрочитаних у викладача = %d, хочемо 1", got)
	}
	shown := w.show(w.teacher, conversation).AssertOK().
		AssertProp("active.side", "staff").
		AssertProp("active.messages.0.mine", false).
		AssertProp("active.messages.0.can_remove", false)
	if got := unreadOf(shown); got != 0 {
		t.Fatalf("після відкриття непрочитаних = %d, хочемо 0", got)
	}

	w.send(w.teacher, conversation, "Почнемо з малюнка.").AssertOK().
		AssertProp("active.messages.1.is_staff", true)
	student := as(w.client, w.student).Get("/messages").
		AssertProp("conversations.0.unread", true).
		AssertProp("conversations.0.with", w.teacher.Name).
		AssertProp("conversations.0.excerpt", "Почнемо з малюнка.")
	if got := unreadOf(student); got != 1 {
		t.Fatalf("непрочитаних в учня = %d, хочемо 1", got)
	}
}

func TestTeacherStartsConversationWithStudent(t *testing.T) {
	w := newMsgWorld(t)

	w.open(w.teacher, w.loner).AssertOK().AssertProp("active.side", "staff")
	w.client.AssertDatabaseHas("conversations", db.Values{"course_id": w.course.ID, "student_id": w.loner.ID})

	// Не учень курсу — 404.
	stranger := userWithRole(t, w.client, access.Student)
	w.open(w.teacher, stranger).AssertNotFound()
	// Учень не може відкрити розмову іншого учня.
	w.open(w.student, w.classmate).AssertNotFound()
	// Учень не свого курсу розмову в ньому не почне.
	w.open(stranger).AssertNotFound()
}

func TestConversationIsHiddenFromOutsiders(t *testing.T) {
	w := newMsgWorld(t)
	w.open(w.classmate).AssertOK() // учень групи 8-Б
	conversation := w.conversationOf(w.classmate)
	w.send(w.classmate, conversation, "Питання").AssertOK()

	admin := userWithRole(t, w.client, access.Admin)
	other := userWithRole(t, w.client, access.Teacher)
	for name, user := range map[string]models.User{
		"інший учень":              w.student,
		"асистент іншої групи":     w.helper,
		"батьки чужої дитини":      w.parent,
		"сторонній викладач":       other,
		"адміністратор не з курсу": admin,
	} {
		w.show(user, conversation).AssertNotFound()
		w.send(user, conversation, "Привіт").AssertNotFound()
		list := as(w.client, user).Get("/messages").AssertOK().AssertPropCount("conversations", 0)
		if got := unreadOf(list); got != 0 {
			t.Fatalf("%s: непрочитаних = %d, хочемо 0", name, got)
		}
	}
	w.client.NewBrowser().Get(msgPath(conversation)).AssertRedirect("/login")

	// Асистент без обмежень і викладач — бачать.
	w.show(w.free, conversation).AssertOK().AssertProp("active.side", "staff")
	w.show(w.teacher, conversation).AssertOK()
	w.client.AssertDatabaseCount("messages", 1)
}

func TestAssistantSeesOnlyOwnGroupsAndIndividualsOnlyUnrestricted(t *testing.T) {
	w := newMsgWorld(t)
	for _, student := range []models.User{w.student, w.classmate, w.loner} {
		w.open(student).AssertOK()
		w.send(student, w.conversationOf(student), "Питання").AssertOK()
	}

	as(w.client, w.helper).Get("/messages").AssertPropCount("conversations", 1).
		AssertProp("conversations.0.with", w.student.Name)
	as(w.client, w.free).Get("/messages").AssertPropCount("conversations", 3)
	w.show(w.helper, w.conversationOf(w.loner)).AssertNotFound()
	w.open(w.helper, w.loner).AssertNotFound()
	w.open(w.helper, w.student).AssertOK()
}

func TestParentReadsTheChildsConversationOnly(t *testing.T) {
	w := newMsgWorld(t)
	w.open(w.student).AssertOK()
	conversation := w.conversationOf(w.student)
	w.send(w.student, conversation, "Питання").AssertOK()

	list := as(w.client, w.parent).Get("/messages").AssertOK().AssertPropCount("conversations", 1).
		AssertProp("conversations.0.unread", false)
	// Батьки лише читають: лічильника в меню немає, позначки «прочитано» не лишають.
	if got := unreadOf(list); got != 0 {
		t.Fatalf("непрочитаних у батьків = %d, хочемо 0", got)
	}
	w.show(w.parent, conversation).AssertOK().
		AssertProp("active.side", "parent").
		AssertProp("active.can_write", false).
		AssertProp("active.messages.0.body", "Питання")
	w.client.AssertDatabaseMissing("conversation_reads", db.Values{"user_id": w.parent.ID})

	w.send(w.parent, conversation, "Я мама").AssertForbidden()
	w.client.AssertDatabaseCount("messages", 1)
}

func TestMessageIsValidated(t *testing.T) {
	w := newMsgWorld(t)
	w.open(w.student).AssertOK()
	conversation := w.conversationOf(w.student)

	w.send(w.student, conversation, "   ").AssertInvalidMessage("body", "Write a message or add a photo.")
	long := make([]rune, 2001)
	for i := range long {
		long[i] = 'я'
	}
	w.send(w.student, conversation, string(long)).AssertInvalid("body")
	w.client.AssertDatabaseCount("messages", 0)
}

func TestMessageWithPhotos(t *testing.T) {
	w := newMsgWorld(t)
	w.open(w.student).AssertOK()
	conversation := w.conversationOf(w.student)
	browser := as(w.client, w.student).From(msgPath(conversation))
	photo := func(name string) webtest.File {
		return webtest.File{Field: "photos[]", Name: name, Content: jpegOf(t, 1)}
	}

	browser.Upload(msgPath(conversation, "/messages"), url.Values{"body": {""}}, photo("a.jpg"), photo("b.jpg")).
		AssertOK().
		AssertPropCount("active.messages.0.photos", 2)
	w.client.AssertDatabaseCount("attachments", 2)

	// Не фото й більше трьох — відмова, нічого не збережено.
	svg := webtest.File{Field: "photos[]", Name: "x.jpg", Content: []byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`)}
	browser.Upload(msgPath(conversation, "/messages"), url.Values{"body": {"дивіться"}}, svg).AssertInvalid("photos.0")
	browser.Upload(msgPath(conversation, "/messages"), url.Values{"body": {"дивіться"}},
		photo("1.jpg"), photo("2.jpg"), photo("3.jpg"), photo("4.jpg")).AssertInvalid("photos")
	w.client.AssertDatabaseCount("messages", 1)
	w.client.AssertDatabaseCount("attachments", 2)
}

func TestAuthorRemovesOwnMessageWithinWindow(t *testing.T) {
	w := newMsgWorld(t)
	start := time.Now().UTC().Truncate(time.Second)
	w.client.TravelTo(start)
	w.open(w.student).AssertOK()
	conversation := w.conversationOf(w.student)
	w.send(w.student, conversation, "Перше").AssertOK()
	first := w.lastMessage()
	w.send(w.student, conversation, "Друге").AssertOK()
	second := w.lastMessage()
	remove := func(user models.User, message models.Message) *webtest.Response {
		return as(w.client, user).From(msgPath(conversation)).
			Delete(msgPath(conversation, fmt.Sprintf("/messages/%d", message.ID)))
	}

	// Чуже прибрати не можна.
	remove(w.teacher, first).AssertForbidden()

	remove(w.student, first).AssertOK().
		AssertProp("active.messages.0.removed", true).
		AssertProp("active.messages.0.body", "")
	// Викладач тексту прибраного повідомлення не отримує.
	w.show(w.teacher, conversation).AssertProp("active.messages.0.body", "").AssertProp("active.messages.0.removed", true)

	w.client.TravelTo(start.Add(16 * time.Minute))
	remove(w.student, second).AssertInvalidMessage("message", "A message can be removed within 15 minutes.")
	w.show(w.student, conversation).AssertProp("active.messages.1.can_remove", false)
}

func TestConversationClosesWhenStudentLeavesOrCourseIsArchived(t *testing.T) {
	w := newMsgWorld(t)
	w.open(w.student).AssertOK()
	conversation := w.conversationOf(w.student)
	w.send(w.student, conversation, "Питання").AssertOK()

	if _, err := db.Table("enrollments").WhereEq("course_id", w.course.ID).WhereEq("user_id", w.student.ID).
		Delete(w.client.Context()); err != nil {
		t.Fatal(err)
	}
	w.show(w.student, conversation).AssertOK().
		AssertProp("active.can_write", false).
		AssertProp("active.closed_reason", "left")
	w.send(w.student, conversation, "Ще").AssertInvalidMessage("body", "The student is no longer in the course.")
	w.send(w.teacher, conversation, "Ще").AssertInvalidMessage("body", "The student is no longer in the course.")
	// Асистент, обмежений групами, вибулого учня вже не бачить.
	w.show(w.helper, conversation).AssertNotFound()

	w.open(w.classmate).AssertOK()
	other := w.conversationOf(w.classmate)
	if _, err := db.Table("courses").WhereEq("id", w.course.ID).Update(w.client.Context(), db.Values{"status": models.CourseArchived}); err != nil {
		t.Fatal(err)
	}
	w.send(w.classmate, other, "Питання").AssertInvalidMessage("body", "The course is archived. Messages are closed.")
	w.client.AssertDatabaseCount("messages", 1)
}

func TestReportGoesToAdminWithContext(t *testing.T) {
	w := newMsgWorld(t)
	w.open(w.student).AssertOK()
	conversation := w.conversationOf(w.student)
	w.send(w.teacher, conversation, "Погане повідомлення").AssertOK()
	message := w.lastMessage()
	report := func(user models.User, reason string) *webtest.Response {
		return post(as(w.client, user).From(msgPath(conversation)),
			msgPath(conversation, fmt.Sprintf("/messages/%d/reports", message.ID)), values{"reason": reason})
	}

	// На власне повідомлення не скаржаться; стороннім — 404.
	report(w.teacher, "").AssertForbidden()
	report(w.classmate, "").AssertNotFound()

	report(w.student, "Грубо").AssertOK().AssertFlash("toast", "Скаргу надіслано адміністратору.")
	report(w.student, "Ще раз").AssertOK()
	// Батьки теж можуть поскаржитися.
	report(w.parent, "").AssertOK()
	w.client.AssertDatabaseCount("message_reports", 2)

	admin := userWithRole(t, w.client, access.Admin)
	as(w.client, w.teacher).Get("/admin/message-reports").AssertForbidden()
	res := as(w.client, admin).Get("/admin/message-reports").AssertOK().AssertInertia("Admin/MessageReports/Index").
		AssertPropCount("items", 2).
		AssertProp("items.0.context.0.body", "Погане повідомлення").
		AssertProp("items.0.context.0.reported", true)
	id := int64(res.Prop[float64]("items.0.id"))

	put(as(w.client, admin).From("/admin/message-reports"), fmt.Sprintf("/admin/message-reports/%d", id), nil).
		AssertOK().AssertFlash("toast", "Скаргу розглянуто")
	w.client.AssertDatabaseHas("message_reports", db.Values{"id": id, "resolved_by": admin.ID})
	put(as(w.client, w.teacher), fmt.Sprintf("/admin/message-reports/%d", id), nil).AssertForbidden()
	put(as(w.client, admin), "/admin/message-reports/999999", nil).AssertNotFound()
}

func TestUnreadMessageIsEmailedOnceAfterDelay(t *testing.T) {
	w := newMsgWorld(t)
	emails := mailtest.New(w.client)
	start := time.Now().UTC().Truncate(time.Second)
	w.client.TravelTo(start)
	w.open(w.student).AssertOK()
	conversation := w.conversationOf(w.student)
	w.send(w.student, conversation, "Питання").AssertOK()
	remind := func() int {
		t.Helper()
		sent, err := notify.MessageReminders(w.client.Context())
		if err != nil {
			t.Fatal(err)
		}

		return sent
	}

	// Одразу — нічого: живу розмову листами не дублюємо.
	if got := remind(); got != 0 {
		t.Fatalf("листів одразу = %d, хочемо 0", got)
	}

	w.client.TravelTo(start.Add(16 * time.Minute))
	// Викладач, асистент групи й асистент без обмежень; не учень і не батьки.
	if got := remind(); got != 3 {
		t.Fatalf("листів через 16 хв = %d, хочемо 3", got)
	}
	for _, user := range []models.User{w.teacher, w.helper, w.free} {
		if got := len(mailsTo[mails.MessageReceived](emails, user)); got != 1 {
			t.Fatalf("листів для %s = %d, хочемо 1", user.Email, got)
		}
	}
	for _, user := range []models.User{w.student, w.parent} {
		if got := len(mailsTo[mails.MessageReceived](emails, user)); got != 0 {
			t.Fatalf("листів для %s = %d, хочемо 0", user.Email, got)
		}
	}
	// Повторний запуск про те саме не нагадує.
	if got := remind(); got != 0 {
		t.Fatalf("повторних листів = %d, хочемо 0", got)
	}

	// Учень пише ще, а розмову ніхто не відкривав: другого листа про ту саму розмову немає.
	w.send(w.student, conversation, "Ще питання").AssertOK()
	w.client.TravelTo(start.Add(35 * time.Minute))
	if got := remind(); got != 0 {
		t.Fatalf("листів про непрочитану розмову вдруге = %d, хочемо 0", got)
	}

	// Викладач відповів і все прочитав: учень отримає лист, якщо не відкриє розмову.
	w.send(w.teacher, conversation, "Відповідь").AssertOK()
	w.client.TravelTo(start.Add(55 * time.Minute))
	if got := remind(); got != 1 {
		t.Fatalf("листів учневі = %d, хочемо 1", got)
	}
	if got := len(mailsTo[mails.MessageReceived](emails, w.student)); got != 1 {
		t.Fatalf("листів учневі в скриньці = %d, хочемо 1", got)
	}
}

func TestReadMessageAndDisabledEmailAreNotEmailed(t *testing.T) {
	w := newMsgWorld(t)
	emails := mailtest.New(w.client)
	start := time.Now().UTC().Truncate(time.Second)
	w.client.TravelTo(start)
	w.open(w.student).AssertOK()
	conversation := w.conversationOf(w.student)
	w.send(w.student, conversation, "Питання").AssertOK()

	// Викладач прочитав; асистент групи вимкнув такі листи.
	w.show(w.teacher, conversation).AssertOK()
	settings := values{}
	for _, event := range users.NotificationEvents {
		settings[string(event)] = event != models.EventMessageReceived
	}
	put(as(w.client, w.helper).From("/profile"), "/profile/email-notifications", values{"email": settings}).
		AssertValid()

	w.client.TravelTo(start.Add(20 * time.Minute))
	if _, err := notify.MessageReminders(w.client.Context()); err != nil {
		t.Fatal(err)
	}
	for _, user := range []models.User{w.teacher, w.helper} {
		if got := len(mailsTo[mails.MessageReceived](emails, user)); got != 0 {
			t.Fatalf("листів для %s = %d, хочемо 0", user.Email, got)
		}
	}
	if got := len(mailsTo[mails.MessageReceived](emails, w.free)); got != 1 {
		t.Fatalf("листів асистенту без обмежень = %d, хочемо 1", got)
	}
}

func TestStudentSeesCoursesToWriteAndButtonsAreOffered(t *testing.T) {
	w := newMsgWorld(t)

	as(w.client, w.student).Get("/messages").AssertOK().
		AssertPropCount("courses", 1).
		AssertProp("courses.0.course_id", w.course.ID).
		AssertProp("courses.0.teacher", w.teacher.Name)
	as(w.client, w.teacher).Get("/messages").AssertPropCount("courses", 0)

	// Кнопка «Написати учню» — персоналу курсу, не адміністратору.
	path := coursePath(w.course, fmt.Sprintf("/students/%d", w.student.ID))
	as(w.client, w.teacher).Get(path).AssertOK().AssertProp("can.message", true)
	admin := userWithRole(t, w.client, access.Admin)
	as(w.client, admin).Get(path).AssertOK().AssertProp("can.message", false)
}

func TestMessagePhotosGoWithTheCourseAndTheAccount(t *testing.T) {
	w := newMsgWorld(t)
	photo := func(user models.User, conversation models.Conversation) {
		t.Helper()
		as(w.client, user).From(msgPath(conversation)).Upload(msgPath(conversation, "/messages"), url.Values{"body": {""}},
			webtest.File{Field: "photos[]", Name: "a.jpg", Content: jpegOf(t, 1)}).AssertOK()
	}
	w.open(w.student).AssertOK()
	w.open(w.classmate).AssertOK()
	photo(w.student, w.conversationOf(w.student))
	photo(w.classmate, w.conversationOf(w.classmate))
	w.client.AssertDatabaseCount("attachments", 2)

	// Видалили акаунт учня — його розмова зникає каскадом, фото не лишаються сиротами.
	admin := userWithRole(t, w.client, access.Admin)
	as(w.client, admin).From("/admin/users").Delete(fmt.Sprintf("/admin/users/%d", w.student.ID)).AssertOK()
	w.client.AssertDatabaseCount("attachments", 1)

	// Видалили курс з архіву — те саме з рештою розмов.
	if _, err := db.Table("courses").WhereEq("id", w.course.ID).Update(w.client.Context(), db.Values{"status": models.CourseArchived}); err != nil {
		t.Fatal(err)
	}
	as(w.client, w.teacher).From("/courses").Delete(coursePath(w.course)).AssertOK()
	w.client.AssertDatabaseCount("conversations", 0)
	w.client.AssertDatabaseCount("attachments", 0)
}

func TestCounterOnlyReloadDoesNotMarkTheConversationRead(t *testing.T) {
	w := newMsgWorld(t)
	w.open(w.student).AssertOK()
	conversation := w.conversationOf(w.student)
	w.send(w.student, conversation, "Питання").AssertOK()

	// Дзвіночок раз на хвилину просить лише лічильники — розмова лишається непрочитаною.
	inertiaVisit(t, w.client, w.teacher).
		WithHeader("X-Inertia-Partial-Component", "Messages/Index").
		WithHeader("X-Inertia-Partial-Data", "notifications_unread,messages_unread").
		Get(msgPath(conversation)).AssertOK()
	w.client.AssertDatabaseMissing("conversation_reads", db.Values{"user_id": w.teacher.ID})

	w.show(w.teacher, conversation).AssertOK()
	w.client.AssertDatabaseHas("conversation_reads", db.Values{"user_id": w.teacher.ID})
}
