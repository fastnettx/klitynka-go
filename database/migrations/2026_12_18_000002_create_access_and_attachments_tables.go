package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Власні заміни пакетів PHP-версії:
//   - spatie/permission → roles, permissions, role_permissions, user_roles.
//     Прямих прав користувача (model_has_permissions) немає: у PHP їх не видають
//     з розділу 12, таблиця порожня. guard_name зайвий — guard один.
//   - spatie/medialibrary → attachments (файли задач і фото відповідей).
func createAccessAndAttachmentsTables(ctx context.Context) error {
	if err := schema.Create(ctx, "roles", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "permissions", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "role_permissions", func(table *schema.Blueprint) {
		table.ForeignID("role_id").Constrained().CascadeOnDelete()
		table.ForeignID("permission_id").Constrained().CascadeOnDelete()

		table.Primary("role_id", "permission_id")
		table.Index("permission_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "user_roles", func(table *schema.Blueprint) {
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("role_id").Constrained().CascadeOnDelete()

		table.Primary("user_id", "role_id")
		table.Index("role_id")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "attachments", func(table *schema.Blueprint) {
		table.ID()
		// Власник файлу: models.Problem (figures) або models.Answer (photos).
		table.Morphs("attachable")
		table.String("collection").Length(32)
		table.String("disk").Length(32)
		table.String("path").Length(512).Unique()
		table.String("original_name")
		table.String("mime_type").Length(127)
		table.BigInteger("size")
		table.Integer("position").Default(0)
		table.Timestamps()

		table.Index("attachable_type", "attachable_id", "collection", "position")
	})
}
