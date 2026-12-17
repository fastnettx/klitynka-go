package migrations

import (
	"context"
	"encoding/json"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// Уся предметна схема PHP-версії (25 міграцій), зведена в одну. Таблиці, колонки,
// типи, індекси й зовнішні ключі — як у PHP-базі після `migrate`, щоб дані
// переїхали без перетворень. Відрізняються лише назви кількох обмежень, які в PHP
// лишилися від перейменувань (projects → courses, stages → topics), і таблиці
// пакетів, замінених власними (див. наступні міграції).
func createDomainTables(ctx context.Context) error {
	steps := []func(context.Context) error{
		createUsers,
		createSocialAccounts,
		createTeacherApplications,
		createGradingScales,
		createCourses,
		createStudyGroups,
		createEnrollments,
		createAssistantGroups,
		createTopics,
		createCourseInvites,
		createStudentNotes,
		createProblems,
		createAssignments,
		createAssignmentProblems,
		createAssignmentTargets,
		createSubmissions,
		createAnswers,
		createComments,
		createNotifications,
		createParentLinks,
		createLessonRequests,
		insertSystemGradingScale,
	}
	for _, step := range steps {
		if err := step(ctx); err != nil {
			return err
		}
	}

	return nil
}

func createUsers(ctx context.Context) error {
	return schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("email").Unique()
		table.Timestamp("email_verified_at").Nullable()
		// Немає в тих, хто зареєструвався лише через Google.
		table.String("password").Nullable()
		table.RememberToken()
		table.Timestamps()
		table.Boolean("is_active").Default(true).Index()
		table.String("avatar_url").Length(2048).Nullable()
		table.String("locale").Length(8).Default("uk")
		table.Timestamp("onboarded_at").Nullable()
		table.JSON("email_notifications").Nullable()
		table.Timestamp("parent_digest_sent_at").Nullable()
	})
}

// Google-акаунти в окремій таблиці, а не в колонках users, щоб привʼязувати й
// відвʼязувати їх у профілі.
func createSocialAccounts(ctx context.Context) error {
	return schema.Create(ctx, "social_accounts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("provider").Length(32)
		table.String("provider_id")
		table.String("email").Nullable()
		table.String("avatar_url").Length(2048).Nullable()
		table.Timestamps()

		table.Unique("provider", "provider_id")
		table.Unique("user_id", "provider")
	})
}

func createTeacherApplications(ctx context.Context) error {
	return schema.Create(ctx, "teacher_applications", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.JSON("subjects")
		table.Text("experience")
		table.String("contact").Nullable()
		table.String("status").Length(16).Default("pending").Index()
		table.ForeignID("reviewed_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("reviewed_at").Nullable()
		table.Text("reject_reason").Nullable()
		table.Timestamps()

		table.Index("user_id", "status")
	})
}

// Шкала без власника з найменшим id — системна (як `GradingScale::system()` у PHP).
func createGradingScales(ctx context.Context) error {
	return schema.Create(ctx, "grading_scales", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(80)
		table.JSON("thresholds")
		table.ForeignID("owner_id").Nullable().References("users").CascadeOnDelete()
		table.Timestamps()
	})
}

func createCourses(ctx context.Context) error {
	return schema.Create(ctx, "courses", func(table *schema.Blueprint) {
		table.ID()
		table.String("title")
		table.Text("description").Nullable()
		table.ForeignID("teacher_id").References("users").CascadeOnDelete()
		table.String("status").Default("active").Index()
		table.Timestamps()
		table.String("subject").Default("math").Index()
		table.SmallInteger("grade_level").Nullable()
		table.String("color").Length(32).Nullable()
		table.ForeignID("grading_scale_id").Nullable().Constrained().NullOnDelete()
	})
}

func createStudyGroups(ctx context.Context) error {
	return schema.Create(ctx, "study_groups", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("course_id").Constrained().CascadeOnDelete()
		table.String("name").Length(60)
		table.String("color").Length(20)
		table.String("invite_code").Length(12).Unique()
		table.Boolean("is_archived").Default(false)
		table.Timestamps()

		table.Unique("course_id", "name")
	})
}

func createEnrollments(ctx context.Context) error {
	return schema.Create(ctx, "enrollments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("course_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("role").Default("student")
		table.Timestamp("joined_at")
		table.Timestamps()
		table.ForeignID("study_group_id").Nullable().Constrained().NullOnDelete()

		table.Unique("course_id", "user_id")
		table.Index("user_id")
		table.Index("course_id", "study_group_id")
	})
}

// Групи, які веде асистент курсу.
func createAssistantGroups(ctx context.Context) error {
	return schema.Create(ctx, "assistant_groups", func(table *schema.Blueprint) {
		table.ForeignID("enrollment_id").Constrained().CascadeOnDelete()
		table.ForeignID("study_group_id").Constrained().CascadeOnDelete()

		table.Primary("enrollment_id", "study_group_id")
		table.Index("study_group_id")
	})
}

func createTopics(ctx context.Context) error {
	return schema.Create(ctx, "topics", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("course_id").Constrained().CascadeOnDelete()
		table.String("title")
		table.Integer("position")
		table.Timestamps()
		table.Text("description").Nullable()

		table.Index("course_id", "position")
	})
}

func createCourseInvites(ctx context.Context) error {
	return schema.Create(ctx, "course_invites", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("course_id").Constrained().CascadeOnDelete()
		table.String("code").Length(12).Unique()
		table.String("email").Nullable()
		table.ForeignID("created_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("expires_at")
		table.Timestamp("used_at").Nullable()
		table.ForeignID("used_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		table.Index("course_id", "created_at")
	})
}

func createStudentNotes(ctx context.Context) error {
	return schema.Create(ctx, "student_notes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("enrollment_id").Constrained().CascadeOnDelete()
		table.ForeignID("author_id").Nullable().References("users").NullOnDelete()
		table.Text("body")
		table.Timestamps()

		table.Index("enrollment_id", "created_at")
	})
}

func createProblems(ctx context.Context) error {
	return schema.Create(ctx, "problems", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("owner_id").References("users").CascadeOnDelete()
		table.String("title").Length(120).Nullable()
		table.String("subject").Length(20)
		table.Text("statement")
		table.Text("solution").Nullable()
		table.String("answer_type").Length(20)
		table.JSON("answer_spec")
		table.SmallInteger("default_points").Default(1)
		table.SmallInteger("difficulty").Nullable()
		table.JSON("tags")
		table.Timestamp("archived_at").Nullable()
		table.Timestamps()

		table.Index("owner_id", "subject")
		table.Index("owner_id", "archived_at")
	})
}

func createAssignments(ctx context.Context) error {
	return schema.Create(ctx, "assignments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("course_id").Constrained().CascadeOnDelete()
		table.ForeignID("topic_id").Nullable().Constrained().RestrictOnDelete()
		table.String("title").Length(160)
		table.Text("instructions").Nullable()
		table.String("kind").Length(20)
		table.String("status").Length(20)
		table.Timestamp("published_at").Nullable()
		table.Timestamp("closed_at").Nullable()
		table.Timestamp("due_at").Nullable()
		table.Boolean("allow_late").Default(false)
		table.SmallInteger("attempts_limit").Default(1)
		table.String("show_answers_after").Length(20)
		table.ForeignID("created_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		table.Index("course_id", "status")
		table.Index("topic_id")
	})
}

func createAssignmentProblems(ctx context.Context) error {
	return schema.Create(ctx, "assignment_problems", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("assignment_id").Constrained().CascadeOnDelete()
		table.ForeignID("problem_id").Constrained().CascadeOnDelete()
		table.SmallInteger("position")
		table.SmallInteger("points")

		table.Unique("assignment_id", "problem_id")
		table.Index("problem_id")
	})
}

// Кому видано завдання: курсу, групі чи окремому учню (`target_type`).
func createAssignmentTargets(ctx context.Context) error {
	return schema.Create(ctx, "assignment_targets", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("assignment_id").Constrained().CascadeOnDelete()
		table.String("target_type").Length(20)
		table.BigInteger("target_id")

		table.Unique("assignment_id", "target_type", "target_id")
		table.Index("target_type", "target_id")
	})
}

func createSubmissions(ctx context.Context) error {
	return schema.Create(ctx, "submissions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("assignment_id").Constrained().CascadeOnDelete()
		table.ForeignID("student_id").References("users").CascadeOnDelete()
		table.String("status").Length(20)
		table.SmallInteger("attempt").Default(1)
		table.Timestamp("submitted_at").Nullable()
		table.Boolean("is_late").Default(false)
		table.Timestamp("graded_at").Nullable()
		table.ForeignID("graded_by").Nullable().References("users").NullOnDelete()
		table.Decimal("score", 8, 2).Nullable()
		table.Decimal("max_score", 8, 2).Nullable()
		table.Decimal("percent", 5, 2).Nullable()
		table.SmallInteger("grade_12").Nullable()
		table.Timestamps()
		table.Timestamp("deadline_reminded_at").Nullable()

		table.Unique("assignment_id", "student_id", "attempt")
		table.Index("student_id", "status")
		table.Index("status", "submitted_at")
	})
}

func createAnswers(ctx context.Context) error {
	return schema.Create(ctx, "answers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("submission_id").Constrained().CascadeOnDelete()
		table.ForeignID("problem_id").Constrained().CascadeOnDelete()
		table.JSON("value").Nullable()
		table.String("auto_result").Length(20).Nullable()
		table.Decimal("auto_points", 8, 2).Nullable()
		table.Decimal("teacher_points", 8, 2).Nullable()
		table.Text("teacher_note").Nullable()
		table.Timestamps()

		table.Unique("submission_id", "problem_id")
		table.Index("problem_id")
	})
}

func createComments(ctx context.Context) error {
	return schema.Create(ctx, "comments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("submission_id").Constrained().CascadeOnDelete()
		table.ForeignID("problem_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("author_id").Nullable().References("users").NullOnDelete()
		table.Text("body")
		table.Timestamp("created_at").Nullable()

		table.Index("submission_id", "created_at")
	})
}

// Та сама схема, що в каналі `database` PHP-версії; пише її канал `channels.InApp`.
func createNotifications(ctx context.Context) error {
	return schema.Create(ctx, "notifications", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("type")
		table.Morphs("notifiable")
		table.Text("data")
		table.Timestamp("read_at").Nullable()
		table.Timestamps()

		table.Index("notifiable_type", "notifiable_id", "read_at")
		table.Index("notifiable_type", "notifiable_id", "created_at")
	})
}

// Поки батьки не підтвердили код, `parent_id` порожній.
func createParentLinks(ctx context.Context) error {
	return schema.Create(ctx, "parent_links", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("parent_id").Nullable().References("users").CascadeOnDelete()
		table.ForeignID("student_id").References("users").CascadeOnDelete()
		table.String("code").Length(16).Nullable().Unique()
		table.Timestamp("expires_at").Nullable()
		table.Timestamp("confirmed_at").Nullable()
		table.Timestamps()

		table.Unique("parent_id", "student_id")
		table.Index("student_id", "confirmed_at")
	})
}

func createLessonRequests(ctx context.Context) error {
	return schema.Create(ctx, "lesson_requests", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(100)
		table.String("contact").Length(100)
		table.String("subject").Nullable()
		table.SmallInteger("grade_level").Nullable()
		table.Text("comment").Nullable()
		table.String("status").Default("new")
		table.Timestamps()

		table.Index("status", "created_at")
	})
}

// Стандартна 12-бальна шкала, як у PHP-міграції 2026_12_10.
func insertSystemGradingScale(ctx context.Context) error {
	thresholds, err := json.Marshal([]map[string]int{
		{"grade": 12, "min": 96},
		{"grade": 11, "min": 90},
		{"grade": 10, "min": 84},
		{"grade": 9, "min": 76},
		{"grade": 8, "min": 68},
		{"grade": 7, "min": 60},
		{"grade": 6, "min": 52},
		{"grade": 5, "min": 44},
		{"grade": 4, "min": 36},
		{"grade": 3, "min": 26},
		{"grade": 2, "min": 16},
		{"grade": 1, "min": 0},
	})
	if err != nil {
		return err
	}

	// Час бере база: у міграції немає годинника застосунку (date.Now). Явно в UTC,
	// як пише застосунок, — незалежно від TimeZone сесії PostgreSQL.
	_, err = db.Exec(ctx,
		`insert into grading_scales (name, thresholds, owner_id, created_at, updated_at)
		 values (?, ?, null, (now() at time zone 'utc')::timestamp(0), (now() at time zone 'utc')::timestamp(0))`,
		"Стандартна 12-бальна", string(thresholds))

	return err
}
