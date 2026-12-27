package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Шкала, за якою рахується спроба (G14), — копія на момент старту: заміна чи видалення
// шкали року не змінює бал і поріг того, хто вже почав.
func addScaleToNmtAttempts(ctx context.Context) error {
	return schema.Alter(ctx, "nmt_attempts", func(table *schema.Blueprint) {
		table.JSON("scale").Nullable()
	})
}
