package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Вимоги до викладача (G18): освіта, посилання на диплом чи профіль і готовність
// перевіряти роботи відкритих курсів. PHP-відповідника немає.
func addTeacherApplicationRequirements(ctx context.Context) error {
	return schema.Alter(ctx, "teacher_applications", func(table *schema.Blueprint) {
		// Nullable: у заявках, поданих до G18, освіти немає; нова форма її вимагає.
		table.Text("education").Nullable()
		table.String("profile_url").Nullable()
		// Лише побажання: згода users.reviews_open_courses вмикається зі схваленням.
		table.Boolean("wants_open_reviews").Default(false)
	})
}
