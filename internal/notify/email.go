package notify

import (
	"context"
	"fmt"

	"github.com/wneessen/go-mail"
)

type EmailNotifier struct {
	host string
	port int
	user string
	pass string
	from string
}

func NewEmailNotifier(host string, port int, user, pass, from string) *EmailNotifier {
	return &EmailNotifier{host: host, port: port, user: user, pass: pass, from: from}
}

func (e *EmailNotifier) Channel() string { return "email" }

func (e *EmailNotifier) Send(_ context.Context, email, name string, msg Message) error {
	m := mail.NewMsg()
	if err := m.From(e.from); err != nil {
		return fmt.Errorf("invalid from address: %w", err)
	}
	if err := m.To(email); err != nil {
		return fmt.Errorf("invalid to address: %w", err)
	}
	m.Subject(msg.Subject)
	m.SetBodyString(mail.TypeTextPlain, msg.Body)
	if msg.HTMLBody != "" {
		m.AddAlternativeString(mail.TypeTextHTML, msg.HTMLBody)
	}

	opts := []mail.Option{
		mail.WithPort(e.port),
		mail.WithSMTPAuth(mail.SMTPAuthPlain),
		mail.WithUsername(e.user),
		mail.WithPassword(e.pass),
	}
	c, err := mail.NewClient(e.host, opts...)
	if err != nil {
		return fmt.Errorf("create mail client: %w", err)
	}
	return c.DialAndSend(m)
}
