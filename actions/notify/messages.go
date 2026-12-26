package notify

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"

	"app/mails"
	"app/models"
)

const (
	// MessageEmailDelay — лист про повідомлення йде, лише якщо розмову не відкрили за
	// цей час: живу розмову листами не дублюємо.
	MessageEmailDelay = 15 * time.Minute
	// messageEmailWindow — про старіші повідомлення вже не нагадуємо.
	messageEmailWindow = 48 * time.Hour
)

type pendingMessage struct {
	ConversationID int64  `db:"conversation_id"`
	UserID         int64  `db:"user_id"`
	LastID         int64  `db:"last_id"`
	Course         string `db:"course"`
}

// pendingMessages — пари «розмова + отримувач», де є непрочитане повідомлення, старше за
// MessageEmailDelay, і після останнього листа отримувач розмову вже відкривав (або
// листа ще не було): поки попередній лист «висить» непрочитаним, нових не шлемо. %s — хто отримувач і чиї повідомлення.
const pendingMessages = `select c.id as conversation_id, %s as user_id, max(m.id) as last_id, co.title as course
	from conversations c
	join courses co on co.id = c.course_id and co.status = 'active'
	%s
	join messages m on m.conversation_id = c.id and m.removed_at is null
		and m.created_at <= ? and m.created_at > ? and %s
	left join conversation_reads r on r.conversation_id = c.id and r.user_id = %s
	where m.id > coalesce(r.last_read_message_id, 0)
		and coalesce(r.notified_message_id, 0) <= coalesce(r.last_read_message_id, 0)
	group by c.id, %s, co.title`

// staffOf — персонал курсу, що бачить учня розмови (як conversations.visibleToStaff).
const staffOf = `join enrollments e on e.course_id = c.course_id and (
	e.role = 'teacher' or (e.role = 'assistant' and (
		not exists (select 1 from assistant_groups ag where ag.enrollment_id = e.id)
		or exists (
			select 1 from assistant_groups ag
			join enrollments se on se.study_group_id = ag.study_group_id
			where ag.enrollment_id = e.id and se.course_id = c.course_id
				and se.user_id = c.student_id and se.role = 'student'
		)
	))
)`

// reviewersOf — перевіряльники відкритого курсу, що брали роботи учня розмови.
const reviewersOf = `join (
	select distinct sa.course_id, sb.student_id, sb.claimed_by as user_id
	from submissions sb
	join assignments sa on sa.id = sb.assignment_id
	join users ru on ru.id = sb.claimed_by
	where ru.reviews_open_courses and ru.is_active
			and ((sb.status = 'submitted' and sb.claimed_at >= now() - interval '48 hours')
				or (sb.status <> 'submitted' and sb.graded_by = sb.claimed_by))
			and exists (
				select 1 from user_roles pur
				join role_permissions prp on prp.role_id = pur.role_id
				join permissions pp on pp.id = prp.permission_id
				where pur.user_id = ru.id and pp.name = 'open-reviews.take')
) e on e.course_id = c.course_id and e.student_id = c.student_id`

// MessageReminders — листи «вам написали» (G16): учневі — про повідомлення викладачів,
// персоналу курсу — про повідомлення учня. Один лист на розмову, доки її не відкриють:
// пара «розмова + отримувач» забирається оновленням notified_message_id, тож два
// одночасні запуски лист не подвоюють. Текст повідомлення в лист не йде.
//
// Повертає, скільки листів поставлено в чергу.
func MessageReminders(ctx context.Context) (int, error) {
	now := date.Now(ctx)
	before, after := now.Add(-MessageEmailDelay), now.Add(-messageEmailWindow)

	toStudents, err := db.Select[pendingMessage](ctx,
		fmt.Sprintf(pendingMessages, "c.student_id", "", "m.author_id is distinct from c.student_id", "c.student_id", "c.student_id"),
		before, after)
	if err != nil {
		return 0, err
	}
	toStaff, err := db.Select[pendingMessage](ctx,
		fmt.Sprintf(pendingMessages, "e.user_id", staffOf, "m.author_id = c.student_id", "e.user_id", "e.user_id"),
		before, after)
	if err != nil {
		return 0, err
	}

	// Відкритий курс: ті, хто брав роботи учня з черги (як policies.TookWorkOf).
	toReviewers, err := db.Select[pendingMessage](ctx,
		fmt.Sprintf(pendingMessages, "e.user_id", reviewersOf, "m.author_id = c.student_id", "e.user_id", "e.user_id"),
		before, after)
	if err != nil {
		return 0, err
	}
	toStaff = append(toStaff, toReviewers...)

	sent := 0
	for _, pending := range append(toStudents, toStaff...) {
		queued, err := remindOf(ctx, pending)
		if err != nil {
			// Позначку «лист пішов» відкочено разом із транзакцією — наступний запуск повторить.
			report(ctx, "queueing message mail", err)
			continue
		}
		if queued {
			sent++
		}
	}

	return sent, nil
}

// remindOf забирає пару «розмова + отримувач» і ставить лист у чергу однією транзакцією:
// якщо черга відмовила, позначка не лишається, і лист не губиться.
func remindOf(ctx context.Context, pending pendingMessage) (bool, error) {
	queued := false
	err := db.Transaction(ctx, func(ctx context.Context) error {
		claimed, err := claimMessageEmail(ctx, pending)
		if err != nil || !claimed {
			return err
		}
		users, err := usersByID(ctx, []int64{pending.UserID})
		if err != nil {
			return err
		}
		// Хто листів не хоче — позначку все одно лишаємо, щоб не перевіряти щоразу.
		if len(users) == 0 || !WantsEmail(&users[0], models.EventMessageReceived) {
			return nil
		}
		letter := mails.MessageReceived{
			Course: pending.Course,
			URL:    link(ctx, fmt.Sprintf("/messages/%d", pending.ConversationID)),
		}
		if err := mail.To(&users[0]).Queue(ctx, letter); err != nil {
			return err
		}
		queued = true

		return nil
	})

	return queued && err == nil, err
}

// claimMessageEmail — позначити, що про повідомлення до LastID лист цьому отримувачу
// пішов. false — інший запуск уже забрав.
func claimMessageEmail(ctx context.Context, pending pendingMessage) (bool, error) {
	rows, err := db.Select[int64](ctx,
		`insert into conversation_reads (conversation_id, user_id, notified_message_id, created_at, updated_at)
		 values (?, ?, ?, now(), now())
		 on conflict (conversation_id, user_id) do update set
			notified_message_id = excluded.notified_message_id, updated_at = now()
		 where conversation_reads.notified_message_id < excluded.notified_message_id
		 returning id`,
		pending.ConversationID, pending.UserID, pending.LastID)

	return len(rows) > 0, err
}
