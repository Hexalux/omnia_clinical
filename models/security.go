package models

import "time"

type TenantModule struct {
	ID        int64      `json:"id"`
	TenantID  int64      `json:"tenant_id"`
	ModuleKey string     `json:"module_key"`
	Enabled   bool       `json:"enabled" db:",default"`
	ExpiresAt *time.Time `json:"expires_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

func (m TenantModule) IsActiveAt(now time.Time) bool {
	if !m.Enabled {
		return false
	}
	return m.ExpiresAt == nil || m.ExpiresAt.After(now)
}

type UserPermission struct {
	ID         int64     `json:"id"`
	UserID     int64     `json:"user_id"`
	Permission string    `json:"permission"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
