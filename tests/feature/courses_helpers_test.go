package feature_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/web"
	"go.laravel.com/webtest"

	"app/access"
	"app/models"
)

// Курс, групи й учасники напряму в базі — як BuildsCourses у PHP-версії: для тестів,
// де перевіряється не створення курсу, а те, що з ним роблять далі.

// as — окремий «браузер» користувача: свої cookie й сесія, тож флеш і помилки одного
// користувача не потрапляють до сторінки іншого.
func as(client *laraveltest.Client, user models.User) *laraveltest.Client {
	return client.NewBrowser().ActingAs(&user)
}

// post, put і patch шлють тіло JSON, як його шле Inertia з форм сторінок курсу:
// масиви й null у формі application/x-www-form-urlencoded не передати.
func post(client *laraveltest.Client, path string, body any) *webtest.Response {
	return client.PostBody(path, "application/json", encode(body))
}

func put(client *laraveltest.Client, path string, body any) *webtest.Response {
	return client.PutBody(path, "application/json", encode(body))
}

func encode(body any) []byte {
	if body == nil {
		body = map[string]any{}
	}
	encoded, err := json.Marshal(body)
	if err != nil {
		panic(err)
	}

	return encoded
}

type values = map[string]any

func coursePath(course models.Course, suffix ...string) string {
	path := fmt.Sprintf("/courses/%d", course.ID)
	for _, s := range suffix {
		path += s
	}

	return path
}

func create[M any](t *testing.T, client *laraveltest.Client, m *M) {
	t.Helper()
	if err := model.Create(client.Context(), m); err != nil {
		t.Fatal(err)
	}
}

// courseOf — активний курс алгебри для 8 класу з викладачем.
func courseOf(t *testing.T, client *laraveltest.Client, teacher models.User, title ...string) models.Course {
	t.Helper()
	course := models.Course{
		Title:      "Алгебра 8 клас",
		Subject:    models.SubjectAlgebra,
		GradeLevel: new(int16(8)),
		TeacherID:  teacher.ID,
		Status:     models.CourseActive,
	}
	if len(title) > 0 {
		course.Title = title[0]
	}
	create(t, client, &course)
	create(t, client, &models.Enrollment{
		CourseID: course.ID, UserID: teacher.ID, Role: models.EnrollmentTeacher, JoinedAt: client.Now(),
	})

	return course
}

// groupIn — синя група з наперед відомим кодом.
func groupIn(t *testing.T, client *laraveltest.Client, course models.Course, name, code string, archived bool) models.StudyGroup {
	t.Helper()
	group := models.StudyGroup{CourseID: course.ID, Name: name, Color: models.GroupBlue, InviteCode: code, IsArchived: archived}
	create(t, client, &group)

	return group
}

// studentIn записує учня (за замовчуванням — нового користувача з роллю student) у
// групу або індивідуально (group == nil).
func studentIn(t *testing.T, client *laraveltest.Client, course models.Course, group *models.StudyGroup, user ...models.User) models.User {
	t.Helper()
	var student models.User
	if len(user) > 0 {
		student = user[0]
	} else {
		student = userWithRole(t, client, access.Student)
	}

	enrollment := models.Enrollment{
		CourseID: course.ID, UserID: student.ID, Role: models.EnrollmentStudent, JoinedAt: client.Now(),
	}
	if group != nil {
		enrollment.StudyGroupID = &group.ID
	}
	create(t, client, &enrollment)

	return student
}

// assistantIn — асистент курсу (глобальна роль teacher), обмежений групами;
// без груп — бачить усіх.
func assistantIn(t *testing.T, client *laraveltest.Client, course models.Course, groups ...models.StudyGroup) models.User {
	t.Helper()
	user := userWithRole(t, client, access.Teacher)
	enrollment := models.Enrollment{
		CourseID: course.ID, UserID: user.ID, Role: models.EnrollmentAssistant, JoinedAt: client.Now(),
	}
	create(t, client, &enrollment)
	for _, g := range groups {
		if err := db.Table("assistant_groups").Insert(client.Context(), db.Values{
			"enrollment_id": enrollment.ID, "study_group_id": g.ID,
		}); err != nil {
			t.Fatal(err)
		}
	}

	return user
}

// enrollmentOf — запис користувача в курсі або nil.
func enrollmentOf(t *testing.T, client *laraveltest.Client, course models.Course, user models.User) *models.Enrollment {
	t.Helper()
	enrollment, err := model.Query[models.Enrollment]().
		WhereEq("course_id", course.ID).
		WhereEq("user_id", user.ID).
		First(client.Context())
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}

	return &enrollment
}

// latest — останній створений запис таблиці (id нового запису з відповіді-редіректу
// не дістати).
func latest[M any](t *testing.T, client *laraveltest.Client) M {
	t.Helper()
	m, err := model.Query[M]().OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return m
}

// assertFieldError перевіряє, що дія відмовила помилкою поля з точним текстом —
// так само, як її покаже форма.
func assertFieldError(t *testing.T, err error, field, message string) {
	t.Helper()
	var invalid *web.InputError
	if !errors.As(err, &invalid) {
		t.Fatalf("want an error under %q, got %v", field, err)
	}
	if got := invalid.Fields.Messages(field); !slices.Equal(got, []string{message}) {
		t.Fatalf("errors under %q = %v, want [%q] (all: %v)", field, got, message, invalid.Fields)
	}
}

// duplicateEnrollmentOnInsert емулює другу вкладку: перед кожною вставкою запису в курс
// вставляє такий самий запис, тож перевірку «ще не в курсі» пройдено, а вставка
// впирається в унікальний індекс. Тригер зникає з відкатом транзакції тесту.
func duplicateEnrollmentOnInsert(t *testing.T, client *laraveltest.Client) {
	t.Helper()
	ctx := client.Context()
	for _, statement := range []string{
		`create function test_duplicate_enrollment() returns trigger language plpgsql as $$
		begin
			if pg_trigger_depth() = 1 then
				insert into enrollments (course_id, user_id, role, joined_at, created_at, updated_at)
				values (new.course_id, new.user_id, new.role, now(), now(), now());
			end if;
			return new;
		end $$`,
		`create trigger test_duplicate_enrollment before insert on enrollments
			for each row execute function test_duplicate_enrollment()`,
	} {
		if _, err := db.Unprepared(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
}
