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
