package models

import (
	"time"

	"go.laravel.com/model"
)

// Role — глобальна роль (admin, teacher, student, parent). Назви й права задає
// сидер access.Seed, адмінка лише показує їх.
type Role struct {
	model.Model

	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Permissions []Permission `json:"permissions,omitzero" model:"belongs_to_many,table=role_permissions"`
}

type Permission struct {
	model.Model

	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
