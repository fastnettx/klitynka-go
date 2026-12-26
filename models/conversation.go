package models

import (
	"time"

	"go.laravel.com/model"
)

// CollectionMessagePhotos — фото в повідомленні.
const CollectionMessagePhotos = "message_photos"

// Conversation — розмова учня з викладачами курсу: одна на пару «курс + учень» (G16).
// З боку курсу її ведуть викладач і асистенти, що бачать групу учня.
type Conversation struct {
	model.Model

	ID            int64      `json:"id"`
	CourseID      int64      `json:"course_id"`
	StudentID     int64      `json:"student_id"`
	LastMessageID int64      `json:"-" db:",default"`
	LastMessageAt *time.Time `json:"last_message_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`

	Course  *Course `json:"course,omitzero" model:"belongs_to"`
	Student *User   `json:"student,omitzero" model:"belongs_to,foreign_key=student_id"`
}

// Message — повідомлення в розмові. Не редагується; автор може прибрати своє.
type Message struct {
	model.Model

	ID             int64      `json:"id"`
	ConversationID int64      `json:"conversation_id"`
	AuthorID       *int64     `json:"author_id"`
	Body           string     `json:"body"`
	RemovedAt      *time.Time `json:"removed_at"`
	CreatedAt      time.Time  `json:"created_at"`

	Conversation *Conversation `json:"conversation,omitzero" model:"belongs_to"`
	Author       *User         `json:"author,omitzero" model:"belongs_to,foreign_key=author_id"`
}

// ConversationRead — до якого повідомлення учасник дочитав розмову.
type ConversationRead struct {
	model.Model

	ID                int64     `json:"id"`
	ConversationID    int64     `json:"conversation_id"`
	UserID            int64     `json:"user_id"`
	LastReadMessageID int64     `json:"last_read_message_id" db:",default"`
	NotifiedMessageID int64     `json:"notified_message_id" db:",default"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// MessageReport — скарга на повідомлення; розглядає адміністратор.
type MessageReport struct {
	model.Model

	ID         int64      `json:"id"`
	MessageID  int64      `json:"message_id"`
	ReporterID int64      `json:"reporter_id"`
	Reason     *string    `json:"reason"`
	ResolvedAt *time.Time `json:"resolved_at"`
	ResolvedBy *int64     `json:"resolved_by"`
	CreatedAt  time.Time  `json:"created_at"`

	Message  *Message `json:"message,omitzero" model:"belongs_to"`
	Reporter *User    `json:"reporter,omitzero" model:"belongs_to,foreign_key=reporter_id"`
}
