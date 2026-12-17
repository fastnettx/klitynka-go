package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Та сама схема, що в PHP-версії (канал `database`), щоб дані переїхали без змін.
func createNotificationsTable(ctx context.Context) error {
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
