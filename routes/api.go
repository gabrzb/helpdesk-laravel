package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/apitokens"
	"app/handlers/assignments"
	"app/handlers/attachments"
	"app/handlers/closures"
	"app/handlers/comments"
	"app/handlers/tickets"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Post("/tokens", apitokens.Store).Middleware(middleware.ThrottlePerMinute(5))

	route.Middleware(auth.Via(apitokens.User), auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/tickets", tickets.Index)
		route.Post("/tickets", tickets.Store).Middleware(middleware.ThrottlePerMinute(10)).Limits(uploadLimits)
		route.Get("/tickets/{ticket}", tickets.Show)
		route.Post("/tickets/{ticket}/comments", comments.Store).Middleware(middleware.ThrottlePerMinute(20)).Limits(uploadLimits)
		route.Post("/tickets/{ticket}/assignment", assignments.Store)
		route.Post("/tickets/{ticket}/closure", closures.Store)
		route.Get("/attachments/{attachment}", attachments.Show)
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
