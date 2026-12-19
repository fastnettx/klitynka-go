package gradebook

import (
	"context"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Відмови перевірки порогів (AssertGradingScaleService) для адмінки, що показує їх
// українською.
const (
	LowestMustStartAtZero = lowestMustStartAtZero
	MustGrow              = mustGrow
)

// UpdateSystemScale — UpdateSystemGradingScaleService: адмін змінює стандартну шкалу.
// Нові пороги діють для курсів, створених після зміни. Курс без власної шкали рахує за
// системною «наживо», тому перед зміною кожен такий курс отримує копію старих порогів:
// оцінки наявних курсів не змінюються й перераховувати нічого не треба.
//
// thresholds — від 12 до 1.
func UpdateSystemScale(ctx context.Context, thresholds []models.GradeThreshold) error {
	if err := assertScale(thresholds); err != nil {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		system, err := model.Query[models.GradingScale]().WhereNull("owner_id").OrderBy("id").LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if slices.Equal(system.Thresholds.V, thresholds) {
			return nil
		}

		// FOR UPDATE конфліктує і з замком зміни шкали викладачем (FOR NO KEY UPDATE), і з
		// FOR SHARE оцінювання. Курс, що за цей час отримав власну шкалу, після очікування
		// вже не підпадає під умову (Postgres перечитує рядок), тож дві власні шкали він
		// не отримає; оцінка, що чекала на курс, прочитає вже його копію старих порогів.
		courses, err := model.Query[models.Course]().WhereNull("grading_scale_id").OrderBy("id").LockForUpdate().Get(ctx)
		if err != nil {
			return err
		}
		for _, course := range courses {
			copied := models.GradingScale{
				Name:       truncateRunes("Шкала курсу «"+course.Title+"»", 80),
				Thresholds: db.JSON[[]models.GradeThreshold]{V: system.Thresholds.V},
				OwnerID:    &course.TeacherID,
			}
			if err := model.Create(ctx, &copied); err != nil {
				return err
			}
			if err := model.Update(ctx, &course, db.Values{"grading_scale_id": copied.ID}); err != nil {
				return err
			}
		}

		return model.Update(ctx, &system, db.Values{"thresholds": db.JSON[[]models.GradeThreshold]{V: thresholds}})
	})
}
