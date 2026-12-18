package submissions

import (
	"context"

	"app/models"
)

// SetAfterPhotoStored ставить крок між завантаженням файла й записом рядка фото;
// повертає функцію, що прибирає його.
func SetAfterPhotoStored(step func(ctx context.Context, answer models.Answer)) (restore func()) {
	previous := afterPhotoStored
	afterPhotoStored = step

	return func() { afterPhotoStored = previous }
}

// SetBeforeAnswerCopy ставить крок перед копією кожної відповіді під час
// повернення роботи; повертає функцію, що прибирає його.
func SetBeforeAnswerCopy(step func(ctx context.Context, n int) error) (restore func()) {
	previous := beforeAnswerCopy
	beforeAnswerCopy = step

	return func() { beforeAnswerCopy = previous }
}
