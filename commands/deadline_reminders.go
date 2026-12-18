package commands

import (
	"context"

	"go.laravel.com/console"

	"app/actions/notify"
)

// DeadlineReminders — SendDeadlineRemindersCommand. Розклад — кожні 15 хвилин.
//
// Запуск вручну: laravel notifications:deadline-reminders
type DeadlineReminders struct{}

func (*DeadlineReminders) Name() string { return "notifications:deadline-reminders" }
func (*DeadlineReminders) Description() string {
	return "Нагадати учням, у яких до дедлайну менше доби, а робота не здана"
}

func (*DeadlineReminders) Run(ctx context.Context, c *console.Console) error {
	sent, err := notify.DeadlineReminders(ctx)
	if err != nil {
		return err
	}
	c.Infof("Нагадувань надіслано: %d", sent)

	return nil
}
