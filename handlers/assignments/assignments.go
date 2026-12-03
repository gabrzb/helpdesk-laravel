package assignments

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/policies"
)

// Store faz o atendente logado assumir o ticket.
func Store(r *web.Request) *web.Response {
	ticket, err := model.FromRoute[models.Ticket](r, "ticket")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.AssignTicket(&ticket)); err != nil {
		return web.Fail(err)
	}

	if err := actions.AssignTicket(r, &ticket, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}

	if r.ExpectsJSON() {
		return web.JSON(ticket)
	}

	return web.RedirectRoute("tickets.show", "ticket", ticket.ID)
}
