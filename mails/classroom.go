package mails

import (
	"fmt"
	"strings"
	"time"
	// Київський час у листах не має залежати від того, чи є в контейнері tzdata.
	_ "time/tzdata"

	"go.laravel.com/mail"
)

// Листи сповіщень про навчання — дослівно з PHP-версії (ClassroomNotification і його
// нащадки, ParentDigestNotification, MailText). Markdown-екранування MailText::plain
// тут не потрібне: шаблон mails.message екранує текст користувача сам, і розмітка в
// назві завдання лишається текстом.

const unsubscribeHint = "Листи про окремі події можна вимкнути в профілі, у розділі «Сповіщення»."

var kyiv = mustLoadLocation("Europe/Kyiv")

func mustLoadLocation(name string) *time.Location {
	location, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}

	return location
}

var monthsGenitive = [...]string{
	"січня", "лютого", "березня", "квітня", "травня", "червня",
	"липня", "серпня", "вересня", "жовтня", "листопада", "грудня",
}

// Date — «16 листопада, 20:00» за київським часом, як MailText::date і інтерфейс.
func Date(t time.Time) string {
	local := t.In(kyiv)

	return fmt.Sprintf("%d %s, %s", local.Day(), monthsGenitive[local.Month()-1], local.Format("15:04"))
}

func quoted(value string) string {
	return "«" + value + "»"
}

// classroom — спільне для листів класу: тема з « — Клітинка», привітання, підпис і
// наприкінці підказка, як вимкнути такі листи.
func classroom(subject string, lines []string, button Button) mail.Message {
	return message(subject+" — Клітинка", Message{
		Greeting:   "Добрий день!",
		Lines:      lines,
		Button:     button,
		Outro:      []string{unsubscribeHint},
		Salutation: teamSignature,
	})
}

// AssignmentIssued — учневі видали завдання.
type AssignmentIssued struct {
	Course     string
	Assignment string
	DueAt      *time.Time
	URL        string
}

func (m AssignmentIssued) Build() mail.Message {
	due := "Дедлайну немає."
	if m.DueAt != nil {
		due = "Здати до " + Date(*m.DueAt) + "."
	}

	return classroom("Нове завдання: "+m.Assignment, []string{
		"У курсі " + quoted(m.Course) + " нове завдання " + quoted(m.Assignment) + ".",
		due,
	}, Button{Label: "Відкрити завдання", URL: m.URL})
}

// DeadlineSoon — до дедлайну менше доби, а робота не здана.
type DeadlineSoon struct {
	Course     string
	Assignment string
	DueAt      time.Time
	URL        string
}

func (m DeadlineSoon) Build() mail.Message {
	return classroom("Скоро дедлайн: "+m.Assignment, []string{
		"Завдання " + quoted(m.Assignment) + " з курсу " + quoted(m.Course) + " треба здати до " + Date(m.DueAt) + ".",
		"Ви його ще не здали.",
	}, Button{Label: "Продовжити роботу", URL: m.URL})
}

// SubmissionGraded — викладач оцінив роботу.
type SubmissionGraded struct {
	Course     string
	Assignment string
	Grade      *int16
	URL        string
}

func (m SubmissionGraded) Build() mail.Message {
	grade := ""
	if m.Grade != nil {
		grade = fmt.Sprint(*m.Grade)
	}

	return classroom("Роботу оцінено: "+m.Assignment, []string{
		"Вашу роботу " + quoted(m.Assignment) + " з курсу " + quoted(m.Course) + " оцінено.",
		"Оцінка: " + grade + " з 12.",
	}, Button{Label: "Переглянути результат", URL: m.URL})
}

// SubmissionReturned — роботу повернуто на доопрацювання; посилання — на нову спробу.
type SubmissionReturned struct {
	Course     string
	Assignment string
	URL        string
}

func (m SubmissionReturned) Build() mail.Message {
	return classroom("Роботу повернуто: "+m.Assignment, []string{
		"Викладач повернув на доопрацювання вашу роботу " + quoted(m.Assignment) + " з курсу " + quoted(m.Course) + ".",
		"Перегляньте коментарі, виправте відповіді й здайте роботу знову.",
	}, Button{Label: "Виправити роботу", URL: m.URL})
}

// CommentAdded — новий коментар до здачі. Текст коментаря в лист не йде: лише хто
// й до чого написав, розмова — у застосунку.
type CommentAdded struct {
	Course     string
	Assignment string
	Author     string
	// ForStudent — лист учневі про його роботу (інакше — персоналу курсу).
	ForStudent bool
	URL        string
}

func (m CommentAdded) Build() mail.Message {
	whose := "роботи "
	if m.ForStudent {
		whose = "вашої роботи "
	}

	return classroom("Новий коментар: "+m.Assignment, []string{
		"До " + whose + quoted(m.Assignment) + " з курсу " + quoted(m.Course) + " новий коментар.",
		"Автор коментаря — " + m.Author + ".",
	}, Button{Label: "Відкрити розмову", URL: m.URL})
}

// ParentLinked — учневі: за його кодом привʼязався акаунт батьків.
type ParentLinked struct {
	Name  string
	Email string
	URL   string
}

func (m ParentLinked) Build() mail.Message {
	return classroom("Привʼязано батьків", []string{
		"До вашого акаунта привʼязано акаунт батьків: " + m.Name + " (" + m.Email + ").",
		"Тепер цей акаунт бачить ваші курси, оцінки й роботи, але нічого не може змінити.",
		"Якщо ви не давали код цій людині, відвʼяжіть її в профілі.",
	}, Button{Label: "Відкрити профіль", URL: m.URL})
}

// DigestItem — завдання в тижневому листі. Grade12 — лише в оцінених, DueAt — у
// пропущених і майбутніх.
type DigestItem struct {
	Title   string     `json:"title"`
	Course  string     `json:"course"`
	Grade12 *int16     `json:"grade_12,omitempty"`
	DueAt   *time.Time `json:"due_at,omitempty"`
}

func (i DigestItem) label() string {
	return quoted(i.Title) + " (" + i.Course + ")"
}

func (i DigestItem) due() string {
	if i.DueAt == nil {
		return ""
	}

	return Date(*i.DueAt)
}

// DigestChild — одна дитина в тижневому листі.
type DigestChild struct {
	ID       int64        `json:"id"`
	Name     string       `json:"name"`
	Graded   []DigestItem `json:"graded"`
	Missed   []DigestItem `json:"missed"`
	Upcoming []DigestItem `json:"upcoming"`
}

// ParentDigest — щотижневий лист батькам: по кожній дитині оцінки за тиждень,
// пропущене й дедлайни наступного тижня.
type ParentDigest struct {
	Children []DigestChild
	URL      string
}

func (m ParentDigest) Build() mail.Message {
	lines := []string{"Ось що сталося за тиждень і що попереду."}
	for _, child := range m.Children {
		lines = append(lines, child.Name)
		for _, item := range child.Graded {
			grade := ""
			if item.Grade12 != nil {
				grade = fmt.Sprintf(" — оцінка %d", *item.Grade12)
			}
			lines = append(lines, "Оцінено: "+item.label()+grade+".")
		}
		for _, item := range child.Missed {
			lines = append(lines, "Пропущено: "+item.label()+", дедлайн був "+item.due()+".")
		}
		for _, item := range child.Upcoming {
			lines = append(lines, "Здати до "+item.due()+": "+item.label()+".")
		}
	}

	return message("Тиждень у «Клітинці»", Message{
		Greeting:   "Добрий день!",
		Lines:      lines,
		Button:     Button{Label: "Відкрити кабінет", URL: m.URL},
		Outro:      []string{"Цей лист приходить щонеділі. Вимкнути його можна в профілі, у розділі «Сповіщення»."},
		Salutation: teamSignature,
	})
}

// DigestText — рядки листа одним текстом (для тестів і журналу).
func (m ParentDigest) DigestText() string {
	return strings.Join(m.Build().Data.(Message).Lines, "\n")
}

// BonusLessonEarned — викладачу чи адміністратору: учень набрав зірок на безкоштовне
// заняття (G10). Course порожній у листі адміністратору.
type BonusLessonEarned struct {
	Student string
	Stars   int
	Course  string
	URL     string
}

func (m BonusLessonEarned) Build() mail.Message {
	who := m.Student
	if m.Course != "" {
		who += " (курс " + quoted(m.Course) + ")"
	}

	return classroom("Учень заробив безкоштовне заняття", []string{
		who + " отримує безкоштовне заняття за " + starsFor(m.Stars) + " у «Цікавих задачах».",
		"Після заняття позначте його проведеним.",
	}, Button{Label: "Відкрити", URL: m.URL})
}

// starsFor — «за 21 зірку», «за 52 зірки», «за 50 зірок».
func starsFor(count int) string {
	word := "зірок"
	switch {
	case count%10 == 1 && count%100 != 11:
		word = "зірку"
	case count%10 >= 2 && count%10 <= 4 && (count%100 < 12 || count%100 > 14):
		word = "зірки"
	}

	return fmt.Sprint(count) + " " + word
}

// MessageReceived — у розмові з курсу є непрочитане повідомлення. Текст у лист не йде.
type MessageReceived struct {
	Course string
	URL    string
}

func (m MessageReceived) Build() mail.Message {
	return classroom("Нове повідомлення: "+m.Course, []string{
		"У розмові з курсу " + quoted(m.Course) + " на вас чекає нове повідомлення.",
		"Щоб відповісти, відкрийте розмову в Клітинці.",
	}, Button{Label: "Відкрити розмову", URL: m.URL})
}

// OpenReviewQueue — зведення перевіряльнику відкритих курсів: скільки робіт чекає в
// спільній черзі. Раз на день, а не на кожну здачу.
type OpenReviewQueue struct {
	Count int
	URL   string
}

func (m OpenReviewQueue) Build() mail.Message {
	return classroom("У черзі відкритих курсів чекають роботи: "+fmt.Sprint(m.Count), []string{
		"Учні відкритих курсів здали роботи, які ще ніхто не взяв на перевірку: " + fmt.Sprint(m.Count) + ".",
		"Узяти можна до трьох робіт одночасно. Якщо зараз не маєте часу — нічого робити не треба.",
		"Щоб не отримувати цей лист, вимкніть у профілі «Перевіряю роботи відкритих курсів».",
	}, Button{Label: "Відкрити чергу", URL: m.URL})
}
