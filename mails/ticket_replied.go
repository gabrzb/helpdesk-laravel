package mails

import (
	"fmt"

	"go.laravel.com/mail"
)

// TicketReplied avisa o cliente que o atendente respondeu.
type TicketReplied struct {
	TicketID     int64
	Subject      string
	CustomerName string
	AgentName    string
	Body         string
}

func (m TicketReplied) Build() mail.Message {
	return mail.Message{
		Subject: fmt.Sprintf("[#%d] Nova resposta: %s", m.TicketID, m.Subject),
		View:    "mails.ticket-replied",
		Data:    m,
	}
}
