package models

import (
	"time"

	"go.laravel.com/auth/social"
	"go.laravel.com/model"
)

type SocialAccount struct {
	model.Model

	ID         int64           `json:"id"`
	UserID     int64           `json:"user_id"`
	Provider   social.Provider `json:"provider"`
	ProviderID string          `json:"-"`
	Email      *string         `json:"email"`
	AvatarURL  *string         `json:"-"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}
