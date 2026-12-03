package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Ticket = factory.New(func(fake *factory.Faker) models.Ticket {
	return models.Ticket{
		Subject:           fake.Sentence(),
		Status:            models.StatusOpen,
		LastCustomerMsgAt: fake.Now(),
	}
}).For("customer", User)

var Comment = factory.New(func(fake *factory.Faker) models.Comment {
	return models.Comment{Body: fake.Paragraph()}
}).For("ticket", Ticket).For("user", User)

var Attachment = factory.New(func(fake *factory.Faker) models.Attachment {
	return models.Attachment{
		Path:         "attachments/" + fake.UUID() + ".pdf",
		OriginalName: "documento.pdf",
		Mime:         "application/pdf",
		Size:         1024,
	}
}).For("comment", Comment)

func WithStatus(status models.TicketStatus) func(*factory.Faker, *models.Ticket) {
	return func(_ *factory.Faker, t *models.Ticket) {
		t.Status = status
	}
}
