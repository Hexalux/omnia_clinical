package models

import "time"

type PersonalAccessToken struct {
	ID         int64      `json:"id"`
	UserID     int64      `json:"user_id"`
	TenantID   int64      `json:"tenant_id"`
	Name       string     `json:"name"`
	TokenHash  string     `json:"-"`
	ScopesJSON string     `json:"scopes_json"`
	LastUsedAt *time.Time `json:"last_used_at"`
	ExpiresAt  *time.Time `json:"expires_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

type AttendanceDevice struct {
	ID              int64      `json:"id"`
	TenantID        int64      `json:"tenant_id"`
	UUID            string     `json:"uuid"`
	Name            string     `json:"name"`
	Channel         string     `json:"channel"`
	FirmwareVersion *string    `json:"firmware_version"`
	LastSeenAt      *time.Time `json:"last_seen_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type AttendancePunch struct {
	ID           int64     `json:"id"`
	TenantID     int64     `json:"tenant_id"`
	EmployeeID   int64     `json:"employee_id"`
	Channel      string    `json:"channel"`
	EventType    string    `json:"event_type"`
	OperationID  string    `json:"operation_id"`
	OccurredAt   time.Time `json:"occurred_at"`
	DeviceUUID   *string   `json:"device_uuid"`
	PunchHash    string    `json:"punch_hash"`
	MetadataJSON *string   `json:"metadata_json"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type ClinicConnection struct {
	ID                   int64     `json:"id"`
	UUID                 string    `json:"uuid"`
	TenantID             int64     `json:"tenant_id"`
	Provider             string    `json:"provider"`
	CredentialsEncrypted string    `json:"-"`
	IsActive             bool      `json:"is_active" db:",default"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

type WebhookEvent struct {
	ID             int64     `json:"id"`
	TenantID       int64     `json:"tenant_id"`
	ConnectionUUID string    `json:"connection_uuid"`
	Provider       string    `json:"provider"`
	PayloadJSON    string    `json:"payload_json"`
	ReceivedAt     time.Time `json:"received_at"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type PrintAgent struct {
	ID               int64      `json:"id"`
	UUID             string     `json:"uuid"`
	TenantID         int64      `json:"tenant_id"`
	Name             string     `json:"name"`
	TokenHash        string     `json:"-"`
	CapabilitiesJSON *string    `json:"capabilities_json"`
	RevokedAt        *time.Time `json:"revoked_at"`
	LastSeenAt       *time.Time `json:"last_seen_at"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

type PrintJob struct {
	ID           int64     `json:"id"`
	UUID         string    `json:"uuid"`
	TenantID     int64     `json:"tenant_id"`
	AgentUUID    *string   `json:"agent_uuid"`
	State        string    `json:"state" db:",default"`
	LeaseToken   *string   `json:"lease_token"`
	PayloadJSON  string    `json:"payload_json"`
	RemoteID     *int      `json:"remote_id"`
	Confirmation *string   `json:"confirmation"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
