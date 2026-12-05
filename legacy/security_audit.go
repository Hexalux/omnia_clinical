package legacy

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"go.laravel.com/db"
)

type DataAccessLogRecord struct {
	ID         int64     `json:"id" db:"id"`
	TenantID   int64     `json:"tenant_id" db:"tenant_id"`
	UserID     int64     `json:"user_id" db:"user_id"`
	Accion     string    `json:"accion" db:"accion"`
	Recurso    string    `json:"recurso" db:"recurso"`
	RecursoID  *int64    `json:"recurso_id" db:"recurso_id"`
	PacienteID *int64    `json:"paciente_id" db:"paciente_id"`
	Motivo     *string   `json:"motivo" db:"motivo"`
	IP         *string   `json:"ip" db:"ip"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

type BreakGlassRecord struct {
	ID         int64     `json:"id" db:"id"`
	TenantID   int64     `json:"tenant_id" db:"tenant_id"`
	UserID     int64     `json:"user_id" db:"user_id"`
	PacienteID int64     `json:"paciente_id" db:"paciente_id"`
	Motivo     string    `json:"motivo" db:"motivo"`
	ExpiresAt  time.Time `json:"expires_at" db:"expires_at"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

type RegisteredDeviceRecord struct {
	ID         int64      `json:"id" db:"id"`
	TenantID   int64      `json:"tenant_id" db:"tenant_id"`
	UserID     int64      `json:"user_id" db:"user_id"`
	DeviceUUID string     `json:"device_uuid" db:"device_uuid"`
	DeviceName string     `json:"device_name" db:"device_name"`
	Platform   *string    `json:"platform" db:"platform"`
	Status     *string    `json:"status" db:"status"`
	LastSeenAt *time.Time `json:"last_seen_at" db:"last_seen_at"`
}

type LogDataAccessInput struct {
	Accion     string `json:"accion"`
	Recurso    string `json:"recurso"`
	RecursoID  *int64 `json:"recurso_id,omitempty"`
	PacienteID *int64 `json:"paciente_id,omitempty"`
	Motivo     string `json:"motivo,omitempty"`
}

type BreakGlassInput struct {
	PacienteID      int64  `json:"paciente_id"`
	Motivo          string `json:"motivo"`
	DurationMinutes int    `json:"duration_minutes,omitempty"`
}

func LogDataAccess(ctx context.Context, tenantID, userID int64, ip, userAgent string, in LogDataAccessInput) (DataAccessLogRecord, error) {
	uaHash := ""
	if strings.TrimSpace(userAgent) != "" {
		sum := sha256.Sum256([]byte(userAgent))
		uaHash = hex.EncodeToString(sum[:])
	}
	var out DataAccessLogRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[DataAccessLogRecord](txCtx,
			`insert into security.data_access_log
			 (tenant_id, user_id, accion, recurso, recurso_id, paciente_id, motivo, ip, user_agent_hash, created_at)
			 values (?, ?, ?, ?, ?, ?, ?, ?, ?, now())
			 returning id, tenant_id, user_id, accion, recurso, recurso_id, paciente_id, motivo, ip, created_at`,
			tenantID, userID, strings.TrimSpace(in.Accion), strings.TrimSpace(in.Recurso),
			in.RecursoID, in.PacienteID, nullableStr(in.Motivo), nullableStr(ip), nullableStr(uaHash),
		)
		return qerr
	})
	return out, err
}

func ListDataAccessLogs(ctx context.Context, tenantID int64, limit int) ([]DataAccessLogRecord, error) {
	limit = clampLimit(limit, 50, 200)
	return SelectInTenant[DataAccessLogRecord](ctx, tenantID,
		`select id, tenant_id, user_id, accion, recurso, recurso_id, paciente_id, motivo, ip, created_at
		 from security.data_access_log where tenant_id = ? order by id desc limit ?`,
		tenantID, limit,
	)
}

func GrantBreakGlass(ctx context.Context, tenantID, userID int64, in BreakGlassInput) (BreakGlassRecord, error) {
	motivo := strings.TrimSpace(in.Motivo)
	if len(motivo) < 10 {
		return BreakGlassRecord{}, errors.New("motivo clínico obligatorio (mínimo 10 caracteres)")
	}
	mins := in.DurationMinutes
	if mins <= 0 {
		mins = 60
	}
	if mins > 240 {
		mins = 240
	}
	expiresAt := time.Now().UTC().Add(time.Duration(mins) * time.Minute)

	var out BreakGlassRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[BreakGlassRecord](txCtx,
			`insert into security.break_glass_accesses
			 (tenant_id, user_id, paciente_id, motivo, expires_at, created_at, updated_at)
			 values (?, ?, ?, ?, ?, now(), now())
			 returning id, tenant_id, user_id, paciente_id, motivo, expires_at, created_at`,
			tenantID, userID, in.PacienteID, motivo, expiresAt,
		)
		return qerr
	})
	return out, err
}

func ListBreakGlass(ctx context.Context, tenantID int64, limit int) ([]BreakGlassRecord, error) {
	limit = clampLimit(limit, 50, 200)
	return SelectInTenant[BreakGlassRecord](ctx, tenantID,
		`select id, tenant_id, user_id, paciente_id, motivo, expires_at, created_at
		 from security.break_glass_accesses where tenant_id = ? order by id desc limit ?`,
		tenantID, limit,
	)
}

func ListRegisteredDevices(ctx context.Context, tenantID int64, limit int) ([]RegisteredDeviceRecord, error) {
	limit = clampLimit(limit, 50, 200)
	return SelectInTenant[RegisteredDeviceRecord](ctx, tenantID,
		`select id, tenant_id, user_id, device_uuid, device_name, platform, status, last_seen_at
		 from security.registered_devices where tenant_id = ? order by id desc limit ?`,
		tenantID, limit,
	)
}
