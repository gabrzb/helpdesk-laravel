package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/mail"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/mails"
	"app/tests"
)

func TestAgentReplyQueuesAnEmailToTheCustomer(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	ticket := client.Create(factories.Ticket)
	agent := client.Create(factories.User.State(factories.Agent))

	client.ActingAs(&agent).Post(ticketPath(ticket, "/comments"), url.Values{"body": {"Resolvido, pode testar?"}})

	emails.AssertQueued(func(m mails.TicketReplied, email mail.QueuedEmail) bool {
		return m.TicketID == ticket.ID && m.Body == "Resolvido, pode testar?" && email.HasTo(ticket.Customer.Email)
	})
}

func TestCustomerReplySendsNoEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	ticket := client.Create(factories.Ticket)

	client.ActingAs(ticket.Customer).Post(ticketPath(ticket, "/comments"), url.Values{"body": {"Alguma novidade?"}})

	emails.AssertNothingSent()
}
