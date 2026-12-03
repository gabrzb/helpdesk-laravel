package models

import "time"

type Comment struct {
	ID        int64     `json:"id"`
	TicketID  int64     `json:"ticket_id"`
	UserID    int64     `json:"user_id"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Ticket      *Ticket      `json:"ticket,omitzero" model:"belongs_to"`
	User        *User        `json:"user,omitzero" model:"belongs_to"`
	Attachments []Attachment `json:"attachments,omitzero" model:"has_many"`
}
