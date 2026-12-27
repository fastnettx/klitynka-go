package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Предметні коефіцієнти для калькулятора конкурсного бала (G14): один набір на рік.
// data — галузевий коефіцієнт і спеціальності з офіційного додатка.
func createNmtCoefficientsTable(ctx context.Context) error {
	return schema.Create(ctx, "nmt_coefficients", func(table *schema.Blueprint) {
		table.ID()
		table.SmallInteger("year").Unique()
		table.String("source")
		table.JSON("data")
		table.Timestamps()
	})
}
