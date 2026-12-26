package commands

import (
	"context"

	"go.laravel.com/console"

	"app/actions/notify"
)

// MessageReminders — листи про непрочитані повідомлення в розмовах (G16). Розклад —
// кожні 5 хвилин.
//
// Запуск вручну: laravel notifications:message-reminders
type MessageReminders struct{}

func (*MessageReminders) Name() string { return "notifications:message-reminders" }
func (*MessageReminders) Description() string {
	return "Надіслати листи тим, хто за 15 хвилин не прочитав повідомлення в розмові"
}

func (*MessageReminders) Run(ctx context.Context, c *console.Console) error {
	sent, err := notify.MessageReminders(ctx)
	if err != nil {
		return err
	}
	c.Infof("Листів надіслано: %d", sent)

	return nil
}
