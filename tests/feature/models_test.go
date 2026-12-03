package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestFactoriesBuildATicketWithCommentsAndAttachments(t *testing.T) {
	client := tests.New(t)

	ticket := client.Create(factories.Ticket.Has("comments", 2, factories.Comment.Has("attachments", 1, factories.Attachment)))

	loaded, err := model.Query[models.Ticket]().With("comments.attachments", "customer").Find(client.Context(), ticket.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Comments) != 2 || len(loaded.Comments[0].Attachments) != 1 {
		t.Fatalf("got %d comments, want 2 with 1 attachment each", len(loaded.Comments))
	}
	if loaded.Customer == nil || loaded.Status != models.StatusOpen {
		t.Fatalf("customer=%v status=%q", loaded.Customer, loaded.Status)
	}
}

func TestDeletingATicketCascadesToCommentsAndAttachments(t *testing.T) {
	client := tests.New(t)
	ticket := client.Create(factories.Ticket.Has("comments", 1, factories.Comment.Has("attachments", 1, factories.Attachment)))

	if err := model.Delete(client.Context(), &ticket); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseMissing("comments", db.Values{"ticket_id": ticket.ID})
	client.AssertDatabaseCount("attachments", 0)
}

func TestNewUsersAreCustomers(t *testing.T) {
	client := tests.New(t)

	if u := client.Create(factories.User); u.Role != models.RoleCustomer {
		t.Fatalf("role = %q", u.Role)
	}
	if u := client.Create(factories.User.State(factories.Agent)); !u.IsAgent() {
		t.Fatalf("role = %q", u.Role)
	}
}
