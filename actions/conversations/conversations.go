// Package conversations — розмова учня з викладачами курсу (G16): одна на пару «курс +
// учень». Пишуть учень і персонал курсу, який його бачить; батьки читають. Хто що
// може — policies.ConversationViewer; тут — списки, тред і записи.
package conversations

import (
	"context"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/openreviews"
	"app/attachments"
	"app/input"
	"app/models"
	"app/policies"
)

const (
	// MaxLength — найдовше повідомлення, як коментар до здачі.
	MaxLength = 2000
	// MaxPhotos — фото в одному повідомленні.
	MaxPhotos = 3
	// RemoveWindow — скільки автор може прибрати своє повідомлення.
	RemoveWindow = 15 * time.Minute
	// ThreadLimit — скільки останніх повідомлень показує сторінка.
	ThreadLimit = 200
	// MaxReasonLength — найдовше пояснення скарги.
	MaxReasonLength = 500

	excerptLength = 90

	closedLeft     = "The student is no longer in the course."
	closedArchived = "The course is archived. Messages are closed."
	emptyMessage   = "Write a message or add a photo."
	removeTooLate  = "A message can be removed within 15 minutes."
)

// visible — умова SQL «користувач ? бачить розмову c як учень або як персонал курсу».
// Персонал — запис у курсі: викладач; асистент без груп; асистент, у чиїй групі учень.
// Має збігатися з policies.LoadConversationViewer (там рішення про одну розмову).
const visibleToStaff = `exists (
	select 1 from (select ?::bigint as uid) who
	where exists (
		select 1 from enrollments e
		where e.course_id = c.course_id and e.user_id = who.uid and (
			e.role = 'teacher' or (e.role = 'assistant' and (
				not exists (select 1 from assistant_groups ag where ag.enrollment_id = e.id)
				or exists (
					select 1 from assistant_groups ag
					join enrollments se on se.study_group_id = ag.study_group_id
					where ag.enrollment_id = e.id and se.course_id = c.course_id
						and se.user_id = c.student_id and se.role = 'student'
				)
			))
		)
	) or exists (
		-- Відкритий курс (G17): той, хто взяв роботу цього учня зі спільної черги й
		-- досі перевіряє відкриті курси (policies.TookWorkOf).
		select 1 from submissions sb
		join assignments sa on sa.id = sb.assignment_id
		join users ru on ru.id = sb.claimed_by
		where sa.course_id = c.course_id and sb.student_id = c.student_id
			and sb.claimed_by = who.uid and ru.reviews_open_courses and ru.is_active
			and ((sb.status = 'submitted' and sb.claimed_at >= now() - interval '48 hours')
				or (sb.status <> 'submitted' and sb.graded_by = sb.claimed_by))
			and exists (
				select 1 from user_roles pur
				join role_permissions prp on prp.role_id = pur.role_id
				join permissions pp on pp.id = prp.permission_id
				where pur.user_id = ru.id and pp.name = 'open-reviews.take')
	)
)`

// unreadFor — у розмові c є чуже неприбране повідомлення, новіше за прочитане користувачем ?.
const unreadFor = `c.last_message_id > coalesce((
	select r.last_read_message_id from conversation_reads r
	where r.conversation_id = c.id and r.user_id = ?), 0)
and exists (
	select 1 from messages m
	where m.conversation_id = c.id and m.removed_at is null
		and m.author_id is distinct from ?
		and m.id > coalesce((
			select r.last_read_message_id from conversation_reads r
			where r.conversation_id = c.id and r.user_id = ?), 0)
)`

// UnreadCount — у скількох розмовах на користувача чекає непрочитане (лічильник меню).
// Батьки лише читають розмови дитини, тож лічильника в них немає.
func UnreadCount(ctx context.Context, userID int64) (int, error) {
	rows, err := db.Select[int](ctx,
		`select count(*) from conversations c
		 where (c.student_id = ? or `+visibleToStaff+`) and `+unreadFor,
		userID, userID, userID, userID, userID)
	if err != nil || len(rows) == 0 {
		return 0, err
	}

	return rows[0], nil
}

// UserRef — учасник розмови для сторінки: лише імʼя.
type UserRef struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// Item — розмова у списку.
type Item struct {
	ID          int64  `json:"id"`
	CourseID    int64  `json:"course_id"`
	CourseTitle string `json:"course_title"`
	// With — з ким розмова: для учня — викладач курсу, для персоналу й батьків — учень.
	With          string     `json:"with"`
	Excerpt       string     `json:"excerpt"`
	LastMessageAt *time.Time `json:"last_message_at"`
	Unread        bool       `json:"unread"`
}

type itemRow struct {
	ID            int64      `db:"id"`
	CourseID      int64      `db:"course_id"`
	CourseTitle   string     `db:"course_title"`
	StudentID     int64      `db:"student_id"`
	StudentName   string     `db:"student_name"`
	TeacherName   *string    `db:"teacher_name"`
	LastBody      *string    `db:"last_body"`
	LastRemoved   *bool      `db:"last_removed"`
	LastMessageAt *time.Time `db:"last_message_at"`
	Unread        bool       `db:"unread"`
}

const itemColumns = `c.id, c.course_id, co.title as course_title, c.student_id,
	s.name as student_name, t.name as teacher_name,
	lm.body as last_body, (lm.removed_at is not null) as last_removed, c.last_message_at`

const itemJoins = ` from conversations c
	join courses co on co.id = c.course_id
	join users s on s.id = c.student_id
	left join users t on t.id = co.teacher_id
	left join messages lm on lm.id = c.last_message_id`

// List — розмови користувача, найсвіжіші зверху: власні (учень), ті, що він веде як
// персонал курсу, і — якщо він батьки — розмови привʼязаних дітей (лише читання).
func List(ctx context.Context, user *models.User, isParent bool) ([]Item, error) {
	// Непрочитане рахуємо лише учасникам: батьки читають без позначок, тож їм усе
	// здавалося б непрочитаним вічно.
	participant := `(c.student_id = ? or ` + visibleToStaff + `)`
	query := `select ` + itemColumns + `, (` + participant + ` and ` + unreadFor + `) as unread` + itemJoins + `
		where c.last_message_id > 0 and (c.student_id = ? or ` + visibleToStaff
	args := []any{user.ID, user.ID, user.ID, user.ID, user.ID, user.ID, user.ID}
	if isParent {
		query += ` or exists (select 1 from parent_links pl
			where pl.parent_id = ? and pl.student_id = c.student_id and pl.confirmed_at is not null)`
		args = append(args, user.ID)
	}
	query += `) order by c.last_message_at desc nulls last, c.id desc limit 200`

	rows, err := db.Select[itemRow](ctx, query, args...)
	if err != nil {
		return nil, err
	}

	if err := maskForReviewer(ctx, rows, user.ID); err != nil {
		return nil, err
	}

	items := make([]Item, len(rows))
	for i, row := range rows {
		items[i] = toItem(row, user.ID)
	}

	return items, nil
}

// maskForReviewer лишає від учня саме імʼя в розмовах, які користувач бачить не як
// персонал курсу, не як сам учень і не як його батьки, — тобто як перевіряльник
// відкритого курсу (G17). Прізвища учня він не бачить ніде.
func maskForReviewer(ctx context.Context, rows []itemRow, userID int64) error {
	foreign := false
	for _, row := range rows {
		foreign = foreign || row.StudentID != userID
	}
	if !foreign {
		return nil
	}
	staffOf, err := db.Table("enrollments").
		WhereEq("user_id", userID).
		WhereIn("role", []models.EnrollmentRole{models.EnrollmentTeacher, models.EnrollmentAssistant}).
		Pluck[int64](ctx, "course_id")
	if err != nil {
		return err
	}
	children, err := db.Table("parent_links").
		WhereEq("parent_id", userID).
		WhereNotNull("confirmed_at").
		Pluck[int64](ctx, "student_id")
	if err != nil {
		return err
	}
	for i := range rows {
		row := &rows[i]
		if row.StudentID == userID || slices.Contains(staffOf, row.CourseID) || slices.Contains(children, row.StudentID) {
			continue
		}
		row.StudentName = openreviews.FirstName(row.StudentName)
	}

	return nil
}

func toItem(row itemRow, userID int64) Item {
	item := Item{
		ID:            row.ID,
		CourseID:      row.CourseID,
		CourseTitle:   row.CourseTitle,
		With:          row.StudentName,
		LastMessageAt: row.LastMessageAt,
		Unread:        row.Unread,
	}
	if row.StudentID == userID {
		item.With = ""
		if row.TeacherName != nil {
			item.With = *row.TeacherName
		}
	}
	switch {
	case row.LastRemoved != nil && *row.LastRemoved:
		item.Excerpt = ""
	case row.LastBody != nil:
		item.Excerpt = excerpt(*row.LastBody)
	}

	return item
}

func excerpt(body string) string {
	flat := strings.Join(strings.Fields(body), " ")
	if utf8.RuneCountInString(flat) <= excerptLength {
		return flat
	}

	return string([]rune(flat)[:excerptLength-1]) + "…"
}

// Summary — шапка відкритої розмови.
func Summary(ctx context.Context, conversation *models.Conversation, viewer *policies.ConversationViewer) (Item, error) {
	rows, err := db.Select[itemRow](ctx,
		`select `+itemColumns+`, false as unread`+itemJoins+` where c.id = ?`, conversation.ID)
	if err != nil {
		return Item{}, err
	}
	if len(rows) == 0 {
		return Item{}, &db.NotFoundError{}
	}

	if viewer.Reviewer {
		rows[0].StudentName = openreviews.FirstName(rows[0].StudentName)
	}

	return toItem(rows[0], viewer.UserID), nil
}

// CourseOption — курс учня, у якому можна написати викладачу.
type CourseOption struct {
	CourseID    int64  `json:"course_id" db:"course_id"`
	CourseTitle string `json:"course_title" db:"course_title"`
	Teacher     string `json:"teacher" db:"teacher"`
}

// StudentCourses — активні курси, де користувач учень: кожен — розмова, яку можна почати.
func StudentCourses(ctx context.Context, userID int64) ([]CourseOption, error) {
	return db.Select[CourseOption](ctx,
		`select co.id as course_id, co.title as course_title, coalesce(t.name, '') as teacher
		 from enrollments e
		 join courses co on co.id = e.course_id
		 left join users t on t.id = co.teacher_id
		 where e.user_id = ? and e.role = 'student' and co.status = 'active'
		 order by co.title, co.id`, userID)
}

// Open — розмова пари «курс + учень»: наявна або нова. Дві одночасні спроби дають
// одну розмову: унікальний індекс лишає одну, друга її знаходить.
func Open(ctx context.Context, courseID, studentID int64) (models.Conversation, error) {
	find := func() (models.Conversation, error) {
		return model.Query[models.Conversation]().
			WhereEq("course_id", courseID).
			WhereEq("student_id", studentID).
			First(ctx)
	}

	conversation, err := find()
	if err == nil || !db.IsNotFound(err) {
		return conversation, err
	}

	conversation = models.Conversation{CourseID: courseID, StudentID: studentID}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		return model.Create(ctx, &conversation)
	})
	if db.IsUniqueViolation(err) {
		return find()
	}

	return conversation, err
}

// MessageProps — повідомлення для сторінки. Текст прибраного повідомлення не віддаємо.
type MessageProps struct {
	ID      int64    `json:"id"`
	Body    string   `json:"body"`
	Removed bool     `json:"removed"`
	Author  *UserRef `json:"author"`
	// IsStaff — написав викладач чи асистент, а не учень.
	IsStaff bool `json:"is_staff"`
	Mine    bool `json:"mine"`
	// CanRemove — своє повідомлення, ще не минуло RemoveWindow.
	CanRemove bool                `json:"can_remove"`
	Photos    []attachments.Props `json:"photos"`
	CreatedAt time.Time           `json:"created_at"`
}

// Thread — останні ThreadLimit повідомлень розмови, від найстаршого.
func Thread(ctx context.Context, conversation *models.Conversation, viewer *policies.ConversationViewer, now time.Time) ([]MessageProps, error) {
	messages, err := model.Query[models.Message]().
		With("author").
		WhereEq("conversation_id", conversation.ID).
		OrderByDesc("id").
		Limit(ThreadLimit).
		Get(ctx)
	if err != nil {
		return nil, err
	}

	ids := make([]int64, 0, len(messages))
	for i := range messages {
		if messages[i].RemovedAt == nil {
			ids = append(ids, messages[i].ID)
		}
	}
	photos, err := attachments.ListOf(ctx, attachments.Of[models.Message](0).Type, ids, models.CollectionMessagePhotos)
	if err != nil {
		return nil, err
	}

	thread := make([]MessageProps, len(messages))
	for i := range messages {
		// З бази — найновіші першими; сторінці — навпаки.
		message := &messages[len(messages)-1-i]
		thread[i] = messageProps(ctx, message, conversation, viewer, photos[message.ID], now)
	}

	return thread, nil
}

func messageProps(ctx context.Context, message *models.Message, conversation *models.Conversation, viewer *policies.ConversationViewer, photos []models.Attachment, now time.Time) MessageProps {
	mine := message.AuthorID != nil && *message.AuthorID == viewer.UserID
	props := MessageProps{
		ID:        message.ID,
		Removed:   message.RemovedAt != nil,
		IsStaff:   message.AuthorID == nil || *message.AuthorID != conversation.StudentID,
		Mine:      mine,
		Photos:    []attachments.Props{},
		CreatedAt: message.CreatedAt,
	}
	if message.Author != nil {
		props.Author = &UserRef{ID: message.Author.ID, Name: message.Author.Name}
		if viewer.Reviewer && message.Author.ID == conversation.StudentID {
			props.Author.Name = openreviews.FirstName(message.Author.Name)
		}
	}
	if props.Removed {
		return props
	}

	props.Body = message.Body
	props.CanRemove = mine && viewer.CanWrite() && now.Sub(message.CreatedAt) < RemoveWindow
	for _, photo := range photos {
		props.Photos = append(props.Photos, attachments.ToProps(ctx, photo))
	}

	return props
}

func assertOpen(viewer *policies.ConversationViewer) error {
	switch {
	case viewer.CanWrite():
		return nil
	case viewer.ClosedReason == "left":
		return input.Invalid("body", closedLeft)
	case viewer.ClosedReason == "archived":
		return input.Invalid("body", closedArchived)
	}

	return &web.Error{Status: 403}
}

// lock — рядок розмови на час запису: повідомлення однієї розмови йдуть по черзі,
// тож last_message_id завжди вказує на справді останнє.
func lock(ctx context.Context, id int64) error {
	_, err := db.Select[int64](ctx, `select id from conversations where id = ? for no key update`, id)

	return err
}

// Send — нове повідомлення: текст, фото (до MaxPhotos) або і те, і те. Фото йдуть у
// сховище всередині транзакції (їм потрібен номер повідомлення, а фото щонайбільше три);
// якщо запис не вдався, завантажені файли прибираються. Автор одразу вважається таким, що розмову прочитав.
func Send(ctx context.Context, conversation *models.Conversation, viewer *policies.ConversationViewer, author *models.User, body string, uploads []*web.Upload) (models.Message, error) {
	body = strings.TrimSpace(body)
	if err := assertOpen(viewer); err != nil {
		return models.Message{}, err
	}
	if body == "" && len(uploads) == 0 {
		return models.Message{}, input.Invalid("body", emptyMessage)
	}

	message := models.Message{ConversationID: conversation.ID, AuthorID: &author.ID, Body: body, CreatedAt: date.Now(ctx)}
	var stored []attachments.Stored
	discard := func() {
		for _, file := range stored {
			file.Discard(ctx)
		}
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := lock(ctx, conversation.ID); err != nil {
			return err
		}
		if err := model.Create(ctx, &message); err != nil {
			return err
		}
		for _, upload := range uploads {
			file, err := attachments.Put(ctx, attachments.Of[models.Message](message.ID), models.CollectionMessagePhotos, upload)
			if err != nil {
				return err
			}
			stored = append(stored, file)
			if _, err := file.Record(ctx); err != nil {
				return err
			}
		}
		if _, err := db.Table("conversations").WhereEq("id", conversation.ID).Update(ctx, db.Values{
			"last_message_id": message.ID,
			"last_message_at": message.CreatedAt,
			"updated_at":      message.CreatedAt,
		}); err != nil {
			return err
		}

		return markRead(ctx, conversation.ID, author.ID, message.ID)
	})
	if err != nil {
		discard()

		return models.Message{}, err
	}

	return message, nil
}

// MarkRead — користувач дочитав розмову до її останнього повідомлення.
func MarkRead(ctx context.Context, conversation *models.Conversation, userID int64) error {
	if conversation.LastMessageID == 0 {
		return nil
	}

	return markRead(ctx, conversation.ID, userID, conversation.LastMessageID)
}

func markRead(ctx context.Context, conversationID, userID, messageID int64) error {
	_, err := db.Exec(ctx,
		`insert into conversation_reads (conversation_id, user_id, last_read_message_id, created_at, updated_at)
		 values (?, ?, ?, now(), now())
		 on conflict (conversation_id, user_id) do update set
			last_read_message_id = greatest(conversation_reads.last_read_message_id, excluded.last_read_message_id),
			updated_at = now()`,
		conversationID, userID, messageID)

	return err
}

// find — повідомлення саме цієї розмови; чуже id дає 404.
func find(ctx context.Context, conversationID, messageID int64) (models.Message, error) {
	message, err := model.Query[models.Message]().
		WhereEq("id", messageID).
		WhereEq("conversation_id", conversationID).
		First(ctx)
	if db.IsNotFound(err) {
		return message, &web.Error{Status: 404}
	}

	return message, err
}

// Remove — автор прибирає своє повідомлення протягом RemoveWindow. Текст лишається в
// базі (для розгляду скарги), фото видаляються, у розмові — «повідомлення видалено».
func Remove(ctx context.Context, conversation *models.Conversation, viewer *policies.ConversationViewer, messageID int64, now time.Time) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := lock(ctx, conversation.ID); err != nil {
			return err
		}
		message, err := find(ctx, conversation.ID, messageID)
		if err != nil {
			return err
		}
		if message.AuthorID == nil || *message.AuthorID != viewer.UserID || !viewer.CanWrite() {
			return &web.Error{Status: 403}
		}
		if message.RemovedAt != nil {
			return nil
		}
		if now.Sub(message.CreatedAt) >= RemoveWindow {
			return input.Invalid("message", removeTooLate)
		}

		if _, err := db.Table("messages").WhereEq("id", message.ID).Update(ctx, db.Values{"removed_at": now}); err != nil {
			return err
		}

		return attachments.DeleteOf(ctx, attachments.Of[models.Message](0).Type,
			db.Table("messages").Select("id").WhereEq("id", message.ID))
	})
}

// Report — скарга на чуже повідомлення; повторна від тієї самої людини нічого не міняє.
// Скаржитися можуть усі, хто бачить розмову, і батьки теж.
func Report(ctx context.Context, conversation *models.Conversation, messageID, reporterID int64, reason string) error {
	message, err := find(ctx, conversation.ID, messageID)
	if err != nil {
		return err
	}
	if message.AuthorID != nil && *message.AuthorID == reporterID {
		return &web.Error{Status: 403}
	}

	var note any
	if reason = strings.TrimSpace(reason); reason != "" {
		note = reason
	}
	_, err = db.Exec(ctx,
		`insert into message_reports (message_id, reporter_id, reason, created_at)
		 values (?, ?, ?, now()) on conflict (message_id, reporter_id) do nothing`,
		message.ID, reporterID, note)

	return err
}
