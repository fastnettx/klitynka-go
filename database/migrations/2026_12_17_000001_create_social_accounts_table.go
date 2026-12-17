package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Як у PHP-версії: Google-акаунти в окремій таблиці, а не в колонках users,
// щоб привʼязувати й відвʼязувати їх у профілі. Пароль стає необовʼязковим для тих,
// хто зареєструвався лише через Google.
func createSocialAccountsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "social_accounts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("provider").Length(32)
		table.String("provider_id")
		table.String("email").Nullable()
		table.String("avatar_url").Length(2048).Nullable()
		table.Timestamps()

		table.Unique("provider", "provider_id")
		table.Unique("user_id", "provider")
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("password").Nullable().Change()
	})
}
