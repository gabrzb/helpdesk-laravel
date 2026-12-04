package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func ticketPath(t models.Ticket, suffix string) string {
	return "/tickets/" + strconv.FormatInt(t.ID, 10) + suffix
}

func TestCustomerOpensATicketWithItsFirstMessage(t *testing.T) {
	client := tests.New(t)
	customer := client.Create(factories.User)

	client.ActingAs(&customer).
		Post("/tickets", url.Values{"subject": {"Impressora parou"}, "body": {"Não imprime desde ontem."}}).
		AssertRedirectContains("/tickets/")

	ticket, err := model.Query[models.Ticket]().WhereEq("customer_id", customer.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if ticket.Status != models.StatusOpen {
		t.Fatalf("status = %q", ticket.Status)
	}
	client.AssertDatabaseHas("comments", db.Values{"ticket_id": ticket.ID, "user_id": customer.ID, "body": "Não imprime desde ontem."})
}

func TestEmptySubjectIsRejectedOnWebAndAPI(t *testing.T) {
	client := tests.New(t)
	customer := client.Create(factories.User)

	client.ActingAs(&customer).Post("/tickets", url.Values{"subject": {""}, "body": {"x"}}).AssertInvalid("subject")
	client.ActingAs(&customer).PostJSON("/api/tickets", map[string]string{"subject": "", "body": "x"}).
		AssertUnprocessable().
		AssertJSONPath("errors.subject.0", "Escreva um assunto para o chamado.")

	client.AssertDatabaseCount("tickets", 0)
}

func TestCustomerOpensATicketThroughTheAPI(t *testing.T) {
	client := tests.New(t)
	customer := client.Create(factories.User)

	client.ActingAs(&customer).PostJSON("/api/tickets", map[string]string{"subject": "Via API", "body": "corpo"}).
		AssertCreated().
		AssertJSONPath("subject", "Via API").
		AssertJSONPath("status", "open")
}

func TestAgentsCannotOpenTickets(t *testing.T) {
	client := tests.New(t)
	agent := client.Create(factories.User.State(factories.Agent))

	client.ActingAs(&agent).Post("/tickets", url.Values{"subject": {"x"}, "body": {"y"}}).AssertForbidden()
}

func TestAgentReplyAssignsAndWaitsForTheCustomer(t *testing.T) {
	client := tests.New(t)
	ticket := client.Create(factories.Ticket)
	agent := client.Create(factories.User.State(factories.Agent))

	client.ActingAs(&agent).Post(ticketPath(ticket, "/comments"), url.Values{"body": {"Já vou ver."}}).
		AssertRedirect(ticketPath(ticket, ""))

	client.AssertDatabaseHas("tickets", db.Values{"id": ticket.ID, "status": "waiting_customer", "agent_id": agent.ID})
}

func TestCustomerReplyReopensTheTicket(t *testing.T) {
	client := tests.New(t)
	ticket := client.Create(factories.Ticket.State(factories.WithStatus(models.StatusWaitingCustomer)))

	client.ActingAs(ticket.Customer).PostJSON("/api/tickets/"+strconv.FormatInt(ticket.ID, 10)+"/comments", map[string]string{"body": "Ainda não funciona."}).
		AssertCreated()

	client.AssertDatabaseHas("tickets", db.Values{"id": ticket.ID, "status": "open"})
}

func TestStrangerCannotCommentOnSomeoneElsesTicket(t *testing.T) {
	client := tests.New(t)
	ticket := client.Create(factories.Ticket)
	stranger := client.Create(factories.User)

	client.ActingAs(&stranger).Post(ticketPath(ticket, "/comments"), url.Values{"body": {"oi"}}).AssertNotFound()
	client.AssertDatabaseCount("comments", 0)
}

func TestNobodyCommentsOnAClosedTicket(t *testing.T) {
	client := tests.New(t)
	ticket := client.Create(factories.Ticket.State(factories.WithStatus(models.StatusClosed)))

	client.ActingAs(ticket.Customer).Post(ticketPath(ticket, "/comments"), url.Values{"body": {"oi"}}).AssertForbidden()
}

func TestAgentAssignsAndClosesATicket(t *testing.T) {
	client := tests.New(t)
	ticket := client.Create(factories.Ticket)
	agent := client.Create(factories.User.State(factories.Agent))

	client.ActingAs(ticket.Customer).Post(ticketPath(ticket, "/closure"), nil).AssertForbidden()
	client.ActingAs(ticket.Customer).Post(ticketPath(ticket, "/assignment"), nil).AssertForbidden()

	client.ActingAs(&agent).Post(ticketPath(ticket, "/assignment"), nil).AssertRedirect(ticketPath(ticket, ""))
	client.ActingAs(&agent).Post(ticketPath(ticket, "/closure"), nil).AssertRedirect(ticketPath(ticket, ""))

	closed, err := model.Find[models.Ticket](client.Context(), ticket.ID)
	if err != nil {
		t.Fatal(err)
	}
	if closed.Status != models.StatusClosed || closed.ClosedAt == nil || closed.AgentID == nil || *closed.AgentID != agent.ID {
		t.Fatalf("ticket = %+v", closed)
	}
}

func TestTicketPageShowsTheThread(t *testing.T) {
	client := tests.New(t)
	ticket := client.Create(factories.Ticket)
	client.Create(factories.Comment.For("ticket", ticket).For("user", *ticket.Customer))

	client.ActingAs(ticket.Customer).Get(ticketPath(ticket, "")).
		AssertInertia("Tickets/Show").
		AssertProp("ticket.subject", ticket.Subject).
		AssertProp("can.comment", true).
		AssertProp("can.close", false)
}
