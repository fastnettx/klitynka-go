package notify

import (
	"context"

	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/access"
	"app/actions/openreviews"
	"app/mails"
	"app/models"
)

// OpenReviewDigest — лист перевіряльникам відкритих курсів (G17): «у черзі N робіт».
// Раз на день і лише коли черга не порожня; на кожну здачу не пишемо. Отримують
// активні акаунти з підтвердженою поштою, що ввімкнули згоду й досі мають право.
// Повертає, скільки листів поставлено в чергу.
func OpenReviewDigest(ctx context.Context) (int, error) {
	waiting, err := openreviews.WaitingCount(ctx)
	if err != nil || waiting == 0 {
		return 0, err
	}
	reviewers, err := model.Query[models.User]().
		WhereEq("reviews_open_courses", true).
		WhereEq("is_active", true).
		WhereNotNull("email_verified_at").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return 0, err
	}

	sent := 0
	for i := range reviewers {
		allowed, err := access.Can(ctx, reviewers[i].ID, access.OpenReviewsTake)
		if err != nil {
			return sent, err
		}
		if !allowed {
			continue
		}
		letter := mails.OpenReviewQueue{Count: waiting, URL: link(ctx, "/open-reviews")}
		if err := mail.To(&reviewers[i]).Queue(ctx, letter); err != nil {
			report(ctx, "queueing open review digest", err)
			continue
		}
		sent++
	}

	return sent, nil
}
