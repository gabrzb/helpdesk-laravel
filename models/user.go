package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/mail"
)

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Role            Role       `json:"role" db:",default"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	APIToken        *string    `json:"-" db:"api_token"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type Role string

const (
	RoleCustomer Role = "customer"
	RoleAgent    Role = "agent"
)

func (u *User) IsAgent() bool {
	return u.Role == RoleAgent
}

func (u User) MailAddress() mail.Address {
	return mail.Addr(u.Email, u.Name)
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
