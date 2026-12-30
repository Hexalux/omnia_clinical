package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/mail"
)

type User struct {
	ID                     int64      `json:"id"`
	TenantID               *int64     `json:"tenant_id"`
	Name                   string     `json:"name"`
	Email                  string     `json:"email"`
	Role                   string     `json:"role" db:",default"`
	EmailVerifiedAt        *time.Time `json:"email_verified_at"`
	Password               string     `json:"-"`
	RememberToken          *string    `json:"-"`
	TOTPSecret             *string    `json:"-"`
	TOTPConfirmedAt        *time.Time `json:"totp_confirmed_at"`
	PasswordChangeRequired bool       `json:"password_change_required" db:",default"`
	Specialty              *string    `json:"specialty"`
	Subspecialty           *string    `json:"subspecialty"`
	CedulaProfesional      *string    `json:"cedula_profesional"`
	CedulaEspecialidad     *string    `json:"cedula_especialidad"`
	Universidad            *string    `json:"universidad"`
	PhotoURL               *string    `json:"photo_url"`
	CreatedAt              time.Time  `json:"created_at"`
	UpdatedAt              time.Time  `json:"updated_at"`

	Tenant *Tenant `json:"tenant,omitzero" model:"belongs_to"`
}

func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}

func (u *User) HasTOTP() bool {
	return u != nil && u.TOTPSecret != nil && *u.TOTPSecret != "" && u.TOTPConfirmedAt != nil
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

type TenantActivationToken struct {
	ID        int64      `json:"id"`
	UserID    int64      `json:"user_id"`
	Email     string     `json:"email"`
	TokenHash string     `json:"-"`
	ExpiresAt time.Time  `json:"expires_at"`
	UsedAt    *time.Time `json:"used_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}
