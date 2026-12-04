package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/assignments"
	"app/handlers/attachments"
	"app/handlers/closures"
	"app/handlers/comments"
	"app/handlers/dashboard"
	"app/handlers/registrations"
	"app/handlers/sessions"
	"app/handlers/tickets"
	"app/models"
)

var uploadLimits = web.Limits{Uploads: models.AttachmentUploadLimit}

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", func(*web.Request) *web.Response {
		return web.RedirectRoute("dashboard")
	})

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
		route.Get("/register", registrations.Create).Name("register")
		route.Post("/register", registrations.Store).Middleware(middleware.ThrottlePerMinute(10))
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")

		route.Get("/tickets", tickets.Index).Name("dashboard")
		route.Get("/tickets/create", tickets.Create).Name("tickets.create")
		route.Post("/tickets", tickets.Store).Middleware(middleware.ThrottlePerMinute(10)).Limits(uploadLimits)
		route.Get("/tickets/{ticket}", tickets.Show).Name("tickets.show")
		route.Post("/tickets/{ticket}/comments", comments.Store).Middleware(middleware.ThrottlePerMinute(20)).Limits(uploadLimits)
		route.Post("/tickets/{ticket}/assignment", assignments.Store)
		route.Post("/tickets/{ticket}/closure", closures.Store)

		route.Get("/attachments/{attachment}", attachments.Show).Name("attachments.show")

		route.Get("/agent", dashboard.Show).Name("agent.dashboard")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
