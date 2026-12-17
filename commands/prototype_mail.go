package commands

import (
	"context"

	"go.laravel.com/console"
	"go.laravel.com/mail"

	"app/mails"
)

// PrototypeMail — перевірка G0 (крок 11): один лист відразу, один через чергу.
//
// Запуск: laravel prototype:mail; листи — у Mailpit (http://localhost:8035).
type PrototypeMail struct{}

func (*PrototypeMail) Name() string { return "prototype:mail" }
func (*PrototypeMail) Description() string {
	return "G0: надіслати лист через SMTP відразу й через чергу"
}

func (*PrototypeMail) Run(ctx context.Context, c *console.Console) error {
	to := mail.To(mail.Addr("student@example.test", "Учень Прототип"))

	if err := to.Send(ctx, mails.PrototypeHello{Source: "відразу"}); err != nil {
		return err
	}
	c.Line("ok    лист надіслано відразу")

	if err := to.Queue(ctx, mails.PrototypeHello{Source: "черга"}); err != nil {
		return err
	}
	c.Line("ok    лист поставлено в чергу — його надішле воркер (laravel dev або ./app queue:work)")

	return nil
}
