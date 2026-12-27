package models

import (
	"encoding/json"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

// Attachable — модель, до якої чіпляються файли: *Problem і *Puzzle (рисунки) чи
// *Answer (фото).
type Attachable interface{ attachable() }

func (*Problem) attachable() {}
func (*Answer) attachable()  {}
func (*Puzzle) attachable()  {}
func (*Message) attachable() {}

// Колекції вкладень, як у medialibrary PHP-версії.
const (
	CollectionFigures = "figures"
	CollectionPhotos  = "photos"
)

// Problem — задача з банку викладача. AnswerSpec містить правильну відповідь,
// тому в props учня ніколи не потрапляє.
type Problem struct {
	model.Model

	ID            int64                    `json:"id"`
	OwnerID       int64                    `json:"owner_id"`
	Title         *string                  `json:"title"`
	Subject       Subject                  `json:"subject"`
	Statement     string                   `json:"statement"`
	Solution      *string                  `json:"-"`
	AnswerType    AnswerType               `json:"answer_type"`
	AnswerSpec    db.JSON[json.RawMessage] `json:"-"`
	DefaultPoints int16                    `json:"default_points" db:",default"`
	Difficulty    *int16                   `json:"difficulty"`
	Tags          db.JSON[[]string]        `json:"tags"`
	ArchivedAt    *time.Time               `json:"archived_at"`
	NmtTopicID    *int64                   `json:"-"`
	NmtKey        *string                  `json:"-"`
	CreatedAt     time.Time                `json:"created_at"`
	UpdatedAt     time.Time                `json:"updated_at"`

	Owner   *User        `json:"owner,omitzero" model:"belongs_to,foreign_key=owner_id"`
	Figures []Attachment `json:"figures,omitzero" model:"morph_many,name=attachable"`
}

type Assignment struct {
	model.Model

	ID               int64            `json:"id"`
	CourseID         int64            `json:"course_id"`
	TopicID          *int64           `json:"topic_id"`
	Title            string           `json:"title"`
	Instructions     *string          `json:"instructions"`
	Kind             AssignmentKind   `json:"kind"`
	Status           AssignmentStatus `json:"status"`
	PublishedAt      *time.Time       `json:"published_at"`
	ClosedAt         *time.Time       `json:"closed_at"`
	DueAt            *time.Time       `json:"due_at"`
	AllowLate        bool             `json:"allow_late"`
	AttemptsLimit    int16            `json:"attempts_limit" db:",default"`
	ShowAnswersAfter ShowAnswersAfter `json:"show_answers_after"`
	CreatedBy        *int64           `json:"created_by"`
	CreatedAt        time.Time        `json:"created_at"`
	UpdatedAt        time.Time        `json:"updated_at"`

	Course      *Course             `json:"course,omitzero" model:"belongs_to"`
	Topic       *Topic              `json:"topic,omitzero" model:"belongs_to"`
	Author      *User               `json:"author,omitzero" model:"belongs_to,foreign_key=created_by"`
	Items       []AssignmentProblem `json:"items,omitzero" model:"has_many"`
	Targets     []AssignmentTarget  `json:"targets,omitzero" model:"has_many"`
	Submissions []Submission        `json:"submissions,omitzero" model:"has_many"`
}

// AssignmentProblem — задача в завданні: порядок і бали.
type AssignmentProblem struct {
	model.Model

	ID           int64 `json:"id"`
	AssignmentID int64 `json:"assignment_id"`
	ProblemID    int64 `json:"problem_id"`
	Position     int16 `json:"position"`
	Points       int16 `json:"points"`

	Assignment *Assignment `json:"assignment,omitzero" model:"belongs_to"`
	Problem    *Problem    `json:"problem,omitzero" model:"belongs_to"`
}

type AssignmentTarget struct {
	model.Model

	ID           int64                `json:"id"`
	AssignmentID int64                `json:"assignment_id"`
	TargetType   AssignmentTargetType `json:"target_type"`
	TargetID     int64                `json:"target_id"`

	Assignment *Assignment `json:"assignment,omitzero" model:"belongs_to"`
}

type Submission struct {
	model.Model

	ID                 int64            `json:"id"`
	AssignmentID       int64            `json:"assignment_id"`
	StudentID          int64            `json:"student_id"`
	Status             SubmissionStatus `json:"status"`
	Attempt            int16            `json:"attempt" db:",default"`
	SubmittedAt        *time.Time       `json:"submitted_at"`
	IsLate             bool             `json:"is_late"`
	GradedAt           *time.Time       `json:"graded_at"`
	GradedBy           *int64           `json:"graded_by"`
	Score              *numeric.Decimal `json:"score"`
	MaxScore           *numeric.Decimal `json:"max_score"`
	Percent            *numeric.Decimal `json:"percent"`
	Grade12            *int16           `json:"grade_12" db:"grade_12"`
	DeadlineRemindedAt *time.Time       `json:"-"`
	// Спільна черга відкритих курсів (G17): хто взяв роботу й чи пішла вона на ручну
	// перевірку (FreeReview* нижче; nil — звичайний курс або без ручних задач).
	ClaimedBy  *int64     `json:"-"`
	ClaimedAt  *time.Time `json:"-"`
	FreeReview *string    `json:"-"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	Assignment *Assignment `json:"assignment,omitzero" model:"belongs_to"`
	Student    *User       `json:"student,omitzero" model:"belongs_to,foreign_key=student_id"`
	Answers    []Answer    `json:"answers,omitzero" model:"has_many"`
	Comments   []Comment   `json:"comments,omitzero" model:"has_many"`
}

type Answer struct {
	model.Model

	ID            int64                     `json:"id"`
	SubmissionID  int64                     `json:"submission_id"`
	ProblemID     int64                     `json:"problem_id"`
	Value         *db.JSON[json.RawMessage] `json:"value"`
	AutoResult    *AnswerResult             `json:"auto_result"`
	AutoPoints    *numeric.Decimal          `json:"auto_points"`
	TeacherPoints *numeric.Decimal          `json:"teacher_points"`
	TeacherNote   *string                   `json:"teacher_note"`
	CreatedAt     time.Time                 `json:"created_at"`
	UpdatedAt     time.Time                 `json:"updated_at"`

	Submission *Submission  `json:"submission,omitzero" model:"belongs_to"`
	Problem    *Problem     `json:"problem,omitzero" model:"belongs_to"`
	Photos     []Attachment `json:"photos,omitzero" model:"morph_many,name=attachable"`
}

// Comment — коментар до здачі або до однієї задачі в ній. Лише created_at.
type Comment struct {
	model.Model

	ID           int64      `json:"id"`
	SubmissionID int64      `json:"submission_id"`
	ProblemID    *int64     `json:"problem_id"`
	AuthorID     *int64     `json:"author_id"`
	Body         string     `json:"body"`
	CreatedAt    *time.Time `json:"created_at"`

	Submission *Submission `json:"submission,omitzero" model:"belongs_to"`
	Author     *User       `json:"author,omitzero" model:"belongs_to,foreign_key=author_id"`
}

// Attachment — файл у сховищі media (заміна medialibrary).
type Attachment struct {
	model.Model

	ID             int64     `json:"id"`
	AttachableType string    `json:"-"`
	AttachableID   int64     `json:"-"`
	Collection     string    `json:"collection"`
	Disk           string    `json:"-"`
	Path           string    `json:"-"`
	OriginalName   string    `json:"original_name"`
	MimeType       string    `json:"mime_type"`
	Size           int64     `json:"size"`
	Position       int32     `json:"position" db:",default"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`

	Attachable Attachable `json:"-" model:"morph_to"`
}

// Значення submissions.free_review.
const (
	// FreeReviewCounted — здача пішла на ручну перевірку й зарахована в місячний ліміт.
	FreeReviewCounted = "counted"
	// FreeReviewSkippedLimit — ліміт ручних перевірок цього місяця вичерпано.
	FreeReviewSkippedLimit = "skipped_limit"
	// FreeReviewSkippedLate — здано після дедлайну: графік — умова безкоштовного навчання.
	FreeReviewSkippedLate = "skipped_late"
)

// ManualReviewSkipped — задачі ручної перевірки в цій здачі ніхто не перевірятиме.
func (s *Submission) ManualReviewSkipped() bool {
	return s.FreeReview != nil && (*s.FreeReview == FreeReviewSkippedLimit || *s.FreeReview == FreeReviewSkippedLate)
}
