package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/broadcasttest"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/events"
	"app/models"
	"app/tests"
)

func TestOpeningATicketBroadcastsToAgents(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	customer := client.Create(factories.User)

	client.ActingAs(&customer).Post("/tickets", url.Values{"subject": {"Sem internet"}, "body": {"Caiu tudo."}})

	broadcasts.AssertBroadcasted(func(e events.TicketUpdated, b broadcasttest.Broadcast) bool {
		return b.Channels[0] == events.AgentsChannel &&
			b.Channels[1] == events.TicketChannel(e.TicketID) &&
			b.Payload()["status"] == "open" &&
			len(b.Payload()) == 2
	})
}

func TestRepliesAssignmentsAndClosingBroadcast(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	ticket := client.Create(factories.Ticket)
	agent := client.Create(factories.User.State(factories.Agent))

	client.ActingAs(&agent).Post(ticketPath(ticket, "/comments"), url.Values{"body": {"oi"}})
	client.ActingAs(&agent).Post(ticketPath(ticket, "/assignment"), nil)
	client.ActingAs(&agent).Post(ticketPath(ticket, "/closure"), nil)

	broadcasts.AssertBroadcastedTimes[events.TicketUpdated](3)
	broadcasts.AssertBroadcasted(func(e events.TicketUpdated, _ broadcasttest.Broadcast) bool {
		return e.Status == "closed"
	})
}

func TestOnlyAgentsMaySubscribeToTheAgentsChannel(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"BROADCAST_CONNECTION": "reverb",
		"REVERB_APP_ID":        "test",
		"REVERB_APP_KEY":       "test-key",
		"REVERB_APP_SECRET":    "test-secret",
	}))
	customer := client.Create(factories.User)
	agent := client.Create(factories.User.State(factories.Agent))
	subscribe := url.Values{"socket_id": {"1234.5678"}, "channel_name": {"private-agents"}}

	client.ActingAs(&customer).Post("/broadcasting/auth", subscribe).AssertForbidden()
	client.ActingAs(&agent).Post("/broadcasting/auth", subscribe).AssertOK()
}

func TestOnlyPeopleWhoSeeTheTicketMaySubscribeToIt(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"BROADCAST_CONNECTION": "reverb",
		"REVERB_APP_ID":        "test",
		"REVERB_APP_KEY":       "test-key",
		"REVERB_APP_SECRET":    "test-secret",
	}))
	ticket := client.Create(factories.Ticket)
	stranger := client.Create(factories.User)
	subscribe := url.Values{"socket_id": {"1234.5678"}, "channel_name": {"private-tickets." + strconv.FormatInt(ticket.ID, 10)}}

	client.ActingAs(&stranger).Post("/broadcasting/auth", subscribe).AssertForbidden()
	client.ActingAs(ticket.Customer).Post("/broadcasting/auth", subscribe).AssertOK()
}

func TestAgentDashboardListsOpenTickets(t *testing.T) {
	client := tests.New(t)
	agent := client.Create(factories.User.State(factories.Agent))
	client.Create(factories.Ticket)
	client.Create(factories.Ticket.State(factories.WithStatus("closed")))

	tickets := client.ActingAs(&agent).Get("/agent").AssertInertia("Agent/Dashboard").Prop[[]models.Ticket]("tickets")
	if len(tickets) != 1 || tickets[0].Status != models.StatusOpen {
		t.Fatalf("tickets = %+v", tickets)
	}
}
