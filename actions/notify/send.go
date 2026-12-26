// Package notify — сповіщення про події навчання: дзвіночок і листи, нагадування про
// дедлайн, тижневий лист батькам і сторінка сповіщень. Порт App\Notifications\* і
// App\Services\Notification\* PHP-версії.
//
// Дії, що сповіщають (видача, оцінка, повернення, коментар, привʼязка батьків),
// викликають функції цього пакета з db.AfterCommit: відкочена дія нічого не сповіщає.
// Функції нічого не повертають: збій дзвіночка чи черги листів не повинен ні відкотити
// збережену дію, ні перетворити її на 500, — він лише потрапляє в лог
// (SendClassroomNotificationService).
//
// Пакет не імпортує actions/assignments і actions/submissions — ті імпортують його.
package notify

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/notification"
	"go.laravel.com/numeric"

	"app/access"
	"app/actions/openreviews"
	"app/mails"
	"app/models"
	"app/notifications"
	"app/policies"
)

const (
	audienceStudent = "student"
	audienceStaff   = "staff"

	// excerptLength — скільки символів коментаря показує дзвіночок.
	excerptLength = 140
)

// WantsEmail — чи слати лист про подію (User::wantsEmailFor). Зберігаються лише
// вимкнені події: нова подія чи новий користувач отримують листи, доки їх не вимкнуть.
// Неактивному акаунту й непідтвердженій пошті листів немає.
func WantsEmail(user *models.User, event models.NotificationEvent) bool {
	if !user.IsActive || user.EmailVerifiedAt == nil {
		return false
	}
	if user.EmailNotifications != nil {
		if on, ok := user.EmailNotifications.V[string(event)]; ok {
			return on
		}
	}

	return true
}

// deliver — запис у дзвіночку одразу, лист — через чергу, якщо користувач його не
// вимкнув. Знімок даних береться на момент події: оцінка, виправлена за хвилину, не
// затре першу. Повертає, чи записався дзвіночок.
func deliver(ctx context.Context, user *models.User, event models.NotificationEvent, data map[string]any, letter mail.Mailable) bool {
	if err := notification.Send(ctx, notifications.Bell{Event: event, Data: data}, user); err != nil {
		laravel.Report(ctx, fmt.Errorf("notify: %s for user %d: %w", event, user.ID, err))

		return false
	}
	if letter != nil && WantsEmail(user, event) {
		if err := mail.To(user).Queue(ctx, letter); err != nil {
			laravel.Report(ctx, fmt.Errorf("notify: queueing %s mail for user %d: %w", event, user.ID, err))
		}
	}

	return true
}

func report(ctx context.Context, what string, err error) {
	laravel.Report(ctx, fmt.Errorf("notify: %s: %w", what, err))
}

// link — адреса сторінки застосунку для кнопки листа.
func link(ctx context.Context, path string) string {
	return strings.TrimRight(config.From(ctx).App.URL, "/") + path
}

// isoTime — як toIso8601String у PHP: «2026-12-20T18:00:00+00:00».
func isoTime(t time.Time) string {
	return t.UTC().Format("2006-01-02T15:04:05-07:00")
}

// assignmentContext — спільні поля дзвіночка: курс і завдання на момент події.
// Завдання має бути з Course.
func assignmentContext(assignment *models.Assignment) map[string]any {
	var due any
	if assignment.DueAt != nil {
		due = isoTime(*assignment.DueAt)
	}

	return map[string]any{
		"course": map[string]any{"id": assignment.CourseID, "title": assignment.Course.Title},
		"assignment": map[string]any{
			"id":     assignment.ID,
			"title":  assignment.Title,
			"due_at": due,
		},
	}
}

func decimal(value *numeric.Decimal) any {
	if value == nil {
		return nil
	}

	return value.Float64()
}

func usersByID(ctx context.Context, ids []int64) ([]models.User, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	return model.Query[models.User]().WhereIn("id", ids).OrderBy("id").Get(ctx)
}

// Issued — AssignmentIssuedNotification: учням, яким щойно видали завдання (при
// публікації, додаванні отримувачів і вступі в курс чи групу з відкритими завданнями).
func Issued(ctx context.Context, assignmentID int64, studentIDs []int64) {
	assignment, err := model.Query[models.Assignment]().With("course").WhereEq("id", assignmentID).First(ctx)
	if db.IsNotFound(err) {
		return
	}
	if err != nil {
		report(ctx, "loading issued assignment", err)
		return
	}
	students, err := usersByID(ctx, studentIDs)
	if err != nil {
		report(ctx, "loading students of issued assignment", err)
		return
	}

	for i := range students {
		student := &students[i]
		submissionID, err := latestSubmissionID(ctx, assignment.ID, student.ID)
		if err != nil {
			report(ctx, "finding issued submission", err)
			continue
		}

		data := assignmentContext(&assignment)
		data["submission_id"] = submissionID
		data["audience"] = audienceStudent

		path := "/submissions/"
		if submissionID != nil {
			path += fmt.Sprint(*submissionID)
		}

		deliver(ctx, student, models.EventAssignmentIssued, data, mails.AssignmentIssued{
			Course:     assignment.Course.Title,
			Assignment: assignment.Title,
			DueAt:      assignment.DueAt,
			URL:        link(ctx, path),
		})
	}
}

// latestSubmissionID — остання спроба учня на завдання або nil.
func latestSubmissionID(ctx context.Context, assignmentID, studentID int64) (*int64, error) {
	ids, err := db.Table("submissions").
		WhereEq("assignment_id", assignmentID).
		WhereEq("student_id", studentID).
		OrderByDesc("attempt").
		Limit(1).
		Pluck[int64](ctx, "id")
	if err != nil || len(ids) == 0 {
		return nil, err
	}

	return &ids[0], nil
}

func loadSubmission(ctx context.Context, id int64) (*models.Submission, error) {
	submission, err := model.Query[models.Submission]().With("assignment.course").WhereEq("id", id).First(ctx)
	if err != nil {
		return nil, err
	}

	return &submission, nil
}

// Graded — SubmissionGradedNotification: учневі, коли викладач оцінив (чи переоцінив)
// роботу. Роботу, яку цілком оцінила автоперевірка при здачі, сюди не передають.
func Graded(ctx context.Context, submissionID int64) {
	submission, err := loadSubmission(ctx, submissionID)
	if db.IsNotFound(err) {
		return
	}
	if err != nil {
		report(ctx, "loading graded submission", err)
		return
	}
	student, err := model.Find[models.User](ctx, submission.StudentID)
	if err != nil {
		report(ctx, "loading graded student", err)
		return
	}

	assignment := submission.Assignment
	data := assignmentContext(assignment)
	data["submission_id"] = submission.ID
	data["grade_12"] = submission.Grade12
	data["percent"] = decimal(submission.Percent)
	data["score"] = decimal(submission.Score)
	data["max_score"] = decimal(submission.MaxScore)
	data["audience"] = audienceStudent

	deliver(ctx, &student, models.EventSubmissionGraded, data, mails.SubmissionGraded{
		Course:     assignment.Course.Title,
		Assignment: assignment.Title,
		Grade:      submission.Grade12,
		URL:        link(ctx, fmt.Sprintf("/submissions/%d", submission.ID)),
	})
}

// Returned — SubmissionReturnedNotification: учневі, коли роботу повернули на
// доопрацювання. Посилання — на нову спробу, над якою він працюватиме.
func Returned(ctx context.Context, returnedID, nextID int64) {
	returned, err := loadSubmission(ctx, returnedID)
	if db.IsNotFound(err) {
		return
	}
	if err != nil {
		report(ctx, "loading returned submission", err)
		return
	}
	next, err := model.Find[models.Submission](ctx, nextID)
	if db.IsNotFound(err) {
		return
	}
	if err != nil {
		report(ctx, "loading next attempt", err)
		return
	}
	student, err := model.Find[models.User](ctx, returned.StudentID)
	if err != nil {
		report(ctx, "loading returned student", err)
		return
	}

	assignment := returned.Assignment
	data := assignmentContext(assignment)
	data["submission_id"] = next.ID
	data["attempt"] = next.Attempt
	data["audience"] = audienceStudent

	deliver(ctx, &student, models.EventSubmissionReturned, data, mails.SubmissionReturned{
		Course:     assignment.Course.Title,
		Assignment: assignment.Title,
		URL:        link(ctx, fmt.Sprintf("/submissions/%d", next.ID)),
	})
}

// Comment — CommentAddedNotification. Кому — ResolveCommentRecipientsService:
// коментар учня — викладачу курсу й асистентам, що бачать групу учня; коментар
// викладача чи асистента — учневі. Автор собі не пише. Учень відкриває свою здачу,
// персонал — екран перевірки.
func Comment(ctx context.Context, commentID, authorID int64) {
	comment, err := model.Query[models.Comment]().
		With("submission.assignment.course").
		With("author").
		WhereEq("id", commentID).
		First(ctx)
	if db.IsNotFound(err) {
		return
	}
	if err != nil {
		report(ctx, "loading comment", err)
		return
	}

	submission := comment.Submission
	recipients, err := commentRecipients(ctx, submission, authorID)
	if err != nil {
		report(ctx, "resolving comment recipients", err)
		return
	}

	authorName := ""
	var author any
	if comment.Author != nil {
		authorName = comment.Author.Name
		author = map[string]any{"id": comment.Author.ID, "name": comment.Author.Name}
	} else {
		author = map[string]any{"id": comment.AuthorID, "name": nil}
	}

	assignment := submission.Assignment
	for i := range recipients {
		recipient := &recipients[i]
		forStudent := recipient.ID == submission.StudentID
		audience, path := audienceStaff, fmt.Sprintf("/review/%d", submission.ID)
		if forStudent {
			audience, path = audienceStudent, fmt.Sprintf("/submissions/%d", submission.ID)
		}

		// Перевіряльник відкритого курсу бачить учня лише на імʼя — і в сповіщенні теж.
		shownAuthor, shownName := author, authorName
		if comment.Author != nil && authorID == submission.StudentID &&
			submission.ClaimedBy != nil && *submission.ClaimedBy == recipient.ID {
			open, err := policies.IsOpenReviewer(ctx, recipient, assignment.CourseID)
			if err != nil {
				report(ctx, "resolving comment recipient", err)
				continue
			}
			if open {
				shownName = openreviews.FirstName(comment.Author.Name)
				shownAuthor = map[string]any{"id": comment.Author.ID, "name": shownName}
			}
		}

		data := assignmentContext(assignment)
		data["submission_id"] = submission.ID
		data["author"] = shownAuthor
		data["excerpt"] = excerpt(comment.Body)
		data["audience"] = audience

		deliver(ctx, recipient, models.EventCommentAdded, data, mails.CommentAdded{
			Course:     assignment.Course.Title,
			Assignment: assignment.Title,
			Author:     shownName,
			ForStudent: forStudent,
			URL:        link(ctx, path),
		})
	}
}

// excerpt — коментар в один рядок, не довший за excerptLength символів.
func excerpt(body string) string {
	flat := strings.Join(strings.Fields(body), " ")
	if utf8.RuneCountInString(flat) <= excerptLength {
		return flat
	}

	return string([]rune(flat)[:excerptLength-1]) + "…"
}

func commentRecipients(ctx context.Context, submission *models.Submission, authorID int64) ([]models.User, error) {
	if authorID != submission.StudentID {
		return usersByID(ctx, []int64{submission.StudentID})
	}

	courseID := submission.Assignment.CourseID
	groups, err := db.Table("enrollments").
		WhereEq("course_id", courseID).
		WhereEq("user_id", submission.StudentID).
		WhereEq("role", models.EnrollmentStudent).
		Pluck[*int64](ctx, "study_group_id")
	if err != nil {
		return nil, err
	}
	var groupID *int64
	if len(groups) > 0 {
		groupID = groups[0]
	}

	// Як CourseViewer.SeesStudentIn: асистент без груп бачить усіх; обмежений групами —
	// лише учнів своїх груп, індивідуальних — ні.
	sees := "not exists (select 1 from assistant_groups where assistant_groups.enrollment_id = enrollments.id)"
	args := []any{courseID, models.EnrollmentTeacher, models.EnrollmentAssistant, submission.StudentID, models.EnrollmentTeacher}
	if groupID != nil {
		sees += " or exists (select 1 from assistant_groups where assistant_groups.enrollment_id = enrollments.id and assistant_groups.study_group_id = ?)"
		args = append(args, *groupID)
	}

	staff, err := model.Query[models.User]().
		WhereRaw(`id in (select enrollments.user_id from enrollments
			where enrollments.course_id = ? and enrollments.role in (?, ?) and enrollments.user_id <> ?
			and (enrollments.role = ? or `+sees+`))`, args...).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	// Відкритий курс (G17): відповідь учня має дійти й до того, хто взяв роботу з черги.
	reviewer, err := openReviewerOf(ctx, submission)
	if err != nil || reviewer == nil {
		return staff, err
	}
	for i := range staff {
		if staff[i].ID == reviewer.ID {
			return staff, nil
		}
	}

	return append(staff, *reviewer), nil
}

// openReviewerOf — перевіряльник відкритого курсу, за яким зараз ця робота (nil — нікого).
func openReviewerOf(ctx context.Context, submission *models.Submission) (*models.User, error) {
	if submission.ClaimedBy == nil || *submission.ClaimedBy == submission.StudentID {
		return nil, nil
	}
	reviewer, err := model.Find[models.User](ctx, *submission.ClaimedBy)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	allowed, err := policies.CanReviewSubmission(ctx, &reviewer, submission)
	if err != nil || !allowed {
		return nil, err
	}

	return &reviewer, nil
}

// ParentLinked — ParentLinkedNotification: учневі, коли за його кодом привʼязався
// акаунт батьків. Імʼя й пошта — щоб учень упізнав своїх; якщо код потрапив до чужої
// людини, він одразу відвʼяже її в профілі. Викликати після коміту привʼязки.
func ParentLinked(ctx context.Context, linkID int64) {
	parentLink, err := model.Query[models.ParentLink]().With("parent").With("student").WhereEq("id", linkID).First(ctx)
	if db.IsNotFound(err) {
		return
	}
	if err != nil {
		report(ctx, "loading parent link", err)
		return
	}
	if parentLink.Parent == nil || parentLink.Student == nil {
		return
	}

	parent := parentLink.Parent
	data := map[string]any{
		"parent": map[string]any{"id": parent.ID, "name": parent.Name, "email": parent.Email},
	}

	deliver(ctx, parentLink.Student, models.EventParentLinked, data, mails.ParentLinked{
		Name:  parent.Name,
		Email: parent.Email,
		URL:   link(ctx, "/profile#parents"),
	})
}

// BonusLessonEarned — учень набрав зірок на безкоштовне заняття (G10): викладачам
// активних курсів, де він учень, і адміністраторам з правом bonus-lessons.manage.
// Викладач відкриває рейтинг курсу (там список занять), адміністратор — адмінку.
// Викликати після коміту розвʼязання.
func BonusLessonEarned(ctx context.Context, bonusID int64) {
	bonus, err := model.Query[models.BonusLesson]().With("user").WhereEq("id", bonusID).First(ctx)
	if db.IsNotFound(err) || (err == nil && bonus.User == nil) {
		return
	}
	if err != nil {
		report(ctx, "loading bonus lesson", err)
		return
	}
	student := bonus.User

	type teaching struct {
		UserID   int64
		CourseID int64
		Title    string
	}
	courses, err := db.Select[teaching](ctx,
		`select t.user_id, c.id as course_id, c.title from enrollments s
		 join courses c on c.id = s.course_id and c.status = ?
		 join enrollments t on t.course_id = c.id and t.role = ?
		 where s.user_id = ? and s.role = ?
		 order by c.id`,
		models.CourseActive, models.EnrollmentTeacher, student.ID, models.EnrollmentStudent)
	if err != nil {
		report(ctx, "finding teachers of bonus lesson student", err)
		return
	}

	// Перший курс кожного викладача: один дзвіночок, навіть якщо учень у двох його курсах.
	notified := map[int64]bool{}
	for _, course := range courses {
		if notified[course.UserID] {
			continue
		}
		notified[course.UserID] = true

		teacher, err := model.Find[models.User](ctx, course.UserID)
		if err != nil {
			report(ctx, "loading teacher of bonus lesson student", err)
			continue
		}
		path := fmt.Sprintf("/courses/%d/leaderboard", course.CourseID)
		deliver(ctx, &teacher, models.EventBonusLessonEarned, bonusLessonData(&bonus, student, audienceStaff, path, &course.Title),
			mails.BonusLessonEarned{Student: student.Name, Stars: int(bonus.StarsThreshold), Course: course.Title, URL: link(ctx, path)})
	}

	admins, err := access.ActiveUsersWith(ctx, access.BonusLessonsManage)
	if err != nil {
		report(ctx, "finding admins for bonus lesson", err)
		return
	}
	for i := range admins {
		if notified[admins[i].ID] {
			continue
		}
		path := "/admin/bonus-lessons"
		deliver(ctx, &admins[i], models.EventBonusLessonEarned, bonusLessonData(&bonus, student, "admin", path, nil),
			mails.BonusLessonEarned{Student: student.Name, Stars: int(bonus.StarsThreshold), URL: link(ctx, path)})
	}
}

func bonusLessonData(bonus *models.BonusLesson, student *models.User, audience, path string, course *string) map[string]any {
	return map[string]any{
		"bonus_lesson_id": bonus.ID,
		"stars":           bonus.StarsThreshold,
		"student":         map[string]any{"id": student.ID, "name": student.Name},
		"course_title":    course,
		"path":            path,
		"audience":        audience,
	}
}
