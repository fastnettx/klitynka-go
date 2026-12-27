package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Підготовка до НМТ (G14): теми, тести із задач банку, шкала переведення балів і
// спроби. PHP-відповідника немає.
func createNmtTables(ctx context.Context) error {
	if err := schema.Create(ctx, "nmt_topics", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(120)
		table.String("section").Length(20)
		table.SmallInteger("position")
		table.Timestamps()

		table.Unique("section", "name")
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "problems", func(table *schema.Blueprint) {
		table.ForeignID("nmt_topic_id").Nullable().References("nmt_topics").NullOnDelete()
		// Ключ для перенесення тестів між базами: за ним повторний імпорт впізнає задачу.
		table.String("nmt_key").Length(64).Nullable().Unique()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "nmt_tests", func(table *schema.Blueprint) {
		table.ID()
		table.String("title").Length(120)
		table.SmallInteger("year")
		table.String("kind").Length(20)
		table.ForeignID("nmt_topic_id").Nullable().References("nmt_topics").RestrictOnDelete()
		table.SmallInteger("duration_minutes")
		table.Boolean("is_official").Default(false)
		table.String("source").Nullable()
		table.Boolean("is_published").Default(false)
		table.String("nmt_key").Length(64).Nullable().Unique()
		table.ForeignID("created_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		table.Index("is_published", "year")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "nmt_test_problems", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("nmt_test_id").References("nmt_tests").CascadeOnDelete()
		table.ForeignID("problem_id").Constrained().CascadeOnDelete()
		table.SmallInteger("position")
		table.SmallInteger("points")

		table.Unique("nmt_test_id", "problem_id")
		table.Index("problem_id")
	}); err != nil {
		return err
	}

	// Одна шкала на рік: points — список пар «тестовий бал → бал 100–200».
	if err := schema.Create(ctx, "nmt_scales", func(table *schema.Blueprint) {
		table.ID()
		table.SmallInteger("year").Unique()
		table.String("source").Nullable()
		// Навчальна шкала з демо-даних: в експорт тесту не потрапляє.
		table.Boolean("is_demo").Default(false)
		table.JSON("points")
		table.Timestamps()
	}); err != nil {
		return err
	}

	// Спроба — учня (user_id) або гостя (guest_key у його сесії).
	if err := schema.Create(ctx, "nmt_attempts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("nmt_test_id").References("nmt_tests").RestrictOnDelete()
		table.ForeignID("user_id").Nullable().Constrained().CascadeOnDelete()
		table.String("guest_key").Length(64).Nullable()
		table.Boolean("with_timer").Default(true)
		table.Timestamp("started_at")
		table.Timestamp("finished_at").Nullable()
		table.Decimal("score", 8, 2).Nullable()
		table.Decimal("max_score", 8, 2).Nullable()
		table.SmallInteger("scaled_score").Nullable()

		table.Index("user_id", "started_at")
		table.Index("guest_key")
		table.Index("nmt_test_id")
		table.Index("finished_at", "started_at")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "nmt_attempt_answers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("nmt_attempt_id").References("nmt_attempts").CascadeOnDelete()
		table.ForeignID("problem_id").Constrained().CascadeOnDelete()
		table.JSON("value").Nullable()
		table.String("result").Length(20).Nullable()
		table.Decimal("points", 8, 2).Nullable()

		table.Unique("nmt_attempt_id", "problem_id")
		table.Index("problem_id")
	})
}
