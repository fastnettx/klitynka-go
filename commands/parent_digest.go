package commands

import (
	"context"

	"go.laravel.com/console"

	"app/actions/notify"
)

// ParentDigest — SendParentDigestsCommand. Розклад — щогодини; команда сама знає,
// кому лист уже пішов, і поза вікном «неділя 18:00 за Києвом + 48 год» нічого не шле.
//
// Запуск вручну: laravel notifications:parent-digest
type ParentDigest struct{}

func (*ParentDigest) Name() string { return "notifications:parent-digest" }
func (*ParentDigest) Description() string {
	return "Щотижневий лист батькам: оцінки, пропущене й дедлайни дітей"
}

func (*ParentDigest) Run(ctx context.Context, c *console.Console) error {
	sent, err := notify.ParentDigests(ctx)
	if err != nil {
		return err
	}
	c.Infof("Листів батькам надіслано: %d", sent)

	return nil
}
