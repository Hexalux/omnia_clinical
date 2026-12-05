package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type User struct {
	ID              int64      `json:"id"`
	TenantID        *int64     `json:"tenant_id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	Role            string     `json:"role" db:",default"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	TOTPSecret      *string    `json:"-"`
	TOTPConfirmedAt *time.Time `json:"totp_confirmed_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	Tenant *Tenant `json:"tenant,omitzero" model:"belongs_to"`
}

func (u *User) HasTOTP() bool {
	return u != nil && u.TOTPSecret != nil && *u.TOTPSecret != "" && u.TOTPConfirmedAt != nil
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
