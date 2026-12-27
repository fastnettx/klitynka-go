package commands

import (
	"context"

	"go.laravel.com/console"

	"app/actions/nmt"
)

// NmtFinishExpired — закрити спроби тестів НМТ, у яких вийшов час (G14).
//
// Запуск вручну: laravel nmt:finish-expired
type NmtFinishExpired struct{}

func (*NmtFinishExpired) Name() string { return "nmt:finish-expired" }
func (*NmtFinishExpired) Description() string {
	return "Завершити спроби тестів НМТ, у яких вийшов час"
}

func (*NmtFinishExpired) Run(ctx context.Context, c *console.Console) error {
	finished, err := nmt.FinishExpired(ctx)
	c.Infof("Спроб завершено: %d", finished)

	return err
}
