package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/apitokens"
	"app/handlers/tickets"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Post("/tokens", apitokens.Store).Middleware(middleware.ThrottlePerMinute(5))

	route.Middleware(auth.Via(apitokens.User), auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/tickets", tickets.Index)
		route.Get("/tickets/{ticket}", tickets.Show)
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
