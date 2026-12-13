package models

import "time"

type Branch struct {
	ID        int64     `json:"id"`
	TenantID  int64     `json:"tenant_id"`
	Name      string    `json:"name"`
	Code      string    `json:"code"`
	Address   *string   `json:"address"`
	Phone     *string   `json:"phone"`
	IsActive  bool      `json:"is_active" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CatalogItem struct {
	ID         int64     `json:"id"`
	TenantID   int64     `json:"tenant_id"`
	Category   string    `json:"category"`
	Code       string    `json:"code"`
	Name       string    `json:"name"`
	PriceCents int64     `json:"price_cents" db:",default"`
	IsActive   bool      `json:"is_active" db:",default"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type Appointment struct {
	ID           int64     `json:"id"`
	TenantID     int64     `json:"tenant_id"`
	BranchID     *int64    `json:"branch_id"`
	PatientName  string    `json:"patient_name"`
	PatientPhone *string   `json:"patient_phone"`
	DoctorUserID *int64    `json:"doctor_user_id"`
	StartsAt     time.Time `json:"starts_at"`
	EndsAt       time.Time `json:"ends_at"`
	Status       string    `json:"status" db:",default"`
	Reason       *string   `json:"reason"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type AuditLog struct {
	ID               int64     `json:"id"`
	TenantID         int64     `json:"tenant_id"`
	UserID           *int64    `json:"user_id"`
	SupportSessionID *int64    `json:"support_session_id,omitempty"`
	Action           string    `json:"action"`
	EntityType       string    `json:"entity_type"`
	EntityID         *string   `json:"entity_id"`
	MetadataJSON     *string   `json:"metadata_json"`
	IPAddress        *string   `json:"ip_address"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}
