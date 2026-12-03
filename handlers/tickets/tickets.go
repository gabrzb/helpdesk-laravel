package tickets

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

// shortcut: lista limitada a 100 tickets, sem paginação; paginar quando um cliente passar disso.
func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	query := model.Query[models.Ticket]().With("customer", "agent").OrderByDesc("updated_at").OrderByDesc("id").Limit(100)
	if !user.IsAgent() {
		query = query.WhereEq("customer_id", user.ID)
	}

	tickets, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	if r.ExpectsJSON() {
		return web.JSON(tickets)
	}

	return inertia.Render("Tickets/Index", inertia.Props{"tickets": tickets})
}

func Show(r *web.Request) *web.Response {
	ticket, err := model.FromRoute[models.Ticket](r, "ticket")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ViewTicket(&ticket)); err != nil {
		return web.Fail(err)
	}

	if err := loadThread(r, &ticket); err != nil {
		return web.Fail(err)
	}

	if r.ExpectsJSON() {
		return web.JSON(ticket)
	}

	return inertia.Render("Tickets/Show", inertia.Props{
		"ticket": ticket,
		"can":    abilities(r, &ticket),
	})
}

func loadThread(r *web.Request, ticket *models.Ticket) error {
	return model.Load(r, ticket, "customer", "agent", "comments.user", "comments.attachments")
}

func abilities(r *web.Request, ticket *models.Ticket) map[string]bool {
	comment, _ := auth.Can(r, policies.CommentOnTicket(ticket))
	assign, _ := auth.Can(r, policies.AssignTicket(ticket))
	closeTicket, _ := auth.Can(r, policies.CloseTicket(ticket))

	return map[string]bool{"comment": comment, "assign": assign, "close": closeTicket}
}
