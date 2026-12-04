package workflows

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/workflow"

	"app/events"
	"app/models"
)

// TicketEscalation dorme a janela de escalonamento e escala o ticket se ninguém respondeu.
type TicketEscalation struct {
	TicketID int64 `json:"ticket_id"`
}

func (TicketEscalation) WorkflowName() string {
	return "tickets.escalation"
}

func (w TicketEscalation) Handle(run *workflow.Run) (bool, error) {
	if err := run.Sleep(models.EscalationWindow, workflow.Named("janela sem resposta")); err != nil {
		return false, err
	}

	return run.Step("escalar", w.escalate)
}

func (w TicketEscalation) escalate(ctx context.Context) (bool, error) {
	escalated, err := EscalateIfStale(ctx, w.TicketID)
	if db.IsNotFound(err) {
		return false, workflow.Fatal(err)
	}

	return escalated, err
}

// EscalateIfStale relê o ticket e escala só se a regra ainda vale; rodar duas vezes não muda nada.
func EscalateIfStale(ctx context.Context, ticketID int64) (bool, error) {
	escalated := false

	err := db.Transaction(ctx, func(ctx context.Context) error {
		ticket, err := model.Query[models.Ticket]().LockForUpdate().Find(ctx, ticketID)
		if err != nil {
			return fmt.Errorf("carregar ticket %d: %w", ticketID, err)
		}

		if !models.ShouldEscalate(ticket, date.Now(ctx)) {
			return nil
		}

		if err := model.Update(ctx, &ticket, db.Values{"status": models.StatusEscalated}); err != nil {
			return fmt.Errorf("escalar ticket %d: %w", ticketID, err)
		}
		escalated = true

		return event.Dispatch(ctx, events.TicketUpdated{TicketID: ticket.ID, Status: ticket.Status})
	})

	return escalated, err
}
