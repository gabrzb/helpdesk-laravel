package actions

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"
	"go.laravel.com/workflow"

	"app/events"
	"app/mails"
	"app/models"
	"app/workflows"
)

// OpenTicket cria o ticket e a primeira mensagem na mesma transação.
func OpenTicket(ctx context.Context, customer *models.User, subject, body string, files []*web.Upload) (models.Ticket, error) {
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

		if err := attach(ctx, comment.ID, files); err != nil {
			return err
		}

		if err := startEscalationClock(ctx, &ticket); err != nil {
			return err
		}

		return broadcastUpdate(ctx, &ticket)
	})

	return ticket, err
}

// Reply registra a resposta e move o status do ticket. O primeiro atendente que responde assume o ticket.
func Reply(ctx context.Context, ticket *models.Ticket, author *models.User, body string, files []*web.Upload) (models.Comment, error) {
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

		if err := attach(ctx, comment.ID, files); err != nil {
			return err
		}

		if err := model.Update(ctx, ticket, values); err != nil {
			return fmt.Errorf("atualizar ticket %d: %w", ticket.ID, err)
		}

		if author.IsAgent() {
			if err := notifyCustomer(ctx, ticket, author, body); err != nil {
				return err
			}
		}

		if ticket.Status == models.StatusOpen {
			if err := startEscalationClock(ctx, ticket); err != nil {
				return err
			}
		}

		return broadcastUpdate(ctx, ticket)
	})

	return comment, err
}

// O e-mail entra na fila com o ctx da transação, então só sai se o commit acontecer.
func notifyCustomer(ctx context.Context, ticket *models.Ticket, agent *models.User, body string) error {
	customer, err := model.Find[models.User](ctx, ticket.CustomerID)
	if err != nil {
		return fmt.Errorf("carregar cliente do ticket %d: %w", ticket.ID, err)
	}

	return mail.To(customer).Queue(ctx, mails.TicketReplied{
		TicketID:     ticket.ID,
		Subject:      ticket.Subject,
		CustomerName: customer.Name,
		AgentName:    agent.Name,
		Body:         body,
	})
}

func AssignTicket(ctx context.Context, ticket *models.Ticket, agent *models.User) error {
	return updateAndBroadcast(ctx, ticket, db.Values{"agent_id": agent.ID})
}

func CloseTicket(ctx context.Context, ticket *models.Ticket) error {
	return updateAndBroadcast(ctx, ticket, db.Values{"status": models.StatusClosed, "closed_at": date.Now(ctx)})
}

func updateAndBroadcast(ctx context.Context, ticket *models.Ticket, values db.Values) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, ticket, values); err != nil {
			return fmt.Errorf("atualizar ticket %d: %w", ticket.ID, err)
		}

		return broadcastUpdate(ctx, ticket)
	})
}

// Disparado com o ctx da transação, o broadcast só sai depois do commit.
func broadcastUpdate(ctx context.Context, ticket *models.Ticket) error {
	return event.Dispatch(ctx, events.TicketUpdated{TicketID: ticket.ID, Status: ticket.Status})
}

// attach guarda os arquivos no disco privado com nome gerado pelo servidor.
// shortcut: se a transação falhar depois do Store, o arquivo fica órfão no disco; limpar com um job se virar problema.
func attach(ctx context.Context, commentID int64, files []*web.Upload) error {
	for _, file := range files {
		path, err := file.Store(ctx, storage.Use("local"), "attachments")
		if err != nil {
			return fmt.Errorf("guardar anexo: %w", err)
		}

		attachment := models.Attachment{
			CommentID:    commentID,
			Path:         path,
			OriginalName: file.Name,
			Mime:         file.ContentType(),
			Size:         file.Size,
		}
		if err := model.Create(ctx, &attachment); err != nil {
			return fmt.Errorf("registrar anexo: %w", err)
		}
	}

	return nil
}

// Uma execução por mensagem do cliente: a chave inclui o horário da mensagem.
// shortcut: fechar o ticket não cancela a execução; ela acorda, vê o ticket fechado e não faz nada. Guardar o RunID se o volume de execuções órfãs incomodar.
func startEscalationClock(ctx context.Context, ticket *models.Ticket) error {
	key := fmt.Sprintf("ticket-escalation:%d:%d", ticket.ID, ticket.LastCustomerMsgAt.UnixMicro())

	_, err := workflow.StartOnce(ctx, key, workflows.TicketEscalation{TicketID: ticket.ID})

	return err
}
