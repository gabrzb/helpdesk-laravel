package dashboard

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

// Show é o painel do atendente: a fila de tickets ainda não fechados, mais antigos primeiro.
func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewAgentDashboard()); err != nil {
		return web.Fail(err)
	}

	tickets, err := model.Query[models.Ticket]().
		With("customer", "agent").
		WhereNe("status", models.StatusClosed).
		OrderBy("last_customer_msg_at").
		OrderBy("id").
		Limit(200).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Agent/Dashboard", inertia.Props{"tickets": tickets})
}
