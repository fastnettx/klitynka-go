package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Повідомлення (G16): розмова учня з викладачами курсу — одна на пару «курс + учень».
// PHP-відповідника немає.
func createConversationTables(ctx context.Context) error {
	if err := schema.Create(ctx, "conversations", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("course_id").Constrained().CascadeOnDelete()
		table.ForeignID("student_id").References("users").CascadeOnDelete()
		// Останнє повідомлення: для порядку списку й лічильника непрочитаних без підзапиту.
		table.BigInteger("last_message_id").Default(0)
		table.Timestamp("last_message_at").Nullable()
		table.Timestamps()

		table.Unique("course_id", "student_id")
		table.Index("student_id")
		table.Index("last_message_at")
	}); err != nil {
		return err
	}

	// Повідомлення не редагуються; removed_at — автор прибрав своє (текст лишається
	// в базі для розгляду скарги, у props не віддається).
	if err := schema.Create(ctx, "messages", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("conversation_id").Constrained().CascadeOnDelete()
		table.ForeignID("author_id").Nullable().References("users").NullOnDelete()
		table.Text("body")
		table.Timestamp("removed_at").Nullable()
		table.Timestamp("created_at")

		table.Index("conversation_id", "id")
	}); err != nil {
		return err
	}

	// До якого повідомлення учасник дочитав і про яке йому вже надіслано лист.
	if err := schema.Create(ctx, "conversation_reads", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("conversation_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.BigInteger("last_read_message_id").Default(0)
		table.BigInteger("notified_message_id").Default(0)
		table.Timestamps()

		table.Unique("conversation_id", "user_id")
		table.Index("user_id")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "message_reports", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("message_id").Constrained().CascadeOnDelete()
		table.ForeignID("reporter_id").References("users").CascadeOnDelete()
		table.String("reason").Length(500).Nullable()
		table.Timestamp("resolved_at").Nullable()
		table.ForeignID("resolved_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("created_at")

		table.Unique("message_id", "reporter_id")
		table.Index("resolved_at")
	})
}
