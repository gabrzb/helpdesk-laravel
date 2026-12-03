package closures

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/policies"
)

// Store fecha o ticket.
func Store(r *web.Request) *web.Response {
	ticket, err := model.FromRoute[models.Ticket](r, "ticket")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.CloseTicket(&ticket)); err != nil {
		return web.Fail(err)
	}

	if err := actions.CloseTicket(r, &ticket); err != nil {
		return web.Fail(err)
	}

	if r.ExpectsJSON() {
		return web.JSON(ticket)
	}

	return web.RedirectRoute("tickets.show", "ticket", ticket.ID)
}
