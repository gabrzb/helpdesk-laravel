package tickets

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/models"
	"app/policies"
)

type NewTicket struct {
	Subject     string        `json:"subject"`
	Body        string        `json:"body"`
	Attachments []*web.Upload `json:"attachments"`
}

func (f *NewTicket) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Subject,
			rule.Required.Message("Escreva um assunto para o chamado."),
			rule.Max(255).Message("O assunto pode ter no máximo :max caracteres."),
		),
		rule.Field(&f.Body,
			rule.Required.Message("Conte o que aconteceu."),
			rule.Max(10000).Message("A descrição pode ter no máximo :max caracteres."),
		),
		rule.Field(&f.Attachments,
			rule.Max(5).Message("Envie no máximo 5 arquivos por mensagem."),
			rule.Each(
				rule.Mimes(models.AttachmentTypes...).Message("O arquivo :position não é PDF, imagem ou TXT."),
				rule.Max(models.AttachmentMaxKB).Message("O arquivo :position passa de 5 MB."),
			),
		),
	)
}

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

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.CreateTicket()); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Tickets/Create")
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.CreateTicket()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NewTicket]()
	if err != nil {
		return web.Fail(err)
	}

	ticket, err := actions.OpenTicket(r, models.CurrentUser(r), form.Subject, form.Body, form.Attachments)
	if err != nil {
		return web.Fail(err)
	}

	if r.ExpectsJSON() {
		return web.Created(ticket)
	}

	return web.RedirectRoute("tickets.show", "ticket", ticket.ID)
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
		"ticket": inertia.Always(ticket).LiveOn(events.TicketChannel(ticket.ID), events.TicketUpdated{}),
		"can":    inertia.Always(abilities(r, &ticket)).LiveOn(events.TicketChannel(ticket.ID), events.TicketUpdated{}),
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
