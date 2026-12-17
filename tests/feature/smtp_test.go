package feature_test

import (
	"context"
	"net"
	"testing"
	"time"

	"go.laravel.com/mail"

	"app/mails"
)

// Сервер, що прийняв зʼєднання й мовчить, не має тримати воркер черги довше за тайм-аут.
func TestSMTPGivesUpOnSilentServer(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			defer conn.Close()
		}
	}()

	addr := listener.Addr().(*net.TCPAddr)
	transport := mails.SMTP{Host: "127.0.0.1", Port: addr.Port, Timeout: 300 * time.Millisecond}
	email := &mail.Email{
		ID:   "test",
		From: mail.Addr("hello@klitynka.test"),
		To:   []mail.Address{mail.Addr("student@example.test")},
		Text: "test",
	}

	started := time.Now()
	if err := transport.Send(context.Background(), email); err == nil {
		t.Fatal("Send succeeded against a silent server")
	}
	if elapsed := time.Since(started); elapsed > 2*time.Second {
		t.Fatalf("Send waited %s, want about 300ms", elapsed)
	}
}
