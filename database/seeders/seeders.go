package seeders

import (
	"context"

	laravel "go.laravel.com"

	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database},
}

// Senha de todos: "password".
func database(ctx context.Context) error {
	_, err := factories.User.State(factories.Agent).Create(ctx, func(u *models.User) {
		u.Name = "Ana Atendente"
		u.Email = "agent@example.com"
	})
	if err != nil {
		return err
	}

	customer, err := factories.User.Create(ctx, func(u *models.User) {
		u.Name = "Carlos Cliente"
		u.Email = "customer@example.com"
	})
	if err != nil {
		return err
	}

	_, err = factories.Ticket.For("customer", customer).
		Has("comments", 1, factories.Comment.For("user", customer)).
		CreateMany(ctx, 3)

	return err
}
