package feature_test

import (
	"net/url"
	"testing"
	"time"

	"app/database/factories"
	"app/tests"
)

func TestLoginLocksAfterFiveWrongPasswords(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	wrong := url.Values{"email": {user.Email}, "password": {"errada"}}

	for range 5 {
		client.Post("/login", wrong).AssertInvalid("email")
	}

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertInvalid("email").
		AssertGuest()

	client.Travel(2 * time.Minute)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/tickets").
		AssertAuthenticatedAs(&user)
}

func TestTokenEndpointReturns429WhenHammered(t *testing.T) {
	client := tests.New(t)
	body := map[string]any{"email": "ninguem@example.com", "password": "x"}

	for range 5 {
		client.PostJSON("/api/tokens", body).AssertUnprocessable()
	}

	client.PostJSON("/api/tokens", body).AssertTooManyRequests()
}
