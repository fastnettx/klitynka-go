package submissions

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/input"
	"app/models"
)

// MaxCommentLength — Comment::MAX_LENGTH.
const MaxCommentLength = 2000

// CommentProps — CommentResource: коментар до здачі (problem_id = null) чи до задачі
// в ній. Коментарі не редагуються — це журнал розмови.
type CommentProps struct {
	ID           int64 `json:"id"`
	SubmissionID int64 `json:"submission_id"`
	// Attempt — спроба, до якої написано коментар.
	Attempt   int16    `json:"attempt"`
	ProblemID *int64   `json:"problem_id"`
	Body      string   `json:"body"`
	Author    *UserRef `json:"author"`
	// IsStaff — написав викладач чи асистент, а не сам учень.
	IsStaff   bool       `json:"is_staff"`
	CreatedAt *time.Time `json:"created_at"`
}

// Thread — CommentService::threadFor. Розмова про завдання йде через усі спроби:
// учень, що виправляє повернену роботу, бачить коментарі до попередньої й
// відповідає на них. Від найстаршого.
func Thread(ctx context.Context, submission *models.Submission) ([]CommentProps, error) {
	comments, err := model.Query[models.Comment]().
		With("author", "submission").
		WhereIn("submission_id", db.Table("submissions").Select("id").
			WhereEq("assignment_id", submission.AssignmentID).
			WhereEq("student_id", submission.StudentID)).
		OrderBy("created_at").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	thread := make([]CommentProps, len(comments))
	for i := range comments {
		thread[i] = commentProps(&comments[i], comments[i].Submission)
	}

	return thread, nil
}

// CreateComment — CreateCommentService: коментар до здачі чи до задачі в ній. Задача
// має бути в цьому завданні — інакше підстановкою id можна було б причепити
// коментар до чужої задачі. Не в архівному курсі й не до роботи учня, що вибув.
func CreateComment(ctx context.Context, submissionID int64, author *models.User, body string, problemID *int64) (CommentProps, error) {
	var props CommentProps
	err := db.Transaction(ctx, func(ctx context.Context) error {
		submission, err := model.Query[models.Submission]().
			With("assignment.course").
			WhereEq("id", submissionID).
			First(ctx)
		if err != nil {
			return err
		}

		if submission.Assignment.Course.Status != models.CourseActive {
			return input.Invalid("submission", commentsClosed)
		}
		// Вибулий учень розмови вже не побачить.
		left, err := studentLeft(ctx, &submission)
		if err != nil {
			return err
		}
		if left {
			return input.Invalid("submission", studentLeftCourse)
		}
		if problemID != nil {
			inAssignment, err := db.Table("assignment_problems").
				WhereEq("assignment_id", submission.AssignmentID).
				WhereEq("problem_id", *problemID).
				Exists(ctx)
			if err != nil {
				return err
			}
			if !inAssignment {
				return input.Invalid("problem_id", problemNotInAssignment)
			}
		}

		comment := models.Comment{SubmissionID: submission.ID, ProblemID: problemID, AuthorID: &author.ID, Body: body}
		if err := model.Create(ctx, &comment); err != nil {
			return err
		}
		comment.Author = author
		props = commentProps(&comment, &submission)

		commentID, authorID := comment.ID, author.ID
		return db.AfterCommit(ctx, func(ctx context.Context) error {
			notifyComment(ctx, commentID, authorID)
			return nil
		})
	})

	return props, err
}

// notifyComment — місце сповіщення «Новий коментар» (CommentAddedNotification). Кому —
// ResolveCommentRecipientsService: коментар учня — викладачу курсу й асистентам, що
// бачать групу учня; коментар персоналу — учневі; автор собі не пише. Після коміту.
//
// TODO(G7): одержувачі, дзвіночок і лист — разом із рештою сповіщень класу.
var notifyComment = func(ctx context.Context, commentID, authorID int64) {}

func commentProps(comment *models.Comment, submission *models.Submission) CommentProps {
	props := CommentProps{
		ID:           comment.ID,
		SubmissionID: comment.SubmissionID,
		Attempt:      submission.Attempt,
		ProblemID:    comment.ProblemID,
		Body:         comment.Body,
		// Видалений автор (author_id = null) — теж «не учень», як `(int) null` у PHP.
		IsStaff:   comment.AuthorID == nil || *comment.AuthorID != submission.StudentID,
		CreatedAt: comment.CreatedAt,
	}
	if comment.Author != nil {
		props.Author = &UserRef{ID: comment.Author.ID, Name: comment.Author.Name}
	}

	return props
}
