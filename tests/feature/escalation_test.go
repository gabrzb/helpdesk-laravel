package feature_test

import (
	"context"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/broadcasttest"
	"go.laravel.com/model"
	"go.laravel.com/workflowtest"

	"app/database/factories"
	"app/events"
	"app/models"
	"app/tests"
	"app/workflows"
)

func TestOpeningATicketStartsTheEscalationClock(t *testing.T) {
	client := tests.New(t)
	started := workflowtest.New(client)
	customer := client.Create(factories.User)

	client.ActingAs(&customer).Post("/tickets", url.Values{"subject": {"Lento"}, "body": {"Tudo lento."}})

	started.AssertStarted(func(w workflows.TicketEscalation) bool { return w.TicketID != 0 })
}

func TestCustomerReplyRestartsTheClockButAgentReplyDoesNot(t *testing.T) {
	client := tests.New(t)
	started := workflowtest.New(client)
	ticket := client.Create(factories.Ticket.State(factories.WithStatus(models.StatusWaitingCustomer)))
	agent := client.Create(factories.User.State(factories.Agent))

	client.ActingAs(&agent).Post(ticketPath(ticket, "/comments"), url.Values{"body": {"Resposta"}})
	started.AssertNothingStarted()

	client.ActingAs(ticket.Customer).Post(ticketPath(ticket, "/comments"), url.Values{"body": {"Não resolveu"}})
	started.AssertStartedTimes[workflows.TicketEscalation](1)
}

func TestUnansweredTicketEscalatesAfter24Hours(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	ticket := client.Create(factories.Ticket)

	run := workflowtest.Start(client, workflows.TicketEscalation{TicketID: ticket.ID})
	run.AssertSleeping()

	client.Travel(24*time.Hour + time.Minute)
	run.Advance().AssertCompletedWith(true)

	assertStatus(t, client.Context(), ticket.ID, models.StatusEscalated)
	broadcasts.AssertBroadcasted(func(e events.TicketUpdated, _ broadcasttest.Broadcast) bool {
		return e.TicketID == ticket.ID && e.Status == models.StatusEscalated
	})
}

func TestAgentReplyInsideTheWindowPreventsEscalation(t *testing.T) {
	client := tests.New(t)
	ticket := client.Create(factories.Ticket)
	agent := client.Create(factories.User.State(factories.Agent))

	run := workflowtest.Start(client, workflows.TicketEscalation{TicketID: ticket.ID})

	client.Travel(2 * time.Hour)
	client.ActingAs(&agent).Post(ticketPath(ticket, "/comments"), url.Values{"body": {"Estou vendo"}})

	client.Travel(23 * time.Hour)
	run.Advance().AssertCompletedWith(false)

	assertStatus(t, client.Context(), ticket.ID, models.StatusWaitingCustomer)
}

func TestClosedTicketIsNotEscalated(t *testing.T) {
	client := tests.New(t)
	ticket := client.Create(factories.Ticket)
	agent := client.Create(factories.User.State(factories.Agent))

	run := workflowtest.Start(client, workflows.TicketEscalation{TicketID: ticket.ID})
	client.ActingAs(&agent).Post(ticketPath(ticket, "/closure"), nil)

	client.Travel(25 * time.Hour)
	run.Advance().AssertCompletedWith(false)

	assertStatus(t, client.Context(), ticket.ID, models.StatusClosed)
}

func TestEscalationStepIsIdempotent(t *testing.T) {
	client := tests.New(t)
	ticket := client.Create(factories.Ticket)
	client.Travel(25 * time.Hour)

	first, err := workflows.EscalateIfStale(client.Context(), ticket.ID)
	if err != nil {
		t.Fatal(err)
	}
	second, err := workflows.EscalateIfStale(client.Context(), ticket.ID)
	if err != nil {
		t.Fatal(err)
	}

	if !first || second {
		t.Fatalf("first=%v second=%v, want true then false", first, second)
	}
	assertStatus(t, client.Context(), ticket.ID, models.StatusEscalated)
}

func TestDeletedTicketFailsTheRunWithoutRetrying(t *testing.T) {
	client := tests.New(t)
	ticket := client.Create(factories.Ticket)
	run := workflowtest.Start(client, workflows.TicketEscalation{TicketID: ticket.ID})

	if err := model.Delete(client.Context(), &ticket); err != nil {
		t.Fatal(err)
	}

	client.Travel(25 * time.Hour)
	run.Advance().AssertFailed().AssertStepTries("escalar", 1)
}

func assertStatus(t *testing.T, ctx context.Context, id int64, want models.TicketStatus) {
	t.Helper()

	ticket, err := model.Find[models.Ticket](ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if ticket.Status != want {
		t.Fatalf("status = %q, want %q", ticket.Status, want)
	}
}
