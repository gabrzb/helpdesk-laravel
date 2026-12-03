package attachments

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

// Show baixa o anexo, só para quem pode ver o ticket.
func Show(r *web.Request) *web.Response {
	attachment, err := model.FromRoute[models.Attachment](r, "attachment")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Load(r, &attachment, "comment.ticket"); err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ViewTicket(attachment.Comment.Ticket)); err != nil {
		return web.Fail(err)
	}

	return web.DiskDownload(storage.From(r).Disk("local"), attachment.Path, attachment.OriginalName)
}
