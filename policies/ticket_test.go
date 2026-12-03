package policies

import (
	"testing"

	"app/models"
)

func TestTicketAbilities(t *testing.T) {
	customer := &models.User{ID: 1, Role: models.RoleCustomer}
	stranger := &models.User{ID: 2, Role: models.RoleCustomer}
	agent := &models.User{ID: 3, Role: models.RoleAgent}
	open := &models.Ticket{CustomerID: 1, Status: models.StatusOpen}
	closed := &models.Ticket{CustomerID: 1, Status: models.StatusClosed}

	cases := []struct {
		name    string
		user    *models.User
		check   func(*models.User) error
		allowed bool
	}{
		{"dono vê", customer, ViewTicket(open), true},
		{"outro cliente não vê", stranger, ViewTicket(open), false},
		{"atendente vê", agent, ViewTicket(open), true},
		{"dono comenta", customer, CommentOnTicket(open), true},
		{"outro cliente não comenta", stranger, CommentOnTicket(open), false},
		{"ninguém comenta fechado", agent, CommentOnTicket(closed), false},
		{"cliente cria", customer, CreateTicket(), true},
		{"atendente não cria", agent, CreateTicket(), false},
		{"atendente assume", agent, AssignTicket(open), true},
		{"cliente não assume", customer, AssignTicket(open), false},
		{"atendente fecha", agent, CloseTicket(open), true},
		{"cliente não fecha", customer, CloseTicket(open), false},
		{"não fecha duas vezes", agent, CloseTicket(closed), false},
		{"atendente acessa painel", agent, ViewAgentDashboard(), true},
		{"cliente não acessa painel", customer, ViewAgentDashboard(), false},
	}

	for _, c := range cases {
		if got := c.check(c.user) == nil; got != c.allowed {
			t.Errorf("%s: allowed = %v, want %v", c.name, got, c.allowed)
		}
	}
}
