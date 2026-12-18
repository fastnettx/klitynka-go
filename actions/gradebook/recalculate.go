package gradebook

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/actions/submissions"
	"app/models"
)

// recalculateChunk — скільки здач перераховується в одній транзакції: курс тримається
// FOR SHARE лише на час частини, тож нова зміна шкали не чекає весь перерахунок.
const recalculateChunk = 500

// RecalculateCourseGrades — RecalculateCourseGradesJob: перераховує `grade_12` усіх
// здач курсу після зміни шкали. Відсоток не змінюється — лише оцінка, яку він дає.
// Здачі без відсотка (ще не оцінені або повернені до того, як усі задачі отримали бали)
// не чіпаються. Ставить UpdateScale після коміту.
//
// Живе тут, а не в пакеті jobs: jobs імпортував би gradebook, а gradebook — jobs.
type RecalculateCourseGrades struct {
	CourseID int64
}

func (RecalculateCourseGrades) JobName() string { return "gradebook.recalculate-course-grades" }

// JobOptions — чекання в черзі за іншим перерахунком того самого курсу не витрачає
// спроб: важить час (retryUntil у PHP).
func (RecalculateCourseGrades) JobOptions() queue.Options {
	return queue.Options{RetryFor: 10 * time.Minute}
}

// Middleware — два перерахунки одного курсу не йдуть одночасно (WithoutOverlapping у
// PHP): після двох швидких змін поспіль другий чекає першого, а не дублює роботу.
// Правильності це не потрібне — кожна частина сама читає чинну шкалу під замком курсу
// (Recalculate), — лише щоб не рахувати те саме двічі паралельно.
func (j RecalculateCourseGrades) Middleware() []queue.Middleware {
	return []queue.Middleware{withoutOverlapping("recalculate-course-grades:" + strconv.FormatInt(j.CourseID, 10))}
}

func (j RecalculateCourseGrades) Handle(ctx context.Context) error {
	return Recalculate(ctx, j.CourseID)
}

// withoutOverlapping — замок у кеші на ключ; зайнятий — завдання повертається в чергу
// за 5 секунд. Замок довший за таймаут воркера: якщо воркер упаде, курс звільниться сам.
func withoutOverlapping(key string) queue.Middleware {
	return func(ctx context.Context, next func(ctx context.Context) error) error {
		lock := cache.Lock(key, 2*time.Minute)
		acquired, err := lock.Acquire(ctx)
		if err != nil {
			return err
		}
		if !acquired {
			return queue.Release(5 * time.Second)
		}
		defer func() { _, _ = lock.Release(context.WithoutCancel(ctx)) }()

		return next(ctx)
	}
}

// Recalculate перераховує оцінки курсу частинами по recalculateChunk здач за id. Кожна
// частина — окрема транзакція з тим самим порядком замків, що й скрізь: спершу курс
// FOR SHARE, потім здачі FOR UPDATE за зростанням id. Шкала читається всередині
// частини, під замком курсу, тож частина пише оцінки за шкалою, чинною на момент її
// коміту: зміна шкали (FOR NO KEY UPDATE на курсі — конфліктує з FOR SHARE) не може закомітитися посеред частини.
// Тому й два перерахунки, що перетнулися, не запишуть оцінок за старішою шкалою.
// Відсоток читається з заблокованого рядка: якщо викладач тим часом переоцінив роботу,
// частина бачить уже новий відсоток.
func Recalculate(ctx context.Context, courseID int64) error {
	var after int64
	for {
		last, more, err := recalculatePart(ctx, courseID, after)
		if err != nil || !more {
			return err
		}
		after = last
	}
}

func recalculatePart(ctx context.Context, courseID, after int64) (last int64, more bool, err error) {
	err = db.Transaction(ctx, func(ctx context.Context) error {
		course, err := model.Query[models.Course]().WhereEq("id", courseID).SharedLock().First(ctx)
		if db.IsNotFound(err) {
			// Курс видалили — перераховувати нічого.
			return nil
		}
		if err != nil {
			return err
		}
		scale, err := submissions.ResolveScale(ctx, &course)
		if err != nil {
			return err
		}

		rows, err := model.Query[models.Submission]().
			WhereIn("assignment_id", db.Table("assignments").Select("id").WhereEq("course_id", courseID)).
			WhereNotNull("percent").
			WhereGt("id", after).
			OrderBy("id").
			Limit(recalculateChunk).
			LockForUpdate().
			Get(ctx)
		if err != nil {
			return err
		}

		for i := range rows {
			grade := int16(scale.GradeFor(rows[i].Percent.Float64()))
			if rows[i].Grade12 == nil || *rows[i].Grade12 != grade {
				if err := model.Update(ctx, &rows[i], db.Values{"grade_12": grade}); err != nil {
					return err
				}
			}
		}
		if len(rows) > 0 {
			last = rows[len(rows)-1].ID
		}
		more = len(rows) == recalculateChunk

		return nil
	})

	return last, more, err
}
