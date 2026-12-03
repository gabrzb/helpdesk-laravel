package models

import "testing"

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
