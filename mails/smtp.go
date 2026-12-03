package mails

import (
	"context"
	"fmt"
	"net/smtp"

	"go.laravel.com/mail"
)

// SMTP entrega por SMTP sem autenticação, como o Mailpit em dev.
// shortcut: sem TLS nem AUTH; para um provedor real use resend/ses ou acrescente smtp.PlainAuth aqui.
type SMTP struct {
	Addr string
}

func (s SMTP) Send(ctx context.Context, email *mail.Email) error {
	raw, err := email.MIME(ctx)
	if err != nil {
		return fmt.Errorf("montar MIME: %w", err)
	}

	var to []string
	for _, list := range [][]mail.Address{email.To, email.CC, email.BCC} {
		for _, a := range list {
			to = append(to, a.Email)
		}
	}

	if err := smtp.SendMail(s.Addr, nil, email.From.Email, to, raw); err != nil {
		return fmt.Errorf("smtp %s: %w", s.Addr, err)
	}

	return nil
}
