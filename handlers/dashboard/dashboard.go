package dashboard

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/events"
	"app/models"
	"app/policies"
)

// Show é o painel do atendente: a fila de tickets ainda não fechados, mais antigos primeiro.
func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewAgentDashboard()); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Agent/Dashboard", inertia.Props{
		"tickets": inertia.Lazy(queue).LiveOn(events.AgentsChannel, events.TicketUpdated{}),
	})
}

// shortcut: fila limitada a 200 tickets abertos; paginar se o volume passar disso.
func queue(ctx context.Context) ([]models.Ticket, error) {
	return model.Query[models.Ticket]().
		With("customer", "agent").
		WhereNe("status", models.StatusClosed).
		OrderBy("last_customer_msg_at").
		OrderBy("id").
		Limit(200).
		Get(ctx)
}
