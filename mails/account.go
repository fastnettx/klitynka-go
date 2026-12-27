package mails

import (
	"fmt"
	"strings"

	"go.laravel.com/mail"

	"app/models"
)

// Тексти листів — дослівно з PHP-версії (VerifyEmailNotification, ResetPasswordNotification,
// TeacherApplication*Notification, LessonRequestReceivedNotification).

const teamSignature = "Команда «Клітинки»"

// Button — кнопка листа.
type Button struct {
	Label string
	URL   string
}

// Message — дані спільного шаблону mails.message.
type Message struct {
	Greeting   string
	Lines      []string
	Button     Button
	Outro      []string
	Salutation string
}

func message(subject string, m Message) mail.Message {
	return mail.Message{Subject: subject, View: "mails.message", Data: m}
}

// VerifyEmail — посилання для підтвердження пошти після реєстрації.
type VerifyEmail struct {
	URL string
}

func (m VerifyEmail) Build() mail.Message {
	return message("Підтвердіть пошту — Клітинка", Message{
		Greeting:   "Вітаємо в «Клітинці»!",
		Lines:      []string{"Залишився один крок: підтвердіть, що це ваша пошта."},
		Button:     Button{Label: "Підтвердити пошту", URL: m.URL},
		Outro:      []string{"Посилання дійсне 60 хвилин. Якщо ви не реєструвалися, просто проігноруйте цей лист."},
		Salutation: teamSignature,
	})
}

// ResetPassword — посилання для нового пароля.
type ResetPassword struct {
	URL     string
	Minutes int
}

func (m ResetPassword) Build() mail.Message {
	return message("Відновлення пароля — Клітинка", Message{
		Greeting: "Вітаємо!",
		Lines:    []string{"Ви попросили змінити пароль до «Клітинки»."},
		Button:   Button{Label: "Задати новий пароль", URL: m.URL},
		Outro: []string{fmt.Sprintf(
			"Посилання дійсне %d хвилин. Якщо ви не просили змінити пароль, нічого не робіть — старий пароль працює.",
			m.Minutes)},
		Salutation: teamSignature,
	})
}

// TeacherApplicationSubmitted — адміністраторам про нову заявку викладача.
type TeacherApplicationSubmitted struct {
	Name             string
	Email            string
	Subjects         []models.Subject
	Experience       string
	Education        string
	WantsOpenReviews bool
	URL              string
}

func (m TeacherApplicationSubmitted) Build() mail.Message {
	lines := []string{fmt.Sprintf("%s (%s) хоче викладати: %s.", m.Name, m.Email, subjectLabels(m.Subjects))}
	if m.Education != "" {
		lines = append(lines, "Освіта: "+m.Education)
	}
	lines = append(lines, "Досвід: "+m.Experience)
	if m.WantsOpenReviews {
		lines = append(lines, "Готовий(-а) перевіряти роботи відкритих курсів.")
	}

	return message("Нова заявка викладача: "+m.Name, Message{
		Greeting:   "Нова заявка на роль викладача",
		Lines:      lines,
		Button:     Button{Label: "Розглянути заявку", URL: m.URL},
		Salutation: "«Клітинка»",
	})
}

// TeacherApplicationApproved — заявнику: роль викладача підтверджено (надсилає G8).
type TeacherApplicationApproved struct {
	URL string
	// QueueURL — черга відкритих курсів; порожньо, якщо людина не зголошувалася
	// перевіряти або розділ вимкнено.
	QueueURL string
}

func (m TeacherApplicationApproved) Build() mail.Message {
	lines := []string{"Вашу заявку на роль викладача підтверджено. Тепер можна створити перший курс і запросити учнів."}
	if m.QueueURL != "" {
		lines = append(lines, "Ви зголосилися перевіряти роботи відкритих курсів — черга вже доступна: "+m.QueueURL+
			". Вимкнути перевірку можна в профілі.")
	}

	return message("Вас підтверджено як викладача — Клітинка", Message{
		Greeting:   "Вітаємо!",
		Lines:      lines,
		Button:     Button{Label: "Відкрити «Клітинку»", URL: m.URL},
		Salutation: teamSignature,
	})
}

// TeacherApplicationRejected — заявнику: відмова з причиною (надсилає G8).
type TeacherApplicationRejected struct {
	Reason string
	// ReapplyFrom — дата у форматі 02.01.2006.
	ReapplyFrom string
	URL         string
}

func (m TeacherApplicationRejected) Build() mail.Message {
	return message("Рішення щодо заявки викладача — Клітинка", Message{
		Greeting: "Вітаємо!",
		Lines: []string{
			"На жаль, цього разу ми не можемо підтвердити вашу заявку на роль викладача.",
			"Причина: " + m.Reason,
			"Подати нову заявку можна з " + m.ReapplyFrom + " з цього ж акаунта.",
		},
		Button:     Button{Label: "Відкрити «Клітинку»", URL: m.URL},
		Salutation: teamSignature,
	})
}

// LessonRequestReceived — адміністраторам про заявку на пробне заняття з лендінгу.
type LessonRequestReceived struct {
	Name       string
	Contact    string
	Subject    *models.Subject
	GradeLevel *int16
	Comment    *string
	URL        string
}

func (m LessonRequestReceived) Build() mail.Message {
	lines := []string{fmt.Sprintf("%s, звʼязок: %s.", m.Name, m.Contact)}

	var interest []string
	if m.Subject != nil {
		interest = append(interest, m.Subject.Label())
	}
	if m.GradeLevel != nil {
		interest = append(interest, fmt.Sprintf("%d клас", *m.GradeLevel))
	}
	if len(interest) > 0 {
		lines = append(lines, "Що цікавить: "+strings.Join(interest, ", ")+".")
	}
	if m.Comment != nil {
		lines = append(lines, "Коментар: "+*m.Comment)
	}

	return message("Заявка на пробне заняття: "+m.Name, Message{
		Greeting:   "Нова заявка на пробне заняття",
		Lines:      lines,
		Button:     Button{Label: "Відкрити заявки", URL: m.URL},
		Salutation: "«Клітинка»",
	})
}

func subjectLabels(subjects []models.Subject) string {
	labels := make([]string, len(subjects))
	for i, s := range subjects {
		labels[i] = s.Label()
	}

	return strings.Join(labels, ", ")
}
