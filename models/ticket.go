package models

import "time"

type TicketStatus string

const (
	StatusOpen            TicketStatus = "open"
	StatusWaitingCustomer TicketStatus = "waiting_customer"
	StatusEscalated       TicketStatus = "escalated"
	StatusClosed          TicketStatus = "closed"
)

type Ticket struct {
	ID                int64        `json:"id"`
	CustomerID        int64        `json:"customer_id"`
	AgentID           *int64       `json:"agent_id"`
	Subject           string       `json:"subject"`
	Status            TicketStatus `json:"status" db:",default"`
	LastCustomerMsgAt time.Time    `json:"last_customer_msg_at"`
	ClosedAt          *time.Time   `json:"closed_at"`
	CreatedAt         time.Time    `json:"created_at"`
	UpdatedAt         time.Time    `json:"updated_at"`

	Customer *User     `json:"customer,omitzero" model:"belongs_to"`
	Agent    *User     `json:"agent,omitzero" model:"belongs_to"`
	Comments []Comment `json:"comments,omitzero" model:"has_many"`
}

// StatusAfterReply diz para onde o ticket vai quando alguém responde.
// Atendente responde → aguarda o cliente. Cliente responde → volta a ficar aberto,
// exceto se já estiver escalado, que só sai desse estado com resposta do atendente.
func StatusAfterReply(current TicketStatus, byAgent bool) TicketStatus {
	switch {
	case current == StatusClosed:
		return StatusClosed
	case byAgent:
		return StatusWaitingCustomer
	case current == StatusEscalated:
		return StatusEscalated
	default:
		return StatusOpen
	}
}

// EscalationWindow é quanto um ticket aberto pode ficar sem resposta do atendente.
const EscalationWindow = 24 * time.Hour

// ShouldEscalate: ticket aberto cuja última mensagem do cliente passou da janela sem resposta do atendente.
func ShouldEscalate(t Ticket, now time.Time) bool {
	return t.Status == StatusOpen && !now.Before(t.LastCustomerMsgAt.Add(EscalationWindow))
}
