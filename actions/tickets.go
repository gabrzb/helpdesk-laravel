package actions

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// OpenTicket cria o ticket e a primeira mensagem na mesma transação.
func OpenTicket(ctx context.Context, customer *models.User, subject, body string) (models.Ticket, error) {
	ticket := models.Ticket{
		CustomerID:        customer.ID,
		Subject:           subject,
		Status:            models.StatusOpen,
		LastCustomerMsgAt: date.Now(ctx),
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &ticket); err != nil {
			return fmt.Errorf("criar ticket: %w", err)
		}

		comment := models.Comment{TicketID: ticket.ID, UserID: customer.ID, Body: body}
		if err := model.Create(ctx, &comment); err != nil {
			return fmt.Errorf("criar primeira mensagem do ticket %d: %w", ticket.ID, err)
		}

		return nil
	})

	return ticket, err
}

// Reply registra a resposta e move o status do ticket. O primeiro atendente que responde assume o ticket.
func Reply(ctx context.Context, ticket *models.Ticket, author *models.User, body string) (models.Comment, error) {
	comment := models.Comment{TicketID: ticket.ID, UserID: author.ID, Body: body}

	values := db.Values{"status": models.StatusAfterReply(ticket.Status, author.IsAgent())}
	if author.IsAgent() && ticket.AgentID == nil {
		values["agent_id"] = author.ID
	}
	if !author.IsAgent() {
		values["last_customer_msg_at"] = date.Now(ctx)
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &comment); err != nil {
			return fmt.Errorf("criar resposta no ticket %d: %w", ticket.ID, err)
		}

		if err := model.Update(ctx, ticket, values); err != nil {
			return fmt.Errorf("atualizar ticket %d: %w", ticket.ID, err)
		}

		return nil
	})

	return comment, err
}

func AssignTicket(ctx context.Context, ticket *models.Ticket, agent *models.User) error {
	return model.Update(ctx, ticket, db.Values{"agent_id": agent.ID})
}

func CloseTicket(ctx context.Context, ticket *models.Ticket) error {
	return model.Update(ctx, ticket, db.Values{"status": models.StatusClosed, "closed_at": date.Now(ctx)})
}
