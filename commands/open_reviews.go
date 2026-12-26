package commands

import (
	"context"

	"go.laravel.com/console"

	"app/actions/notify"
	"app/actions/openreviews"
)

// OpenReviewsRelease — повернути в спільну чергу роботи відкритих курсів, які взяли
// й не перевірили за 48 годин (G17). Розклад — щогодини.
//
// Запуск вручну: laravel open-reviews:release
type OpenReviewsRelease struct{}

func (*OpenReviewsRelease) Name() string { return "open-reviews:release" }
func (*OpenReviewsRelease) Description() string {
	return "Повернути в чергу роботи відкритих курсів, узяті понад 48 годин тому"
}

func (*OpenReviewsRelease) Run(ctx context.Context, c *console.Console) error {
	released, err := openreviews.ReleaseExpired(ctx)
	if err != nil {
		return err
	}
	c.Infof("Робіт повернуто в чергу: %d", released)

	return nil
}

// OpenReviewDigest — щоденний лист перевіряльникам «у черзі N робіт» (G17).
//
// Запуск вручну: laravel notifications:open-review-digest
type OpenReviewDigest struct{}

func (*OpenReviewDigest) Name() string { return "notifications:open-review-digest" }
func (*OpenReviewDigest) Description() string {
	return "Надіслати перевіряльникам відкритих курсів зведення про чергу"
}

func (*OpenReviewDigest) Run(ctx context.Context, c *console.Console) error {
	sent, err := notify.OpenReviewDigest(ctx)
	if err != nil {
		return err
	}
	c.Infof("Листів надіслано: %d", sent)

	return nil
}
