package mails

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"net/smtp"
	"strconv"
	"time"

	"go.laravel.com/mail"
)

// SMTP — транспорт, якого немає серед вбудованих (resend, ses, log): Mailpit локально,
// Brevo в продакшні. Laravel віддає вже зібраний лист у MIME, тож транспорт лише
// доставляє байти. smtp.SendMail не знає про ctx, тому сесію ведемо самі: завислий
// сервер інакше назавжди тримав би воркер черги.
type SMTP struct {
	Host     string
	Port     int
	Username string
	Password string
	// Timeout обмежує всю доставку, якщо в ctx немає коротшого терміну. За замовчуванням 30 с.
	Timeout time.Duration
}

func (s SMTP) Send(ctx context.Context, email *mail.Email) error {
	if s.Host == "" {
		return errors.New("smtp: MAIL_HOST is empty")
	}

	message, err := email.MIME(ctx)
	if err != nil {
		return err
	}

	timeout := s.Timeout
	if timeout == 0 {
		timeout = 30 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var dialer net.Dialer
	conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(s.Host, strconv.Itoa(s.Port)))
	if err != nil {
		return err
	}
	defer conn.Close()

	deadline, _ := ctx.Deadline()
	if err := conn.SetDeadline(deadline); err != nil {
		return err
	}
	stop := context.AfterFunc(ctx, func() { _ = conn.SetDeadline(time.Now()) })
	defer stop()

	client, err := smtp.NewClient(conn, s.Host)
	if err != nil {
		return err
	}
	defer client.Close()

	if ok, _ := client.Extension("STARTTLS"); ok {
		if err := client.StartTLS(&tls.Config{ServerName: s.Host}); err != nil {
			return err
		}
	}
	if s.Username != "" {
		if err := client.Auth(smtp.PlainAuth("", s.Username, s.Password, s.Host)); err != nil {
			return err
		}
	}

	if err := client.Mail(email.From.Email); err != nil {
		return err
	}
	for _, group := range [][]mail.Address{email.To, email.CC, email.BCC} {
		for _, address := range group {
			if err := client.Rcpt(address.Email); err != nil {
				return err
			}
		}
	}

	w, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(message); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}

	return client.Quit()
}
