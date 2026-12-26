package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/channels"
)

type User struct {
	model.Model

	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	// Немає в тих, хто зареєструвався лише через Google.
	Password      *string `json:"-"`
	RememberToken *string `json:"-"`
	// За замовчуванням true. Заблокувати можна лише оновленням: нуль bool
	// при створенні означає «взяти значення бази».
	IsActive           bool                      `json:"is_active" db:",default"`
	AvatarURL          *string                   `json:"avatar_url"`
	Locale             string                    `json:"locale" db:",default"`
	OnboardedAt        *time.Time                `json:"onboarded_at"`
	EmailNotifications *db.JSON[map[string]bool] `json:"-"`
	ParentDigestSentAt *time.Time                `json:"-"`
	// ReviewsOpenCourses — викладач бере роботи відкритих курсів зі спільної черги (G17).
	ReviewsOpenCourses bool      `json:"-"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`

	Roles               []Role               `json:"roles,omitzero" model:"belongs_to_many,table=user_roles"`
	SocialAccounts      []SocialAccount      `json:"social_accounts,omitzero" model:"has_many"`
	TeacherApplications []TeacherApplication `json:"teacher_applications,omitzero" model:"has_many"`
	TaughtCourses       []Course             `json:"taught_courses,omitzero" model:"has_many,foreign_key=teacher_id"`
	Problems            []Problem            `json:"problems,omitzero" model:"has_many,foreign_key=owner_id"`
	Enrollments         []Enrollment         `json:"enrollments,omitzero" model:"has_many"`
	Courses             []Course             `json:"courses,omitzero" model:"belongs_to_many,table=enrollments"`
}

var (
	_ auth.Authenticatable = User{}
	_ auth.MustVerifyEmail = User{}
)

func (u User) HasVerifiedEmail() bool {
	return u.EmailVerifiedAt != nil
}

func (u User) EmailForVerification() string {
	return u.Email
}

// MailAddress — куди йдуть листи: підтвердження, скидання пароля, сповіщення.
func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	if u.Password == nil {
		return ""
	}

	return *u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

// InAppRoute — сповіщення в застосунку; тип "user", як morph map у PHP-версії.
func (u User) InAppRoute() channels.InAppRoute {
	return channels.InAppRoute{Type: "user", ID: u.ID}
}
