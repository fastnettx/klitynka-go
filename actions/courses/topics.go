package courses

import (
	"context"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/input"
	"app/models"
)

// lockTopics блокує рядок курсу: зміни порядку тем ідуть по черзі. Блокування
// конфліктує з FOR NO KEY UPDATE складу курсу, тож поки тема видаляється, завдання
// в неї не створиш (G5).
func lockTopics(ctx context.Context, courseID int64) error {
	_, err := model.Query[models.Course]().WhereEq("id", courseID).LockForUpdate().First(ctx)

	return err
}

// CreateTopic додає тему в кінець курсу.
func CreateTopic(ctx context.Context, course *models.Course, title string, description *string) (models.Topic, error) {
	topic := models.Topic{CourseID: course.ID, Title: title, Description: description}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := lockTopics(ctx, course.ID); err != nil {
			return err
		}

		last, err := model.Query[models.Topic]().WhereEq("course_id", course.ID).Max[*int32](ctx, "position")
		if err != nil {
			return err
		}
		topic.Position = 1
		if last != nil {
			topic.Position = *last + 1
		}

		return model.Create(ctx, &topic)
	})

	return topic, err
}

// RenameTopic змінює назву й опис; порядок лишається.
func RenameTopic(ctx context.Context, topic *models.Topic, title string, description *string) error {
	return model.Update(ctx, topic, db.Values{"title": title, "description": description})
}

// ReorderTopics ставить теми в порядку списку. Список — усі теми курсу рівно по разу:
// застарілий (тему щойно додали чи видалили в іншій вкладці) відхиляється.
func ReorderTopics(ctx context.Context, course *models.Course, topicIDs []int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := lockTopics(ctx, course.ID); err != nil {
			return err
		}

		current, err := model.Query[models.Topic]().WhereEq("course_id", course.ID).Pluck[int64](ctx, "id")
		if err != nil {
			return err
		}
		sent := slices.Sorted(slices.Values(topicIDs))
		slices.Sort(current)
		if !slices.Equal(sent, current) {
			return input.Invalid("topic_ids", "The list must contain every topic of this course exactly once.")
		}

		for i, id := range topicIDs {
			if _, err := model.Query[models.Topic]().WhereEq("id", id).
				Update(ctx, db.Values{"position": i + 1}); err != nil {
				return err
			}
		}

		return nil
	})
}

// DeleteTopic видаляє тему без завдань і зсуває наступні вгору.
func DeleteTopic(ctx context.Context, topic *models.Topic) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := lockTopics(ctx, topic.CourseID); err != nil {
			return err
		}

		// Позиція могла змінитися, поки чекали блокування.
		fresh, err := model.Find[models.Topic](ctx, topic.ID)
		if err != nil {
			return err
		}

		used, err := model.Query[models.Assignment]().WhereEq("topic_id", fresh.ID).Exists(ctx)
		if err != nil {
			return err
		}
		if used {
			return input.Invalid("topic", "Move the assignments of this topic to another topic before deleting it.")
		}

		if err := model.Delete(ctx, &fresh); err != nil {
			return err
		}

		_, err = db.Table("topics").
			WhereEq("course_id", fresh.CourseID).
			WhereGt("position", fresh.Position).
			Decrement(ctx, "position", 1)

		return err
	})
}
