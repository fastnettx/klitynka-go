package nmt

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/input"
	"app/models"
)

// TopicRow — тема в адмінці: скільки задач нею позначено й скільки є тестів за нею.
type TopicRow struct {
	ID       int64             `json:"id"`
	Name     string            `json:"name"`
	Section  models.NmtSection `json:"section"`
	Position int16             `json:"position"`
	Problems int               `json:"problems"`
	Tests    int               `json:"tests"`
}

// Topics — усі теми: алгебра, потім геометрія, за позицією.
func Topics(ctx context.Context) ([]TopicRow, error) {
	rows, err := db.Select[TopicRow](ctx, `select t.id, t.name, t.section, t.position,
		(select count(*) from problems p where p.nmt_topic_id = t.id)::int as problems,
		(select count(*) from nmt_tests n where n.nmt_topic_id = t.id)::int as tests
		from nmt_topics t order by t.section, t.position, t.id`)
	if rows == nil {
		rows = []TopicRow{}
	}

	return rows, err
}

// TopicFields — поля теми з форми.
type TopicFields struct {
	Name     string
	Section  models.NmtSection
	Position int16
}

const topicTaken = "There is already a topic with this name."

// CreateTopic — нова тема.
func CreateTopic(ctx context.Context, fields TopicFields) error {
	topic := models.NmtTopic{Name: strings.TrimSpace(fields.Name), Section: fields.Section, Position: fields.Position}

	return topicError(db.Transaction(ctx, func(ctx context.Context) error { return model.Create(ctx, &topic) }))
}

// UpdateTopic міняє назву, розділ і місце в списку.
func UpdateTopic(ctx context.Context, topic *models.NmtTopic, fields TopicFields) error {
	return topicError(db.Transaction(ctx, func(ctx context.Context) error {
		return model.Update(ctx, topic, db.Values{
			"name": strings.TrimSpace(fields.Name), "section": fields.Section, "position": fields.Position,
		})
	}))
}

func topicError(err error) error {
	if db.IsUniqueViolation(err) {
		return input.Invalid("name", topicTaken)
	}

	return err
}

// DeleteTopic — лише тему без тестів; задачі лишаються, але вже без теми.
func DeleteTopic(ctx context.Context, topic *models.NmtTopic) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		used, err := db.Table("nmt_tests").WhereEq("nmt_topic_id", topic.ID).Exists(ctx)
		if err != nil {
			return err
		}
		if used {
			return input.Invalid("topic", "There are tests on this topic. Delete them first.")
		}

		return model.Delete(ctx, topic)
	})
}
