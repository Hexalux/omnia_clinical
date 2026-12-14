package models

import "time"

type Tenant struct {
	ID          int64     `json:"id"`
	OwnerUserID *int64    `json:"owner_user_id"`
	Name        string    `json:"name"`
	RFC         *string   `json:"rfc"`
	Email       *string   `json:"email"`
	Phone       *string   `json:"phone"`
	IsActive    bool      `json:"is_active" db:",default"`
	Estado      string    `json:"estado" db:",default"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (t *Tenant) IsDisabled() bool {
	return !t.IsActive || t.Estado == "deshabilitado" || t.Estado == "purgado"
}
