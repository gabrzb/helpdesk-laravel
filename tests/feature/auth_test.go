package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestGuestsAreRedirectedToLogin(t *testing.T) {
	client := tests.New(t)

	client.Get("/tickets").AssertRedirect("/login")
}

func TestGuestsGet401FromTheAPI(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/tickets").AssertUnauthorized()
}

func TestUsersCanLogInAndOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/tickets").
		AssertAuthenticatedAs(&user)

	client.Post("/logout", nil).AssertRedirect("/login").AssertGuest()
}

func TestWrongPasswordFailsLogin(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}}).
		AssertInvalid("email").
		AssertGuest()
}

func TestLoginIsThrottledAfterFiveFailures(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	bad := url.Values{"email": {user.Email}, "password": {"wrong"}}

	for range 5 {
		client.Post("/login", bad)
	}

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertGuest()
}

func TestCustomersCanRegister(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":                  {"Maria"},
		"email":                 {"Maria@Example.com"},
		"password":              {"s3nha-forte!"},
		"password_confirmation": {"s3nha-forte!"},
	}).AssertRedirect("/tickets").AssertAuthenticated()

	client.AssertDatabaseHas("users", db.Values{"email": "maria@example.com", "role": "customer"})
}

func TestRegistrationRejectsDuplicateEmail(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/register", url.Values{
		"name": {"X"}, "email": {user.Email},
		"password": {"s3nha-forte!"}, "password_confirmation": {"s3nha-forte!"},
	}).AssertInvalid("email")
}

func TestCustomerCannotSeeAnotherCustomersTicket(t *testing.T) {
	client := tests.New(t)
	other := client.Create(factories.User)
	ticket := client.Create(factories.Ticket)

	client.ActingAs(&other).Get("/tickets/" + strconv.FormatInt(ticket.ID, 10)).AssertNotFound()
}

func TestOwnerAndAgentCanSeeTheTicket(t *testing.T) {
	client := tests.New(t)
	ticket := client.Create(factories.Ticket)
	agent := client.Create(factories.User.State(factories.Agent))
	path := "/tickets/" + strconv.FormatInt(ticket.ID, 10)

	client.ActingAs(ticket.Customer).Get(path).AssertOK().AssertInertia("Tickets/Show")
	client.ActingAs(&agent).Get(path).AssertOK()
}

func TestCustomerCannotOpenTheAgentDashboard(t *testing.T) {
	client := tests.New(t)
	customer := client.Create(factories.User)
	agent := client.Create(factories.User.State(factories.Agent))

	client.ActingAs(&customer).Get("/agent").AssertForbidden()
	client.ActingAs(&agent).Get("/agent").AssertOK().AssertInertia("Agent/Dashboard")
}

func TestCustomerListsOnlyOwnTickets(t *testing.T) {
	client := tests.New(t)
	mine := client.Create(factories.Ticket)
	client.Create(factories.Ticket)

	client.ActingAs(mine.Customer).GetJSON("/tickets").AssertOK().AssertJSONCount("", 1)
}

func TestAPITokenAuthenticatesRequests(t *testing.T) {
	client := tests.New(t)
	ticket := client.Create(factories.Ticket)

	client.PostJSON("/api/tokens", map[string]string{"email": ticket.Customer.Email, "password": "wrong"}).AssertUnprocessable()

	token := client.PostJSON("/api/tokens", map[string]string{"email": ticket.Customer.Email, "password": "password"}).
		AssertCreated().
		JSON[map[string]string]()["token"]

	client.WithToken(token).GetJSON("/api/tickets").AssertOK().AssertJSONCount("", 1)
	client.WithToken("invalido").GetJSON("/api/tickets").AssertUnauthorized()
}

func TestAgentsLandOnTheQueueAfterLogin(t *testing.T) {
	client := tests.New(t)
	agent := client.Create(factories.User.State(factories.Agent))

	client.Post("/login", url.Values{"email": {agent.Email}, "password": {"password"}}).AssertRedirect("/agent")
}
