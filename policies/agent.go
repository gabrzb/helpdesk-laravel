package policies

import (
	"go.laravel.com/auth"

	"app/models"
)

func ViewAgentDashboard() auth.Ability[models.User] {
	return func(user *models.User) error {
		return auth.Allow(user.IsAgent())
	}
}
