package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Цікаві задачі (G10): головоломки платформи, спроби й розвʼязання учнів, відзнаки,
// бонусні заняття й налаштування платформи. PHP-відповідника немає.
func createPuzzleTables(ctx context.Context) error {
	if err := schema.Create(ctx, "puzzles", func(table *schema.Blueprint) {
		table.ID()
		table.String("title").Length(120)
		table.Text("statement")
		table.Text("hint").Nullable()
		table.Text("solution").Nullable()
		table.String("answer_type").Length(20)
		table.JSON("answer_spec")
		table.SmallInteger("difficulty")
		table.String("status").Length(20).Default("draft")
		table.Timestamp("published_at").Nullable()
		table.ForeignID("created_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		table.Index("status", "published_at")
	}); err != nil {
		return err
	}

	// Кожна відповідь учня: для статистики адміна й паузи після помилки.
	if err := schema.Create(ctx, "puzzle_attempts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("puzzle_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.JSON("value")
		table.Boolean("is_correct")
		table.Timestamp("created_at")

		table.Index("puzzle_id", "user_id", "created_at")
		table.Index("user_id")
	}); err != nil {
		return err
	}

	// Перша правильна відповідь: зірки даються один раз, тому пара унікальна.
	if err := schema.Create(ctx, "puzzle_solves", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("puzzle_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.SmallInteger("stars")
		table.Integer("attempts_count")
		table.Timestamp("solved_at")

		table.Unique("puzzle_id", "user_id")
		table.Index("user_id", "solved_at")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "user_badges", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("badge").Length(40)
		table.Timestamp("awarded_at")

		table.Unique("user_id", "badge")
	}); err != nil {
		return err
	}

	// stars_threshold — позначка зірок, за яку дано заняття (50, 100…); пара унікальна,
	// тож одну позначку двічі не зарахувати.
	if err := schema.Create(ctx, "bonus_lessons", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Integer("stars_threshold")
		table.Timestamp("earned_at")
		table.Timestamp("redeemed_at").Nullable()
		table.ForeignID("redeemed_by").Nullable().References("users").NullOnDelete()

		table.Unique("user_id", "stars_threshold")
		table.Index("redeemed_at")
	}); err != nil {
		return err
	}

	// Налаштування платформи, які змінює адміністратор (поріг бонусного заняття).
	return schema.Create(ctx, "app_settings", func(table *schema.Blueprint) {
		table.ID()
		table.String("key").Length(64).Unique()
		table.String("value")
		table.Timestamp("updated_at")
	})
}
