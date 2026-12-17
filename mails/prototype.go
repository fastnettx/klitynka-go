package mails

import "go.laravel.com/mail"

// PrototypeHello — лист перевірки G0: доставка через власний SMTP-транспорт із черги.
type PrototypeHello struct {
	Source string
}

func (m PrototypeHello) Build() mail.Message {
	return mail.Message{
		Subject: "Клітинка: перевірка пошти (" + m.Source + ")",
		Text:    "Цей лист надіслано з прототипу «Клітинки» на Laravel Go через власний SMTP-транспорт.",
	}
}
