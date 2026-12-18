package gradebook

import (
	"context"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/actions/submissions"
	"app/input"
	"app/models"
)

// Відмови AssertGradingScaleService і UpdateGradingScaleService — англійською,
// перекладає фронтенд.
const (
	lowestMustStartAtZero = "Grade 1 must start at 0%."
	mustGrow              = "Each higher grade needs a higher minimum percent."
	scaleOfArchivedCourse = "The course is archived. Its grading scale can no longer be changed."
)

// ScaleProps — GradingScaleResource: шкала курсу й стандартна, щоб редактор міг скинути
// пороги до стандартних. Пороги — від 12 до 1.
type ScaleProps struct {
	Thresholds        []models.GradeThreshold `json:"thresholds"`
	DefaultThresholds []models.GradeThreshold `json:"default_thresholds"`
	IsCustom          bool                    `json:"is_custom"`
}

// Scale — GradingScaleService::findForCourse.
func Scale(ctx context.Context, course *models.Course) (ScaleProps, error) {
	scale, err := submissions.ResolveScale(ctx, course)
	if err != nil {
		return ScaleProps{}, err
	}
	system, err := model.Query[models.GradingScale]().WhereNull("owner_id").OrderBy("id").First(ctx)
	if err != nil {
		return ScaleProps{}, err
	}

	thresholds, defaults := sortedThresholds(scale.Thresholds.V), sortedThresholds(system.Thresholds.V)

	return ScaleProps{Thresholds: thresholds, DefaultThresholds: defaults, IsCustom: !slices.Equal(thresholds, defaults)}, nil
}

// sortedThresholds — від вищої оцінки до нижчої.
func sortedThresholds(thresholds []models.GradeThreshold) []models.GradeThreshold {
	sorted := slices.Clone(thresholds)
	if sorted == nil {
		sorted = []models.GradeThreshold{}
	}
	slices.SortStableFunc(sorted, func(a, b models.GradeThreshold) int { return b.Grade - a.Grade })

	return sorted
}

// UpdateScale — UpdateGradingScaleService: власні пороги шкали курсу. Перша зміна
// створює курсу власну шкалу (системна лишається для інших курсів), наступні правлять
// її. Після коміту оцінки всіх здач курсу перераховуються в черзі (RecalculateCourseGrades).
//
// Курс блокується ексклюзивно (lockCourseExclusive) — першим, як і скрізь (курс →
// завдання → здача). Цей замок конфліктує з FOR SHARE, яким оцінювання (здача з
// автоперевіркою, оцінка викладачем, повернення) бере курс ПЕРЕД тим, як прочитати шкалу. Тож оцінювання, що вже прочитало
// стару шкалу, комітиться раніше, ніж зміна шкали отримає замок, а нове — чекає коміту
// й читає вже нову. Перерахунок ставиться в чергу лише після коміту, тобто бачить усі
// оцінки, поставлені за старою шкалою, і виправляє їх; оцінка за старою шкалою після
// перерахунку записатися не може. Дві одночасні зміни йдуть по черзі й не створюють
// курсу дві власні шкали.
//
// thresholds — від 12 до 1 (обробник сортує).
func UpdateScale(ctx context.Context, courseID int64, thresholds []models.GradeThreshold) error {
	if err := assertScale(thresholds); err != nil {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := lockCourseExclusive(ctx, courseID); err != nil {
			return err
		}
		course, err := model.Find[models.Course](ctx, courseID)
		if err != nil {
			return err
		}
		if course.Status != models.CourseActive {
			return input.Invalid("thresholds", scaleOfArchivedCourse)
		}

		var scale *models.GradingScale
		if course.GradingScaleID != nil {
			found, err := model.Find[models.GradingScale](ctx, *course.GradingScaleID)
			if err != nil && !db.IsNotFound(err) {
				return err
			}
			if err == nil && found.OwnerID != nil {
				scale = &found
			}
		}

		if scale == nil {
			created := models.GradingScale{
				Name:       truncateRunes("Шкала курсу «"+course.Title+"»", 80),
				Thresholds: db.JSON[[]models.GradeThreshold]{V: thresholds},
				OwnerID:    &course.TeacherID,
			}
			if err := model.Create(ctx, &created); err != nil {
				return err
			}
			if err := model.Update(ctx, &course, db.Values{"grading_scale_id": created.ID}); err != nil {
				return err
			}
		} else if err := model.Update(ctx, scale, db.Values{
			"thresholds": db.JSON[[]models.GradeThreshold]{V: thresholds},
		}); err != nil {
			return err
		}

		// Усередині транзакції черга чекає коміту: воркер не візьме перерахунок, поки
		// нова шкала не стане видимою, а відкат його скасує.
		_, err = queue.Dispatch(ctx, RecalculateCourseGrades{CourseID: course.ID})

		return err
	})
}

// assertScale — AssertGradingScaleService: вища оцінка — вищий поріг, а 1 — від нуля.
// Інакше якийсь відсоток лишився б без оцінки або дві оцінки ділили б один відсоток.
func assertScale(thresholds []models.GradeThreshold) error {
	lowest := thresholds[len(thresholds)-1]
	if lowest.Grade != 1 || lowest.Min != 0 {
		return input.Invalid("thresholds", lowestMustStartAtZero)
	}
	for i := 1; i < len(thresholds); i++ {
		if thresholds[i].Min >= thresholds[i-1].Min {
			return input.Invalid("thresholds", mustGrow)
		}
	}

	return nil
}

func truncateRunes(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}

	return string(runes[:n])
}

// lockCourseExclusive — FOR NO KEY UPDATE, а не FOR UPDATE, як у PHP. Для гарантії
// досить і його: він конфліктує з FOR SHARE оцінювання й перерахунку (і з замком складу
// курсу, lockRoster). FOR UPDATE ще й чекав би на KEY SHARE, який до коміту тримає кожна
// вставка з ключем на курс — вступ (запис у enrollments), нове завдання, тема, — хоча
// шкалі вони не заважають (перевірено двома сесіями Postgres).
func lockCourseExclusive(ctx context.Context, courseID int64) error {
	// Курсу немає — замка теж; «не знайдено» скаже model.Find після нього.
	_, err := db.Select[int64](ctx, `select id from courses where id = ? for no key update`, courseID)

	return err
}
