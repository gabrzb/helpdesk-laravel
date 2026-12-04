package comments

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/policies"
)

type NewComment struct {
	Body        string        `json:"body"`
	Attachments []*web.Upload `json:"attachments"`
}

func (f *NewComment) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Body,
			rule.Required.Message("Escreva a resposta antes de enviar."),
			rule.Max(10000).Message("A resposta pode ter no máximo :max caracteres."),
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

func Store(r *web.Request) *web.Response {
	ticket, err := model.FromRoute[models.Ticket](r, "ticket")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.CommentOnTicket(&ticket)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NewComment]()
	if err != nil {
		return web.Fail(err)
	}

	comment, err := actions.Reply(r, &ticket, models.CurrentUser(r), form.Body, form.Attachments)
	if err != nil {
		return web.Fail(err)
	}

	if r.ExpectsJSON() {
		return web.Created(comment)
	}

	return web.RedirectRoute("tickets.show", "ticket", ticket.ID)
}
