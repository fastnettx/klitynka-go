package models

import (
	"time"
	"uuid"

	"go.laravel.com/model"
)

// Notification — рядок дзвіночка, який пише канал channels.InApp.
type Notification struct {
	model.Model

	ID             uuid.UUID  `json:"id"`
	Type           string     `json:"type"`
	NotifiableType string     `json:"-"`
	NotifiableID   int64      `json:"-"`
	Data           string     `json:"data"`
	ReadAt         *time.Time `json:"read_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

// ParentLink — звʼязок батьків з учнем. Поки батьки не ввели код, ParentID порожній.
type ParentLink struct {
	model.Model

	ID          int64      `json:"id"`
	ParentID    *int64     `json:"parent_id"`
	StudentID   int64      `json:"student_id"`
	Code        *string    `json:"-"`
	ExpiresAt   *time.Time `json:"expires_at"`
	ConfirmedAt *time.Time `json:"confirmed_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	Parent  *User `json:"parent,omitzero" model:"belongs_to,foreign_key=parent_id"`
	Student *User `json:"student,omitzero" model:"belongs_to,foreign_key=student_id"`
}

// LessonRequest — заявка на урок з лендінгу.
type LessonRequest struct {
	model.Model

	ID         int64               `json:"id"`
	Name       string              `json:"name"`
	Contact    string              `json:"contact"`
	Subject    *Subject            `json:"subject"`
	GradeLevel *int16              `json:"grade_level"`
	Comment    *string             `json:"comment"`
	Status     LessonRequestStatus `json:"status" db:",default"`
	CreatedAt  time.Time           `json:"created_at"`
	UpdatedAt  time.Time           `json:"updated_at"`
}
