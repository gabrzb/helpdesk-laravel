package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

func Channels(channel *routing.Channels) {
	channel.Private("agents", func(r *web.Request) (bool, error) {
		return auth.Can(r, policies.ViewAgentDashboard())
	})

	channel.Private("tickets.{ticket}", func(r *web.Request) (bool, error) {
		ticket, err := model.FromRoute[models.Ticket](r, "ticket")
		if err != nil {
			return false, err
		}

		return auth.Can(r, policies.ViewTicket(&ticket))
	})
}
