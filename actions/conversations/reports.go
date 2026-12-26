package conversations

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

// contextSize — скільки повідомлень до й після показати адміністратору зі скаргою.
const contextSize = 3

// ReportedMessage — рядок розмови навколо скарги. Текст прибраного повідомлення тут
// видно: автор міг прибрати його саме після скарги.
type ReportedMessage struct {
	ID        int64      `json:"id" db:"id"`
	Author    *string    `json:"author" db:"author"`
	Body      string     `json:"body" db:"body"`
	RemovedAt *time.Time `json:"removed_at" db:"removed_at"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
	// Reported — саме на це повідомлення скаржаться.
	Reported bool `json:"reported" db:"-"`
}

// ReportItem — скарга для адмінки: хто, на кого, у якому курсі й шматок розмови.
type ReportItem struct {
	ID          int64      `json:"id" db:"id"`
	MessageID   int64      `json:"message_id" db:"message_id"`
	Reason      *string    `json:"reason" db:"reason"`
	Reporter    string     `json:"reporter" db:"reporter"`
	AuthorID    *int64     `json:"author_id" db:"author_id"`
	Author      *string    `json:"author" db:"author"`
	CourseTitle string     `json:"course_title" db:"course_title"`
	Student     string     `json:"student" db:"student"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	ResolvedAt  *time.Time `json:"resolved_at" db:"resolved_at"`

	ConversationID int64             `json:"-" db:"conversation_id"`
	Context        []ReportedMessage `json:"context" db:"-"`
}

// PendingReportsCount — нерозглянуті скарги (лічильник у меню адмінки).
func PendingReportsCount(ctx context.Context) (int, error) {
	return db.Table("message_reports").WhereNull("resolved_at").Count(ctx)
}

// Reports — скарги: спершу нерозглянуті, найновіші зверху; pendingOnly — лише вони.
// Адміністратор бачить розмову тільки тут і тільки навколо оскарженого повідомлення.
func Reports(ctx context.Context, pendingOnly bool) ([]ReportItem, error) {
	query := `select mr.id, mr.message_id, mr.reason, ru.name as reporter,
			m.author_id, au.name as author, co.title as course_title, su.name as student,
			mr.created_at, mr.resolved_at, m.conversation_id
		from message_reports mr
		join messages m on m.id = mr.message_id
		join conversations c on c.id = m.conversation_id
		join courses co on co.id = c.course_id
		join users su on su.id = c.student_id
		join users ru on ru.id = mr.reporter_id
		left join users au on au.id = m.author_id`
	if pendingOnly {
		query += ` where mr.resolved_at is null`
	}
	query += ` order by (mr.resolved_at is not null), mr.created_at desc, mr.id desc limit 100`

	items, err := db.Select[ReportItem](ctx, query)
	if err != nil {
		return nil, err
	}

	for i := range items {
		item := &items[i]
		before, err := db.Select[ReportedMessage](ctx,
			`select m.id, u.name as author, m.body, m.removed_at, m.created_at
			 from messages m left join users u on u.id = m.author_id
			 where m.conversation_id = ? and m.id <= ? order by m.id desc limit ?`,
			item.ConversationID, item.MessageID, contextSize+1)
		if err != nil {
			return nil, err
		}
		after, err := db.Select[ReportedMessage](ctx,
			`select m.id, u.name as author, m.body, m.removed_at, m.created_at
			 from messages m left join users u on u.id = m.author_id
			 where m.conversation_id = ? and m.id > ? order by m.id limit ?`,
			item.ConversationID, item.MessageID, contextSize)
		if err != nil {
			return nil, err
		}

		item.Context = make([]ReportedMessage, 0, len(before)+len(after))
		for j := len(before) - 1; j >= 0; j-- {
			before[j].Reported = before[j].ID == item.MessageID
			item.Context = append(item.Context, before[j])
		}
		item.Context = append(item.Context, after...)
	}

	return items, nil
}

// ResolveReport — скаргу розглянуто. Повторний виклик нічого не міняє; false — такої
// скарги немає.
func ResolveReport(ctx context.Context, id, adminID int64) (bool, error) {
	exists, err := db.Table("message_reports").WhereEq("id", id).Exists(ctx)
	if err != nil || !exists {
		return false, err
	}
	_, err = db.Table("message_reports").WhereEq("id", id).WhereNull("resolved_at").
		Update(ctx, db.Values{"resolved_at": date.Now(ctx), "resolved_by": adminID})

	return true, err
}
