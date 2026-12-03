package policies

import (
	"go.laravel.com/auth"

	"app/models"
)

// Quem não pode ver o ticket recebe 404, para não revelar quais IDs existem.
func ViewTicket(ticket *models.Ticket) auth.Ability[models.User] {
	return func(user *models.User) error {
		if !canSee(user, ticket) {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}

func CommentOnTicket(ticket *models.Ticket) auth.Ability[models.User] {
	return func(user *models.User) error {
		if !canSee(user, ticket) {
			return auth.DenyAsNotFound()
		}

		return auth.Allow(ticket.Status != models.StatusClosed)
	}
}

func CreateTicket() auth.Ability[models.User] {
	return func(user *models.User) error {
		return auth.Allow(!user.IsAgent())
	}
}

func AssignTicket(ticket *models.Ticket) auth.Ability[models.User] {
	return func(user *models.User) error {
		if !canSee(user, ticket) {
			return auth.DenyAsNotFound()
		}

		return auth.Allow(user.IsAgent() && ticket.Status != models.StatusClosed)
	}
}

func CloseTicket(ticket *models.Ticket) auth.Ability[models.User] {
	return func(user *models.User) error {
		if !canSee(user, ticket) {
			return auth.DenyAsNotFound()
		}

		return auth.Allow(user.IsAgent() && ticket.Status != models.StatusClosed)
	}
}

func canSee(user *models.User, ticket *models.Ticket) bool {
	return user.IsAgent() || user.ID == ticket.CustomerID
}
