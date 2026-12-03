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
		rule.Field(&f.Body, rule.Required, rule.Max(10000)),
		rule.Field(&f.Attachments, rule.Max(5), rule.Each(rule.Mimes(models.AttachmentTypes...), rule.Max(models.AttachmentMaxKB))),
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
