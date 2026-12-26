package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Навчання без оплати (G17): відкриті курси, згода викладача перевіряти їхні роботи,
// закріплення роботи за перевіряльником і позначка, чи пішла здача на ручну перевірку.
// PHP-відповідника немає.
func addFreeLearningColumns(ctx context.Context) error {
	if err := schema.Alter(ctx, "courses", func(table *schema.Blueprint) {
		// Відкритий курс: учень вступає сам, без коду. Позначає лише адміністратор.
		table.Boolean("is_open").Default(false).Index()
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		// Викладач погодився брати роботи відкритих курсів зі спільної черги.
		table.Boolean("reviews_open_courses").Default(false)
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "submissions", func(table *schema.Blueprint) {
		// Хто взяв роботу зі спільної черги й коли (закріплення на 48 годин).
		table.ForeignID("claimed_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("claimed_at").Nullable()
		// Здача відкритого курсу з задачами ручної перевірки: counted — пішла на
		// перевірку й зарахована в місячний ліміт; skipped_limit / skipped_late — на
		// ручну перевірку не прийнята (ліміт вичерпано / після дедлайну).
		table.String("free_review").Nullable()

		table.Index("claimed_by")
		table.Index("student_id", "free_review", "submitted_at")
	})
}
