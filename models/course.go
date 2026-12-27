package models

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

type TeacherApplication struct {
	model.Model

	ID               int64                    `json:"id"`
	UserID           int64                    `json:"user_id"`
	Subjects         db.JSON[[]Subject]       `json:"subjects"`
	Experience       string                   `json:"experience"`
	Contact          *string                  `json:"contact"`
	Education        *string                  `json:"education"`
	ProfileURL       *string                  `json:"profile_url"`
	WantsOpenReviews bool                     `json:"wants_open_reviews"`
	Status           TeacherApplicationStatus `json:"status" db:",default"`
	ReviewedBy       *int64                   `json:"reviewed_by"`
	ReviewedAt       *time.Time               `json:"reviewed_at"`
	RejectReason     *string                  `json:"reject_reason"`
	CreatedAt        time.Time                `json:"created_at"`
	UpdatedAt        time.Time                `json:"updated_at"`

	User     *User `json:"user,omitzero" model:"belongs_to"`
	Reviewer *User `json:"reviewer,omitzero" model:"belongs_to,foreign_key=reviewed_by"`
}

// GradeThreshold — найменший відсоток, з якого ставиться оцінка.
type GradeThreshold struct {
	Grade int `json:"grade"`
	Min   int `json:"min"`
}

// GradingScale без власника з найменшим id — системна.
type GradingScale struct {
	model.Model

	ID         int64                     `json:"id"`
	Name       string                    `json:"name"`
	Thresholds db.JSON[[]GradeThreshold] `json:"thresholds"`
	OwnerID    *int64                    `json:"owner_id"`
	CreatedAt  time.Time                 `json:"created_at"`
	UpdatedAt  time.Time                 `json:"updated_at"`
}

type Course struct {
	model.Model

	ID             int64        `json:"id"`
	Title          string       `json:"title"`
	Description    *string      `json:"description"`
	TeacherID      int64        `json:"teacher_id"`
	Status         CourseStatus `json:"status" db:",default"`
	Subject        Subject      `json:"subject" db:",default"`
	GradeLevel     *int16       `json:"grade_level"`
	Color          *string      `json:"color"`
	GradingScaleID *int64       `json:"grading_scale_id"`
	// IsOpen — відкритий курс (G17): учень вступає сам, роботи йдуть у спільну чергу.
	IsOpen    bool      `json:"is_open"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Teacher      *User          `json:"teacher,omitzero" model:"belongs_to,foreign_key=teacher_id"`
	GradingScale *GradingScale  `json:"grading_scale,omitzero" model:"belongs_to"`
	Enrollments  []Enrollment   `json:"enrollments,omitzero" model:"has_many"`
	Members      []User         `json:"members,omitzero" model:"belongs_to_many,table=enrollments"`
	StudyGroups  []StudyGroup   `json:"study_groups,omitzero" model:"has_many"`
	Invites      []CourseInvite `json:"invites,omitzero" model:"has_many"`
	Topics       []Topic        `json:"topics,omitzero" model:"has_many"`
	Assignments  []Assignment   `json:"assignments,omitzero" model:"has_many"`

	// Лічильники для плиток і шапки курсу: учні (role=student), неархівні групи, теми.
	EnrollmentsCount *int `json:"-" model:"count"`
	StudyGroupsCount *int `json:"-" model:"count"`
	TopicsCount      *int `json:"-" model:"count"`
}

type StudyGroup struct {
	model.Model

	ID         int64      `json:"id"`
	CourseID   int64      `json:"course_id"`
	Name       string     `json:"name"`
	Color      GroupColor `json:"color"`
	InviteCode string     `json:"-"`
	IsArchived bool       `json:"is_archived"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	Course      *Course      `json:"course,omitzero" model:"belongs_to"`
	Enrollments []Enrollment `json:"enrollments,omitzero" model:"has_many"`

	EnrollmentsCount *int `json:"-" model:"count"`
}

type Enrollment struct {
	model.Model

	ID           int64          `json:"id"`
	CourseID     int64          `json:"course_id"`
	UserID       int64          `json:"user_id"`
	Role         EnrollmentRole `json:"role" db:",default"`
	JoinedAt     time.Time      `json:"joined_at"`
	StudyGroupID *int64         `json:"study_group_id"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`

	Course          *Course       `json:"course,omitzero" model:"belongs_to"`
	User            *User         `json:"user,omitzero" model:"belongs_to"`
	StudyGroup      *StudyGroup   `json:"study_group,omitzero" model:"belongs_to"`
	AssistantGroups []StudyGroup  `json:"assistant_groups,omitzero" model:"belongs_to_many,table=assistant_groups"`
	Notes           []StudentNote `json:"notes,omitzero" model:"has_many"`
}

type Topic struct {
	model.Model

	ID          int64     `json:"id"`
	CourseID    int64     `json:"course_id"`
	Title       string    `json:"title"`
	Position    int32     `json:"position"`
	Description *string   `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Course      *Course      `json:"course,omitzero" model:"belongs_to"`
	Assignments []Assignment `json:"assignments,omitzero" model:"has_many"`
}

type CourseInvite struct {
	model.Model

	ID        int64      `json:"id"`
	CourseID  int64      `json:"course_id"`
	Code      string     `json:"code"`
	Email     *string    `json:"email"`
	CreatedBy *int64     `json:"created_by"`
	ExpiresAt time.Time  `json:"expires_at"`
	UsedAt    *time.Time `json:"used_at"`
	UsedBy    *int64     `json:"used_by"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`

	Course     *Course `json:"course,omitzero" model:"belongs_to"`
	UsedByUser *User   `json:"used_by_user,omitzero" model:"belongs_to,foreign_key=used_by"`
}

// StudentNote — нотатка викладача про учня в курсі; учень її не бачить.
type StudentNote struct {
	model.Model

	ID           int64     `json:"id"`
	EnrollmentID int64     `json:"enrollment_id"`
	AuthorID     *int64    `json:"author_id"`
	Body         string    `json:"body"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	Enrollment *Enrollment `json:"enrollment,omitzero" model:"belongs_to"`
	Author     *User       `json:"author,omitzero" model:"belongs_to,foreign_key=author_id"`
}
