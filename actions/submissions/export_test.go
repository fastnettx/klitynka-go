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
