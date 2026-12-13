package support

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"
)

const (
	ModeRead      = "support_read"
	ModeWrite     = "support_write"
	MaxInactivity = 90 * time.Minute
	SessionKey    = "omnia_support_session_id"
)

var (
	AllowedDurations = []int{4, 24, 72, 168} // 4h, 24h, 72h, 7 días (nunca sin fecha de fin)
	ErrNoActiveGrant = errors.New("la clínica no tiene un permiso de soporte vigente")
	ErrSessionEnded  = errors.New("la sesión de soporte expiró o fue revocada por la clínica")
)

type ctxKey struct{}

type Grant struct {
	ID              int64      `json:"id" db:"id"`
	TenantID        int64      `json:"tenant_id" db:"tenant_id"`
	TenantName      string     `json:"tenant_name,omitempty" db:"tenant_name"`
	GrantedByUserID int64      `json:"granted_by_user_id" db:"granted_by_user_id"`
	GrantedByName   string     `json:"granted_by_name,omitempty" db:"granted_by_name"`
	Mode            string     `json:"mode" db:"mode"`
	DurationHours   int        `json:"duration_hours" db:"duration_hours"`
	TicketRef       *string    `json:"ticket_ref,omitempty" db:"ticket_ref"`
	Note            *string    `json:"note,omitempty" db:"note"`
	ExpiresAt       time.Time  `json:"expires_at" db:"expires_at"`
	RevokedAt       *time.Time `json:"revoked_at,omitempty" db:"revoked_at"`
	RevokedByUserID *int64     `json:"revoked_by_user_id,omitempty" db:"revoked_by_user_id"`
	CreatedAt       time.Time  `json:"created_at" db:"created_at"`
}

type Session struct {
	ID              int64      `json:"id" db:"id"`
	GrantID         int64      `json:"grant_id" db:"grant_id"`
	TenantID        int64      `json:"tenant_id" db:"tenant_id"`
	TenantName      string     `json:"tenant_name,omitempty" db:"tenant_name"`
	SupportUserID   int64      `json:"support_user_id" db:"support_user_id"`
	SupportUserName string     `json:"support_user_name,omitempty" db:"support_user_name"`
	Mode            string     `json:"mode" db:"mode"`
	Reason          string     `json:"reason" db:"reason"`
	MFAVerified     bool       `json:"mfa_verified" db:"mfa_verified"`
	IPAddress       *string    `json:"ip_address,omitempty" db:"ip_address"`
	StartedAt       time.Time  `json:"started_at" db:"started_at"`
	LastActivityAt  time.Time  `json:"last_activity_at" db:"last_activity_at"`
	ExpiresAt       time.Time  `json:"expires_at" db:"expires_at"`
	EndedAt         *time.Time `json:"ended_at,omitempty" db:"ended_at"`
	EndReason       *string    `json:"end_reason,omitempty" db:"end_reason"`
	ActionsCount    int        `json:"actions_count,omitempty" db:"actions_count"`
}

type SessionAction struct {
	ID           int64     `json:"id" db:"id"`
	Action       string    `json:"action" db:"action"`
	EntityType   *string   `json:"entity_type" db:"entity_type"`
	EntityID     *string   `json:"entity_id" db:"entity_id"`
	MetadataJSON *string   `json:"metadata_json" db:"metadata_json"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

type ActiveContext struct {
	SessionID     int64     `json:"session_id"`
	GrantID       int64     `json:"grant_id"`
	TenantID      int64     `json:"tenant_id"`
	TenantName    string    `json:"tenant_name"`
	SupportUserID int64     `json:"support_user_id"`
	Mode          string    `json:"mode"` // support_read | support_write
	Reason        string    `json:"reason"`
	ExpiresAt     time.Time `json:"expires_at"`
	RemainingMin  int       `json:"remaining_min"`
}

func WithContext(ctx context.Context, active *ActiveContext) context.Context {
	if active == nil {
		return ctx
	}
	return context.WithValue(ctx, ctxKey{}, active)
}

func FromContext(ctx context.Context) (*ActiveContext, bool) {
	if ctx == nil {
		return nil, false
	}
	a, ok := ctx.Value(ctxKey{}).(*ActiveContext)
	return a, ok && a != nil && a.SessionID > 0
}

func ValidateDuration(hours int) bool {
	return slices.Contains(AllowedDurations, hours)
}

func NormalizeMode(mode string) string {
	if strings.EqualFold(strings.TrimSpace(mode), ModeWrite) || strings.EqualFold(strings.TrimSpace(mode), "write") {
		return ModeWrite
	}
	return ModeRead
}

// IsBlockedRoute enforces the hard deny list for support sessions:
// billing/plans, users/passwords/MFA, bulk exports, tenant deletion,
// the support switch itself, and secrets (CSD, e.firma, API/OAuth/WhatsApp tokens).
func IsBlockedRoute(method, path, mode string) (bool, string) {
	p := strings.ToLower(strings.TrimSpace(path))
	m := strings.ToUpper(strings.TrimSpace(method))

	// Always allow exiting support mode and recording NOM-004/024 patient chart access reason.
	if p == "/soporte/salir" || p == "/soporte/expediente-acceso" || p == "/logout" {
		return false, ""
	}

	// Hard-blocked prefixes even with support_write:
	hardBlocked := []struct {
		prefix string
		reason string
	}{
		{"/facturacion", "Facturación y CFDI bloqueados en modo soporte."},
		{"/finanzas", "Finanzas y nómina bloqueados en modo soporte."},
		{"/administracion/usuarios", "Gestión de usuarios y contraseñas bloqueada en modo soporte."},
		{"/administracion/soporte", "El interruptor de soporte no puede modificarse en modo soporte."},
		{"/seguridad/soporte", "El interruptor de soporte no puede modificarse en modo soporte."},
		{"/seguridad/totp", "Configuración de MFA/2FA bloqueada en modo soporte."},
		{"/mfa", "Configuración de MFA/2FA bloqueada en modo soporte."},
		{"/profile", "Perfil y contraseñas bloqueados en modo soporte."},
		{"/password", "Cambio de contraseñas bloqueado en modo soporte."},
		{"/expediente/firma-avanzada", "Certificados e.firma y CSD bloqueados en modo soporte."},
		{"/agenda/google", "Credenciales OAuth de Google Calendar bloqueadas en modo soporte."},
		{"/admin", "Sal primero del modo soporte para volver a la consola de plataforma."},
	}
	for _, rule := range hardBlocked {
		if p == rule.prefix || strings.HasPrefix(p, rule.prefix+"/") {
			return true, rule.reason
		}
	}

	// Block bulk exports everywhere in support mode.
	if strings.Contains(p, "/export") || strings.Contains(p, "/imprimir") {
		return true, "Exportaciones e impresiones masivas bloqueadas en modo soporte."
	}

	// In support_read mode, block ALL mutating HTTP methods.
	if mode != ModeWrite && m != http.MethodGet && m != http.MethodHead && m != http.MethodOptions {
		return true, "Tu sesión de soporte es solo lectura; no se permiten modificaciones."
	}

	return false, ""
}

// IsPermissionAllowed evaluates granular permissions when operating inside a support session.
func IsPermissionAllowed(mode, permission string) bool {
	perm := strings.ToLower(strings.TrimSpace(permission))
	// Always forbidden permissions even in support_write:
	forbidden := []string{
		"facturacion.read", "facturacion.create", "facturacion.cancel",
		"finanzas.read", "finanzas.write", "nomina.approve",
		"seguridad.manage", "expediente.sign",
	}
	if slices.Contains(forbidden, perm) {
		return false
	}
	if strings.HasSuffix(perm, ".read") {
		return true
	}
	if mode == ModeWrite {
		return strings.HasSuffix(perm, ".write") || perm == "compras.receive"
	}
	return false
}

func CreateGrant(ctx context.Context, tenantID, grantedByUserID int64, mode string, durationHours int, ticketRef, note string) (Grant, error) {
	if !ValidateDuration(durationHours) {
		return Grant{}, errors.New("duración no válida; elige 4h, 24h, 72h o 7 días")
	}
	mode = NormalizeMode(mode)
	now := time.Now().UTC()
	expiresAt := now.Add(time.Duration(durationHours) * time.Hour)

	// Revoke any previous active grant for this tenant so only one is active at a time.
	_, _ = db.Exec(ctx,
		`update support_grants set revoked_at = ?, revoked_by_user_id = ?, updated_at = ?
		 where tenant_id = ? and revoked_at is null and expires_at > ?`,
		now, grantedByUserID, now, tenantID, now,
	)
	_, _ = db.Exec(ctx,
		`update support_sessions set ended_at = ?, end_reason = 'revoked', updated_at = ?
		 where tenant_id = ? and ended_at is null`,
		now, now, tenantID,
	)

	var tRef, noteVal any
	if strings.TrimSpace(ticketRef) != "" {
		tRef = strings.TrimSpace(ticketRef)
	}
	if strings.TrimSpace(note) != "" {
		noteVal = strings.TrimSpace(note)
	}

	_, err := db.Exec(ctx,
		`insert into support_grants
		 (tenant_id, granted_by_user_id, mode, duration_hours, ticket_ref, note, expires_at, created_at, updated_at)
		 values (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		tenantID, grantedByUserID, mode, durationHours, tRef, noteVal, expiresAt, now, now,
	)
	if err != nil {
		return Grant{}, err
	}
	g, err := ActiveGrantForTenant(ctx, tenantID)
	if err != nil || g == nil {
		return Grant{}, err
	}
	return *g, nil
}

func RevokeActiveGrant(ctx context.Context, tenantID, revokedByUserID int64) error {
	now := time.Now().UTC()
	if _, err := db.Exec(ctx,
		`update support_grants set revoked_at = ?, revoked_by_user_id = ?, updated_at = ?
		 where tenant_id = ? and revoked_at is null and expires_at > ?`,
		now, revokedByUserID, now, tenantID, now,
	); err != nil {
		return err
	}
	_, err := db.Exec(ctx,
		`update support_sessions set ended_at = ?, end_reason = 'revoked', updated_at = ?
		 where tenant_id = ? and ended_at is null`,
		now, now, tenantID,
	)
	return err
}

func ActiveGrantForTenant(ctx context.Context, tenantID int64) (*Grant, error) {
	now := time.Now().UTC()
	row, err := db.SelectOne[Grant](ctx,
		`select sg.id, sg.tenant_id, coalesce(t.name, '') as tenant_name, sg.granted_by_user_id,
		        coalesce(u.name, '') as granted_by_name, sg.mode, sg.duration_hours,
		        sg.ticket_ref, sg.note, sg.expires_at, sg.revoked_at, sg.revoked_by_user_id, sg.created_at
		 from support_grants sg
		 left join tenants t on t.id = sg.tenant_id
		 left join users u on u.id = sg.granted_by_user_id
		 where sg.tenant_id = ? and sg.revoked_at is null and sg.expires_at > ?
		 order by sg.id desc limit 1`,
		tenantID, now,
	)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	return &row, nil
}

func ListAdminGrants(ctx context.Context, limit int) ([]Grant, error) {
	if limit <= 0 {
		limit = 50
	}
	return db.Select[Grant](ctx,
		`select sg.id, sg.tenant_id, coalesce(t.name, '') as tenant_name, sg.granted_by_user_id,
		        coalesce(u.name, '') as granted_by_name, sg.mode, sg.duration_hours,
		        sg.ticket_ref, sg.note, sg.expires_at, sg.revoked_at, sg.revoked_by_user_id, sg.created_at
		 from support_grants sg
		 left join tenants t on t.id = sg.tenant_id
		 left join users u on u.id = sg.granted_by_user_id
		 order by (case when sg.revoked_at is null and sg.expires_at > now() then 0 else 1 end) asc, sg.created_at desc
		 limit ?`,
		limit,
	)
}

func StartSession(ctx context.Context, tenantID, supportUserID int64, reason string, mfaVerified bool, ip, userAgent string) (Session, error) {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return Session{}, errors.New("debes indicar el motivo o número de ticket para iniciar soporte")
	}
	grant, err := ActiveGrantForTenant(ctx, tenantID)
	if err != nil {
		return Session{}, err
	}
	if grant == nil {
		return Session{}, ErrNoActiveGrant
	}
	now := time.Now().UTC()
	if len(userAgent) > 500 {
		userAgent = userAgent[:500]
	}

	// End any previous open session for this support user.
	_, _ = db.Exec(ctx,
		`update support_sessions set ended_at = ?, end_reason = 'manual', updated_at = ?
		 where support_user_id = ? and ended_at is null`,
		now, now, supportUserID,
	)

	_, err = db.Exec(ctx,
		`insert into support_sessions
		 (grant_id, tenant_id, support_user_id, mode, reason, mfa_verified, ip_address, user_agent,
		  started_at, last_activity_at, expires_at, created_at, updated_at)
		 values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		grant.ID, tenantID, supportUserID, grant.Mode, reason, mfaVerified,
		strings.TrimSpace(ip), strings.TrimSpace(userAgent), now, now, grant.ExpiresAt, now, now,
	)
	if err != nil {
		return Session{}, err
	}

	row, err := db.SelectOne[Session](ctx,
		`select ss.id, ss.grant_id, ss.tenant_id, coalesce(t.name, '') as tenant_name,
		        ss.support_user_id, coalesce(u.name, '') as support_user_name,
		        ss.mode, ss.reason, ss.mfa_verified, ss.ip_address,
		        ss.started_at, ss.last_activity_at, ss.expires_at, ss.ended_at, ss.end_reason
		 from support_sessions ss
		 left join tenants t on t.id = ss.tenant_id
		 left join users u on u.id = ss.support_user_id
		 where ss.support_user_id = ? and ss.ended_at is null
		 order by ss.id desc limit 1`,
		supportUserID,
	)
	return row, err
}

// ValidateActiveSession verifies on EVERY request that the session is open,
// the grant has not been revoked or expired, and inactivity is <= 90 minutes.
func ValidateActiveSession(ctx context.Context, sessionID, supportUserID int64) (*ActiveContext, error) {
	if sessionID <= 0 || supportUserID <= 0 {
		return nil, ErrSessionEnded
	}
	sess, err := db.SelectOne[Session](ctx,
		`select ss.id, ss.grant_id, ss.tenant_id, coalesce(t.name, '') as tenant_name,
		        ss.support_user_id, coalesce(u.name, '') as support_user_name,
		        ss.mode, ss.reason, ss.mfa_verified, ss.ip_address,
		        ss.started_at, ss.last_activity_at, ss.expires_at, ss.ended_at, ss.end_reason
		 from support_sessions ss
		 left join tenants t on t.id = ss.tenant_id
		 left join users u on u.id = ss.support_user_id
		 where ss.id = ? and ss.support_user_id = ? limit 1`,
		sessionID, supportUserID,
	)
	if err != nil || sess.EndedAt != nil {
		return nil, ErrSessionEnded
	}

	now := time.Now().UTC()
	if now.Sub(sess.LastActivityAt) > MaxInactivity {
		_ = EndSession(ctx, sessionID, supportUserID, "inactivity")
		return nil, ErrSessionEnded
	}

	grant, err := ActiveGrantForTenant(ctx, sess.TenantID)
	if err != nil || grant == nil || grant.ID != sess.GrantID {
		_ = EndSession(ctx, sessionID, supportUserID, "revoked")
		return nil, ErrSessionEnded
	}

	if now.After(grant.ExpiresAt) {
		_ = EndSession(ctx, sessionID, supportUserID, "expired")
		return nil, ErrSessionEnded
	}

	// Touch last_activity_at cleanly inside a savepoint.
	_ = db.Transaction(ctx, func(txCtx context.Context) error {
		_, uerr := db.Exec(txCtx, `update support_sessions set last_activity_at = ?, updated_at = ? where id = ?`, now, now, sessionID)
		return uerr
	})

	remMin := int(time.Until(grant.ExpiresAt).Minutes())
	if remMin < 1 {
		remMin = 1
	}
	return &ActiveContext{
		SessionID:     sess.ID,
		GrantID:       sess.GrantID,
		TenantID:      sess.TenantID,
		TenantName:    sess.TenantName,
		SupportUserID: sess.SupportUserID,
		Mode:          grant.Mode,
		Reason:        sess.Reason,
		ExpiresAt:     grant.ExpiresAt,
		RemainingMin:  remMin,
	}, nil
}

func EndSession(ctx context.Context, sessionID, supportUserID int64, endReason string) error {
	if endReason == "" {
		endReason = "manual"
	}
	now := time.Now().UTC()
	return db.Transaction(ctx, func(txCtx context.Context) error {
		_, err := db.Exec(txCtx,
			`update support_sessions set ended_at = ?, end_reason = ?, updated_at = ?
			 where id = ? and support_user_id = ? and ended_at is null`,
			now, endReason, now, sessionID, supportUserID,
		)
		return err
	})
}

func ListSessionsForTenant(ctx context.Context, tenantID int64, limit int) ([]Session, error) {
	if limit <= 0 {
		limit = 20
	}
	return db.Select[Session](ctx,
		`select ss.id, ss.grant_id, ss.tenant_id, coalesce(t.name, '') as tenant_name,
		        ss.support_user_id, coalesce(u.name, '') as support_user_name,
		        ss.mode, ss.reason, ss.mfa_verified, ss.ip_address,
		        ss.started_at, ss.last_activity_at, ss.expires_at, ss.ended_at, ss.end_reason,
		        (select count(*)::int from audit_logs al where al.support_session_id = ss.id) as actions_count
		 from support_sessions ss
		 left join tenants t on t.id = ss.tenant_id
		 left join users u on u.id = ss.support_user_id
		 where ss.tenant_id = ?
		 order by ss.started_at desc limit ?`,
		tenantID, limit,
	)
}

func ListSessionActions(ctx context.Context, tenantID, sessionID int64, limit int) ([]SessionAction, error) {
	if limit <= 0 {
		limit = 50
	}
	return db.Select[SessionAction](ctx,
		`select id, action, entity_type, entity_id, metadata_json, created_at
		 from audit_logs
		 where tenant_id = ? and support_session_id = ?
		 order by created_at desc limit ?`,
		tenantID, sessionID, limit,
	)
}

func HasPatientAccess(ctx context.Context, sessionID, pacienteID int64) bool {
	type countRow struct {
		C int `db:"c"`
	}
	row, err := db.SelectOne[countRow](ctx,
		`select count(*) as c from support_patient_accesses where support_session_id = ? and paciente_id = ?`,
		sessionID, pacienteID,
	)
	return err == nil && row.C > 0
}

func RecordPatientAccess(ctx context.Context, sessionID, tenantID, supportUserID, pacienteID int64, reason, ip string) error {
	reason = strings.TrimSpace(reason)
	if len(reason) < 8 {
		return errors.New("indica un motivo clínico/técnico claro (mínimo 8 caracteres) conforme a la NOM-004/NOM-024")
	}
	now := time.Now().UTC()
	return db.Transaction(ctx, func(txCtx context.Context) error {
		_, err := db.Exec(txCtx,
			`insert into support_patient_accesses
			 (support_session_id, tenant_id, support_user_id, paciente_id, reason, ip_address, accessed_at, created_at, updated_at)
			 values (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			sessionID, tenantID, supportUserID, pacienteID, reason, strings.TrimSpace(ip), now, now, now,
		)
		return err
	})
}

// MaskName masks patient full names in list views during support mode (e.g. "Juan Pérez" -> "J*** P***").
func MaskName(raw string) string {
	parts := strings.Fields(strings.TrimSpace(raw))
	if len(parts) == 0 {
		return "Paciente enmascarado"
	}
	masked := make([]string, 0, len(parts))
	for _, p := range parts {
		runes := []rune(p)
		if len(runes) <= 1 {
			masked = append(masked, "*")
		} else {
			masked = append(masked, string(runes[0])+"***")
		}
	}
	return strings.Join(masked, " ")
}

func MaskPhone(raw *string) *string {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil
	}
	s := strings.TrimSpace(*raw)
	if len(s) <= 4 {
		v := "****"
		return &v
	}
	v := fmt.Sprintf("******%s", s[len(s)-4:])
	return &v
}
