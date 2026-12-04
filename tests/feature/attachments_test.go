package feature_test

import (
	"bytes"
	"fmt"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestCustomerAttachesAnImageToAReply(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	ticket := client.Create(factories.Ticket)

	client.ActingAs(ticket.Customer).
		Upload(ticketPath(ticket, "/comments"), url.Values{"body": {"Segue print."}}, webtest.FakeImage("attachments", "erro.png", 32, 32)).
		AssertRedirect(ticketPath(ticket, ""))

	attachment, err := model.Query[models.Attachment]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if attachment.OriginalName != "erro.png" || attachment.Mime != "image/png" {
		t.Fatalf("attachment = %+v", attachment)
	}
	client.Disk("local").AssertExists(attachment.Path)
}

func TestExecutableAttachmentIsRejected(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	ticket := client.Create(factories.Ticket)
	exe := webtest.File{Field: "attachments", Name: "nota.pdf", Content: []byte("MZ\x90\x00\x03\x00\x00\x00\x04\x00\x00\x00\xff\xff")}

	client.ActingAs(ticket.Customer).
		Upload("/api"+ticketPath(ticket, "/comments"), url.Values{"body": {"x"}}, exe).
		AssertUnprocessable()

	client.AssertDatabaseCount("comments", 0)
}

func TestOversizedAttachmentIsRejected(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	ticket := client.Create(factories.Ticket)

	client.ActingAs(ticket.Customer).
		Upload(ticketPath(ticket, "/comments"), url.Values{"body": {"x"}}, webtest.FakeFile("attachments", "grande.pdf", 6000)).
		AssertInvalid("attachments.0")
}

func TestOnlyPeopleWhoSeeTheTicketDownloadItsAttachments(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	ticket := client.Create(factories.Ticket)
	agent := client.Create(factories.User.State(factories.Agent))
	stranger := client.Create(factories.User)

	client.ActingAs(ticket.Customer).
		Upload(ticketPath(ticket, "/comments"), url.Values{"body": {"anexo"}}, webtest.FakeImage("attachments", "erro.png", 8, 8))

	attachment, err := model.Query[models.Attachment]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	path := "/attachments/" + strconv.FormatInt(attachment.ID, 10)

	client.ActingAs(&stranger).Get(path).AssertNotFound()
	client.ActingAs(ticket.Customer).Get(path).AssertOK().AssertDownload("erro.png")
	client.ActingAs(&agent).Get(path).AssertOK()
	client.ActingAs(&stranger).Get("/storage/private/local/" + attachment.Path).AssertClientError()
}

func TestFiveFullSizeAttachmentsFitTheRequestLimit(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	ticket := client.Create(factories.Ticket)

	files := make([]webtest.File, 5)
	for i := range files {
		// Texto de verdade para passar na checagem de tipo; zeros não são detectados como TXT.
		content := bytes.Repeat([]byte("linha de log\n"), models.AttachmentMaxKB*1024/13)
		files[i] = webtest.File{Field: "attachments", Name: fmt.Sprintf("log-%d.txt", i), Content: content}
	}

	client.ActingAs(ticket.Customer).
		Upload(ticketPath(ticket, "/comments"), url.Values{"body": {"logs"}}, files...).
		AssertRedirect(ticketPath(ticket, ""))
}
