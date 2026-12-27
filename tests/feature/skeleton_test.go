package feature_test

import (
	"context"
	"net/http"
	"net/url"
	"testing"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/access"
	"app/channels"
	"app/database/factories"
	"app/models"
	"app/tests"
)

// Кожна фабрика створює рядок і читає його назад: так перевіряється, що поля
// моделей збігаються з колонками схеми, а звʼязки — з ключами.
func TestEveryModelRoundTripsThroughItsTable(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	check := func(name string, err error) {
		t.Helper()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	roundTrip := func(name, table string, id int64) {
		t.Helper()
		client.AssertDatabaseHas(table, map[string]any{"id": id})
	}

	sa := client.Create(factories.SocialAccount)
	roundTrip("social account", "social_accounts", sa.ID)
	ta := client.Create(factories.TeacherApplication)
	roundTrip("teacher application", "teacher_applications", ta.ID)
	gs := client.Create(factories.GradingScale)
	roundTrip("grading scale", "grading_scales", gs.ID)
	note := client.Create(factories.StudentNote)
	roundTrip("student note", "student_notes", note.ID)
	group := client.Create(factories.StudyGroup)
	roundTrip("study group", "study_groups", group.ID)
	topic := client.Create(factories.Topic)
	roundTrip("topic", "topics", topic.ID)
	invite := client.Create(factories.CourseInvite)
	roundTrip("invite", "course_invites", invite.ID)
	item := client.Create(factories.AssignmentProblem)
	roundTrip("assignment problem", "assignment_problems", item.ID)
	target := client.Create(factories.AssignmentTarget)
	roundTrip("assignment target", "assignment_targets", target.ID)
	answer := client.Create(factories.Answer)
	roundTrip("answer", "answers", answer.ID)
	comment := client.Create(factories.Comment)
	roundTrip("comment", "comments", comment.ID)
	attachment := client.Create(factories.Attachment)
	roundTrip("attachment", "attachments", attachment.ID)
	link := client.Create(factories.ParentLink)
	roundTrip("parent link", "parent_links", link.ID)
	request := client.Create(factories.LessonRequest)
	roundTrip("lesson request", "lesson_requests", request.ID)

	// Читаємо назад із вкладеними звʼязками — помилка сканування впала б тут.
	_, err := model.Query[models.Answer]().With("submission.assignment.course.teacher", "problem.owner").Find(ctx, answer.ID)
	check("answer with relations", err)
	_, err = model.Query[models.Enrollment]().With("course", "user", "study_group", "assistant_groups", "notes").First(ctx)
	check("enrollment with relations", err)
	_, err = model.Query[models.Problem]().With("figures").Find(ctx, attachment.AttachableID)
	check("problem with figures", err)
	_, err = model.Query[models.Attachment]().With("attachable").Find(ctx, attachment.ID)
	check("attachment morph_to", err)
	_, err = model.Query[models.User]().With("roles", "courses", "taught_courses").Find(ctx, sa.UserID)
	check("user with relations", err)

	// Значення за замовчуванням бази доходять до моделі.
	user, err := model.Query[models.User]().Find(ctx, sa.UserID)
	check("user", err)
	if !user.IsActive || user.Locale != "uk" {
		t.Fatalf("user defaults: is_active=%v locale=%q", user.IsActive, user.Locale)
	}
}

func TestSystemGradingScaleIsCreatedByMigration(t *testing.T) {
	client := tests.New(t)

	scale, err := model.Query[models.GradingScale]().WhereNull("owner_id").OrderBy("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if scale.Name != "Стандартна 12-бальна" || len(scale.Thresholds.V) != 12 || scale.Thresholds.V[0] != (models.GradeThreshold{Grade: 12, Min: 96}) {
		t.Fatalf("system scale: %+v", scale)
	}
}

func TestAccessSeedIsIdempotentAndMatchesPHP(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	for range 2 {
		if err := access.Seed(ctx); err != nil {
			t.Fatal(err)
		}
	}

	if n, _ := db.Table("roles").Count(ctx); n != 4 {
		t.Fatalf("roles: %d", n)
	}
	// 21 право PHP-версії + 6 розділу G10 (головоломки й бонусні заняття) + 2 розділу
	// G16 (скарги на повідомлення) + 2 розділу G17 (відкриті курси й їхня черга)
	// + 1 розділу G14 (підготовка до НМТ).
	if n, _ := db.Table("permissions").Count(ctx); n != 32 {
		t.Fatalf("permissions: %d", n)
	}

	teacher := client.Create(factories.User)
	if err := access.Assign(ctx, teacher.ID, access.Teacher); err != nil {
		t.Fatal(err)
	}
	perms, err := access.PermissionsOf(ctx, teacher.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(perms) != 3 || perms[0] != access.CoursesCreate || perms[1] != access.ProblemsCreate || perms[2] != access.OpenReviewsTake {
		t.Fatalf("teacher permissions: %v", perms)
	}
	if ok, _ := access.Can(ctx, teacher.ID, access.UsersView); ok {
		t.Fatal("teacher must not view users")
	}
	if ok, _ := access.HasRole(ctx, teacher.ID, access.Teacher); !ok {
		t.Fatal("teacher role missing")
	}

	// Учень, що став викладачем, тримає обидві ролі; Sync лишає рівно передані.
	if err := access.Assign(ctx, teacher.ID, access.Student); err != nil {
		t.Fatal(err)
	}
	if roles, _ := access.RolesOf(ctx, teacher.ID); len(roles) != 2 || roles[0] != access.Teacher || roles[1] != access.Student {
		t.Fatalf("roles: %v", roles)
	}
	if err := access.Sync(ctx, teacher.ID, []access.Role{access.Admin}); err != nil {
		t.Fatal(err)
	}
	if ok, _ := access.Can(ctx, teacher.ID, access.TeacherApplicationsReview); !ok {
		t.Fatal("admin must have every permission")
	}
	if ok, _ := access.HasRole(ctx, teacher.ID, access.Teacher); ok {
		t.Fatal("sync must drop the old role")
	}
}

func TestGuestGetsEmptySharedProps(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().
		AssertProp("auth.user", nil).
		AssertPropCount("auth.roles", 0).
		AssertPropCount("auth.permissions", 0).
		AssertProp("notifications_unread", 0)
}

func TestSharedPropsCarryRolesPermissionsAndUnreadCount(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	if err := access.Seed(ctx); err != nil {
		t.Fatal(err)
	}
	user := client.Create(factories.User)
	if err := access.Sync(ctx, user.ID, []access.Role{access.Teacher}); err != nil {
		t.Fatal(err)
	}
	other := client.Create(factories.User)
	for _, n := range []struct {
		to   models.User
		read bool
	}{{user, false}, {user, false}, {user, true}, {other, false}} {
		insertNotification(t, client.Context(), n.to.ID, n.read)
	}

	client.ActingAs(&user).Get("/dashboard").AssertOK().
		AssertProp("auth.user.email", user.Email).
		AssertProp("auth.roles", []any{"teacher"}).
		AssertProp("auth.permissions", []any{"courses.create", "problems.create", "open-reviews.take"}).
		AssertProp("notifications_unread", 2)
}

func TestErrorsRenderTheErrorPage(t *testing.T) {
	client := tests.New(t)

	client.Get("/no-such-page").AssertStatus(http.StatusNotFound).AssertInertia("Error").AssertProp("error.status", 404)
}

func TestComponentShowcaseRendersOutsideProduction(t *testing.T) {
	client := tests.New(t)

	client.Get("/dev/ui").AssertOK().AssertInertia("Dev/Ui")
}

func insertNotification(t *testing.T, ctx context.Context, userID int64, read bool) {
	t.Helper()
	values := db.Values{
		"id":              uuid.NewV7(),
		"type":            "test",
		"notifiable_type": channels.InAppRoute{Type: "user"}.Type,
		"notifiable_id":   userID,
		"data":            `{"event":"test"}`,
		"created_at":      date.Now(ctx),
		"updated_at":      date.Now(ctx),
	}
	if read {
		values["read_at"] = date.Now(ctx)
	}
	if err := db.Table("notifications").Insert(ctx, values); err != nil {
		t.Fatal(err)
	}
}

func TestDemoSeederIsRepeatableAndMatchesTheReadme(t *testing.T) {
	client := tests.New(t)
	client.Seed("demo").Seed("demo")

	ctx := client.Context()
	if n, _ := db.Table("users").WhereLike("email", "%@klitynka.test", false).Count(ctx); n != 8 {
		t.Fatalf("demo users: %d", n)
	}
	if n, _ := db.Table("study_groups").Count(ctx); n != 2 {
		t.Fatalf("groups: %d", n)
	}
	// 4 задачі викладача й 22 демонстраційного тесту НМТ (G14).
	if n, _ := db.Table("problems").Count(ctx); n != 26 {
		t.Fatalf("problems: %d", n)
	}
	// Головоломки (G10): 15 опублікованих, розвʼязання трьох учнів — один раз.
	if n, _ := db.Table("puzzles").WhereEq("status", "published").Count(ctx); n != 15 {
		t.Fatalf("puzzles: %d", n)
	}
	if n, _ := db.Table("puzzle_solves").Count(ctx); n != 12 {
		t.Fatalf("puzzle solves: %d", n)
	}
	admin, err := model.Query[models.User]().WhereEq("email", "admin@klitynka.test").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if ok, _ := access.Can(ctx, admin.ID, access.UsersView); !ok {
		t.Fatal("demo admin must have every permission")
	}
	client.Post("/login", url.Values{"email": {"teacher@klitynka.test"}, "password": {"password"}}).AssertRedirect("/dashboard")
}

func TestDemoSeederDoesNothingInProduction(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"APP_ENV":                 "production",
		"MEDIA_ACCESS_KEY_ID":     "test",
		"MEDIA_SECRET_ACCESS_KEY": "test",
		"MEDIA_ENDPOINT":          "http://127.0.0.1:9020",
		"MEDIA_PUBLIC_ENDPOINT":   "http://127.0.0.1:9020",
	}))
	client.Seed()

	client.AssertDatabaseMissing("users", map[string]any{"email": "admin@klitynka.test"})
	client.AssertDatabaseHas("roles", map[string]any{"name": "admin"})
}
