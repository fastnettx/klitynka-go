package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/mailtest"

	"app/mails"
	"app/tests"
)

// Як буде з нагадуваннями про дедлайн і листами батькам: розклад перевіряється
// керованим часом, а пошта — підробкою, без воркера й SMTP.
func TestScheduledPrototypeMailRunsAtMidnightOnly(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	client.TravelTo(time.Date(2030, time.March, 4, 23, 59, 30, 0, time.UTC))
	client.Command("schedule:run").AssertSuccessful()
	emails.AssertNothingSent()

	client.TravelTo(time.Date(2030, time.March, 5, 0, 0, 10, 0, time.UTC))
	client.Command("schedule:run").AssertSuccessful()
	emails.AssertSentTimes[mails.PrototypeHello](1)
	emails.AssertQueuedTimes[mails.PrototypeHello](1)
}
