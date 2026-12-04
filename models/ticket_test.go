package models

import (
	"testing"
	"time"
)

func TestStatusAfterReply(t *testing.T) {
	cases := []struct {
		from    TicketStatus
		byAgent bool
		want    TicketStatus
	}{
		{StatusOpen, true, StatusWaitingCustomer},
		{StatusOpen, false, StatusOpen},
		{StatusWaitingCustomer, false, StatusOpen},
		{StatusWaitingCustomer, true, StatusWaitingCustomer},
		{StatusEscalated, true, StatusWaitingCustomer},
		{StatusEscalated, false, StatusEscalated},
		{StatusClosed, true, StatusClosed},
		{StatusClosed, false, StatusClosed},
	}

	for _, c := range cases {
		if got := StatusAfterReply(c.from, c.byAgent); got != c.want {
			t.Errorf("StatusAfterReply(%q, agent=%v) = %q, want %q", c.from, c.byAgent, got, c.want)
		}
	}
}

func TestShouldEscalate(t *testing.T) {
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	ticket := func(status TicketStatus, ago time.Duration) Ticket {
		return Ticket{Status: status, LastCustomerMsgAt: now.Add(-ago)}
	}

	cases := []struct {
		name   string
		ticket Ticket
		want   bool
	}{
		{"aberto há 24h", ticket(StatusOpen, 24*time.Hour), true},
		{"aberto há 30h", ticket(StatusOpen, 30*time.Hour), true},
		{"aberto há 23h59", ticket(StatusOpen, 24*time.Hour-time.Minute), false},
		{"aguardando cliente", ticket(StatusWaitingCustomer, 48*time.Hour), false},
		{"já escalado", ticket(StatusEscalated, 48*time.Hour), false},
		{"fechado", ticket(StatusClosed, 48*time.Hour), false},
	}

	for _, c := range cases {
		if got := ShouldEscalate(c.ticket, now); got != c.want {
			t.Errorf("%s: ShouldEscalate = %v, want %v", c.name, got, c.want)
		}
	}
}
