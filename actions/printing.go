package actions

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/db"

	"app/security"
	"app/tenancy"
)

const (
	PrintAgentFailoverWindow = 30 * time.Second
	PrintAgentOnlineWindow   = 90 * time.Second
)

var ClinicLocationKinds = []struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}{
	{Key: "consultorio", Label: "Consultorio"},
	{Key: "urgencias", Label: "Urgencias"},
	{Key: "hospitalizacion", Label: "Hospitalización"},
	{Key: "jefatura_enfermeria", Label: "Jefatura de Enfermeras"},
	{Key: "quirofano", Label: "Quirófano"},
	{Key: "farmacia", Label: "Farmacia"},
	{Key: "caja", Label: "Caja / Facturación"},
	{Key: "laboratorio", Label: "Laboratorio"},
	{Key: "imagenologia", Label: "Imagenología"},
	{Key: "recepcion", Label: "Recepción"},
}

type ClinicLocation struct {
	ID            int64     `json:"id" db:"id"`
	TenantID      int64     `json:"tenant_id" db:"tenant_id"`
	SucursalID    int64     `json:"sucursal_id" db:"sucursal_id"`
	ConsultorioID *int64    `json:"consultorio_id" db:"consultorio_id"`
	LocationCode  string    `json:"location_code" db:"location_code"`
	Kind          string    `json:"kind" db:"kind"`
	Name          string    `json:"name" db:"name"`
	Floor         *string   `json:"floor" db:"floor"`
	IsActive      bool      `json:"is_active" db:"is_active"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
}

type PrintAgent struct {
	ID               int64      `json:"id" db:"id"`
	TenantID         int64      `json:"tenant_id" db:"tenant_id"`
	SucursalID       int64      `json:"sucursal_id" db:"sucursal_id"`
	InstallationID   string     `json:"installation_id" db:"installation_id"`
	Name             string     `json:"name" db:"name"`
	Platform         string     `json:"platform" db:"platform"`
	Version          string     `json:"version" db:"version"`
	InstallType      string     `json:"install_type" db:"install_type"`
	CapabilitiesJSON string     `json:"capabilities_json" db:"capabilities_json"`
	LastSeenAt       *time.Time `json:"last_seen_at" db:"last_seen_at"`
	LastJobAt        *time.Time `json:"last_job_at" db:"last_job_at"`
	RevokedAt        *time.Time `json:"revoked_at" db:"revoked_at"`
	TelemetryStatus  string     `json:"telemetry_status" db:"-"`
	TenantName       string     `json:"tenant_name,omitempty" db:"tenant_name"`
}

type Printer struct {
	ID              int64     `json:"id" db:"id"`
	TenantID        int64     `json:"tenant_id" db:"tenant_id"`
	SucursalID      int64     `json:"sucursal_id" db:"sucursal_id"`
	LocationID      *int64    `json:"location_id" db:"location_id"`
	AssignedAgentID *int64    `json:"assigned_agent_id" db:"assigned_agent_id"`
	PrinterCode     string    `json:"printer_code" db:"printer_code"`
	Name            string    `json:"name" db:"name"`
	ConnectionType  string    `json:"connection_type" db:"connection_type"`
	TargetAddress   string    `json:"target_address" db:"target_address"`
	PaperFormat     string    `json:"paper_format" db:"paper_format"`
	Role            string    `json:"role" db:"role"`
	IsActive        bool      `json:"is_active" db:"is_active"`
	LocationName    *string   `json:"location_name,omitempty" db:"location_name"`
	LocationCode    *string   `json:"location_code,omitempty" db:"location_code"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
}

type PrintJob struct {
	ID               int64      `json:"id" db:"id"`
	TenantID         int64      `json:"tenant_id" db:"tenant_id"`
	SucursalID       int64      `json:"sucursal_id" db:"sucursal_id"`
	LocationID       *int64     `json:"location_id" db:"location_id"`
	PrinterID        *int64     `json:"printer_id" db:"printer_id"`
	DocumentType     string     `json:"document_type" db:"document_type"`
	DocumentRef      *string    `json:"document_ref" db:"document_ref"`
	Title            string     `json:"title" db:"title"`
	PayloadText      string     `json:"payload_text" db:"payload_text"`
	Status           string     `json:"status" db:"status"`
	Attempts         int        `json:"attempts" db:"attempts"`
	MaxAttempts      int        `json:"max_attempts" db:"max_attempts"`
	LastError        *string    `json:"last_error" db:"last_error"`
	ClaimedByAgentID *int64     `json:"claimed_by_agent_id" db:"claimed_by_agent_id"`
	ClaimedAt        *time.Time `json:"claimed_at" db:"claimed_at"`
	PrintedAt        *time.Time `json:"printed_at" db:"printed_at"`
	CancelledAt      *time.Time `json:"cancelled_at" db:"cancelled_at"`
	PrinterName      *string    `json:"printer_name,omitempty" db:"printer_name"`
	PrinterTarget    *string    `json:"printer_target,omitempty" db:"printer_target"`
	ConnectionType   *string    `json:"connection_type,omitempty" db:"connection_type"`
	LocationName     *string    `json:"location_name,omitempty" db:"location_name"`
	CreatedAt        time.Time  `json:"created_at" db:"created_at"`
}

type PrintAgentKeyRef struct {
	TenantID      int64     `json:"tenant_id" db:"tenant_id"`
	SucursalID    int64     `json:"sucursal_id" db:"sucursal_id"`
	LastRotatedAt time.Time `json:"last_rotated_at" db:"last_rotated_at"`
}

func ComputeAgentTelemetryStatus(agent PrintAgent, latestVersion string, now time.Time) string {
	if agent.RevokedAt != nil {
		return "revoked"
	}
	if agent.LastSeenAt == nil || now.Sub(*agent.LastSeenAt) > PrintAgentOnlineWindow {
		return "offline"
	}
	latest := strings.TrimPrefix(strings.TrimSpace(latestVersion), "v")
	cur := strings.TrimPrefix(strings.TrimSpace(agent.Version), "v")
	if latest != "" && cur != latest {
		return "online_outdated"
	}
	return "online_current"
}

func hashAgentToken(token string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(token)))
	return hex.EncodeToString(sum[:])
}

func randomCode(prefix string) string {
	b := make([]byte, 3)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%s-%s", prefix, strings.ToUpper(hex.EncodeToString(b)))
}

// --- Locations (Consultorios, Urgencias, Hospitalización, Jefatura de Enfermeras, etc.) ---

func ListClinicLocations(ctx context.Context, tenantID int64) ([]ClinicLocation, error) {
	var out []ClinicLocation
	err := tenancy.RunInTenant(ctx, tenantID, nil, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.Select[ClinicLocation](txCtx,
			`select id, tenant_id, sucursal_id, consultorio_id, location_code, kind, name, floor, is_active, created_at
			 from public.clinic_locations
			 where tenant_id = ?
			 order by sucursal_id asc, kind asc, name asc`,
			tenantID,
		)
		return qerr
	})
	if out == nil {
		out = []ClinicLocation{}
	}
	return out, err
}

func CreateClinicLocation(ctx context.Context, tenantID, sucursalID int64, consultorioID *int64, locationCode, kind, name, floor string) (ClinicLocation, error) {
	name = strings.TrimSpace(name)
	if tenantID <= 0 || name == "" {
		return ClinicLocation{}, errors.New("el nombre del área o consultorio es obligatorio")
	}
	code := strings.ToUpper(strings.TrimSpace(locationCode))
	if code == "" {
		code = randomCode("LOC")
	}
	kind = strings.ToLower(strings.TrimSpace(kind))
	if kind == "" {
		kind = "consultorio"
	}
	var out ClinicLocation
	err := tenancy.RunInTenant(ctx, tenantID, nil, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[ClinicLocation](txCtx,
			`insert into public.clinic_locations (tenant_id, sucursal_id, consultorio_id, location_code, kind, name, floor, is_active, created_at, updated_at)
			 values (?, ?, ?, ?, ?, ?, nullif(?, ''), true, now(), now())
			 returning id, tenant_id, sucursal_id, consultorio_id, location_code, kind, name, floor, is_active, created_at`,
			tenantID, sucursalID, consultorioID, code, kind, name, strings.TrimSpace(floor),
		)
		return qerr
	})
	return out, err
}

// --- Branch Print Agent Tokens (1 encrypted token per sucursal, rotatable) ---

func RotatePrintAgentKey(ctx context.Context, tenantID, sucursalID int64) (string, error) {
	if tenantID <= 0 || sucursalID < 0 {
		return "", errors.New("clínica o sucursal inválida")
	}
	raw := make([]byte, 24)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	plain := fmt.Sprintf("opa_%d_%d_%s", tenantID, sucursalID, hex.EncodeToString(raw))
	enc, err := security.EncryptVersioned(plain)
	if err != nil {
		return "", err
	}
	hash := hashAgentToken(plain)
	err = tenancy.RunInTenant(ctx, tenantID, nil, func(txCtx context.Context) error {
		_, qerr := db.Exec(txCtx,
			`insert into public.print_agent_keys (tenant_id, sucursal_id, key_hash, key_enc, last_rotated_at, created_at, updated_at)
			 values (?, ?, ?, ?, now(), now(), now())
			 on conflict (tenant_id, sucursal_id) do update set
			   key_hash = excluded.key_hash,
			   key_enc = excluded.key_enc,
			   last_rotated_at = now(),
			   updated_at = now()`,
			tenantID, sucursalID, hash, enc,
		)
		return qerr
	})
	if err != nil {
		return "", err
	}
	return plain, nil
}

func ListPrintAgentKeys(ctx context.Context, tenantID int64) ([]PrintAgentKeyRef, error) {
	var out []PrintAgentKeyRef
	err := tenancy.RunInTenant(ctx, tenantID, nil, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.Select[PrintAgentKeyRef](txCtx,
			`select tenant_id, sucursal_id, last_rotated_at
			 from public.print_agent_keys
			 where tenant_id = ?
			 order by sucursal_id asc`,
			tenantID,
		)
		return qerr
	})
	if out == nil {
		out = []PrintAgentKeyRef{}
	}
	return out, err
}

func ResolvePrintAgentKey(ctx context.Context, plainToken string) (tenantID, sucursalID int64, ok bool) {
	tok := strings.TrimSpace(plainToken)
	if tok == "" {
		return 0, 0, false
	}
	type row struct {
		TenantID   int64 `db:"tenant_id"`
		SucursalID int64 `db:"sucursal_id"`
	}
	r, err := db.SelectOne[row](ctx,
		`select tenant_id, sucursal_id from public.print_agent_keys where key_hash = ? limit 1`,
		hashAgentToken(tok),
	)
	if err != nil || r.TenantID <= 0 {
		return 0, 0, false
	}
	return r.TenantID, r.SucursalID, true
}

// --- Printers ---

func ListPrinters(ctx context.Context, tenantID int64) ([]Printer, error) {
	var out []Printer
	err := tenancy.RunInTenant(ctx, tenantID, nil, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.Select[Printer](txCtx,
			`select p.id, p.tenant_id, p.sucursal_id, p.location_id, p.assigned_agent_id,
			        p.printer_code, p.name, p.connection_type, p.target_address,
			        p.paper_format, p.role, p.is_active,
			        l.name as location_name, l.location_code, p.created_at
			 from public.printers p
			 left join public.clinic_locations l on l.id = p.location_id
			 where p.tenant_id = ?
			 order by p.sucursal_id asc, p.id desc`,
			tenantID,
		)
		return qerr
	})
	if out == nil {
		out = []Printer{}
	}
	return out, err
}

type CreatePrinterInput struct {
	TenantID        int64
	SucursalID      int64
	LocationID      *int64
	AssignedAgentID *int64
	PrinterCode     string
	Name            string
	ConnectionType  string
	TargetAddress   string
	PaperFormat     string
	Role            string
}

func CreatePrinter(ctx context.Context, in CreatePrinterInput) (Printer, error) {
	name := strings.TrimSpace(in.Name)
	target := strings.TrimSpace(in.TargetAddress)
	if in.TenantID <= 0 || name == "" || target == "" {
		return Printer{}, errors.New("nombre y dirección/nombre de impresora son obligatorios")
	}
	code := strings.ToUpper(strings.TrimSpace(in.PrinterCode))
	if code == "" {
		code = randomCode("IMP")
	}
	connType := strings.ToLower(strings.TrimSpace(in.ConnectionType))
	switch connType {
	case "network", "system", "bluetooth":
	default:
		connType = "network"
	}
	format := strings.TrimSpace(in.PaperFormat)
	if format == "" {
		format = "80mm"
	}
	role := strings.ToLower(strings.TrimSpace(in.Role))
	if role == "" {
		role = "ambos"
	}
	var out Printer
	err := tenancy.RunInTenant(ctx, in.TenantID, nil, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[Printer](txCtx,
			`insert into public.printers (
				tenant_id, sucursal_id, location_id, assigned_agent_id,
				printer_code, name, connection_type, target_address,
				paper_format, role, is_active, created_at, updated_at
			) values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, true, now(), now())
			returning id, tenant_id, sucursal_id, location_id, assigned_agent_id,
			          printer_code, name, connection_type, target_address,
			          paper_format, role, is_active, created_at`,
			in.TenantID, in.SucursalID, in.LocationID, in.AssignedAgentID,
			code, name, connType, target, format, role,
		)
		return qerr
	})
	return out, err
}

// --- Print Agents & Telemetry ---

func RecordAgentHeartbeat(ctx context.Context, tenantID, sucursalID int64, installationID, name, platform, version, installType string, capabilities any) (PrintAgent, error) {
	installID := strings.TrimSpace(installationID)
	if installID == "" {
		return PrintAgent{}, errors.New("installation_id es obligatorio")
	}
	if strings.TrimSpace(name) == "" {
		name = installID
	}
	if strings.TrimSpace(platform) == "" {
		platform = "windows"
	}
	if strings.TrimSpace(version) == "" {
		version = "0.0.0"
	}
	if strings.TrimSpace(installType) == "" {
		installType = "windows-exe"
	}
	capsBytes, _ := json.Marshal(capabilities)
	if string(capsBytes) == "null" || len(capsBytes) == 0 {
		capsBytes = []byte("{}")
	}

	var out PrintAgent
	err := tenancy.RunInTenant(ctx, tenantID, nil, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[PrintAgent](txCtx,
			`insert into public.print_station_agents (
				tenant_id, sucursal_id, installation_id, name, platform, version, install_type,
				capabilities_json, last_seen_at, created_at, updated_at
			) values (?, ?, ?, ?, ?, ?, ?, ?, now(), now(), now())
			on conflict (tenant_id, sucursal_id, installation_id) do update set
			  name = excluded.name,
			  platform = excluded.platform,
			  version = excluded.version,
			  install_type = excluded.install_type,
			  capabilities_json = excluded.capabilities_json,
			  last_seen_at = now(),
			  updated_at = now()
			returning id, tenant_id, sucursal_id, installation_id, name, platform, version, install_type,
			          capabilities_json, last_seen_at, last_job_at, revoked_at, '' as tenant_name`,
			tenantID, sucursalID, installID, strings.TrimSpace(name), strings.TrimSpace(platform),
			strings.TrimSpace(version), strings.TrimSpace(installType), string(capsBytes),
		)
		return qerr
	})
	return out, err
}

func ListPrintAgents(ctx context.Context, tenantID int64, latestVersion string) ([]PrintAgent, error) {
	var out []PrintAgent
	err := tenancy.RunInTenant(ctx, tenantID, nil, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.Select[PrintAgent](txCtx,
			`select id, tenant_id, sucursal_id, installation_id, name, platform, version, install_type,
			        capabilities_json, last_seen_at, last_job_at, revoked_at, '' as tenant_name
			 from public.print_station_agents
			 where tenant_id = ?
			 order by sucursal_id asc, last_seen_at desc nulls last, id desc`,
			tenantID,
		)
		return qerr
	})
	now := time.Now().UTC()
	for i := range out {
		out[i].TelemetryStatus = ComputeAgentTelemetryStatus(out[i], latestVersion, now)
	}
	if out == nil {
		out = []PrintAgent{}
	}
	return out, err
}

func ListGlobalPrintAgents(ctx context.Context, latestVersion string) ([]PrintAgent, error) {
	out, err := db.Select[PrintAgent](ctx,
		`select a.id, a.tenant_id, a.sucursal_id, a.installation_id, a.name, a.platform, a.version, a.install_type,
		        a.capabilities_json, a.last_seen_at, a.last_job_at, a.revoked_at,
		        coalesce(t.name, 'Tenant #' || a.tenant_id::text) as tenant_name
		 from public.print_station_agents a
		 left join public.tenants t on t.id = a.tenant_id
		 order by a.last_seen_at desc nulls last, a.id desc
		 limit 200`,
	)
	now := time.Now().UTC()
	for i := range out {
		out[i].TelemetryStatus = ComputeAgentTelemetryStatus(out[i], latestVersion, now)
	}
	if out == nil {
		out = []PrintAgent{}
	}
	return out, err
}

func RevokePrintAgent(ctx context.Context, tenantID, agentID int64) error {
	return tenancy.RunInTenant(ctx, tenantID, nil, func(txCtx context.Context) error {
		_, err := db.Exec(txCtx,
			`update public.print_station_agents set revoked_at = now(), updated_at = now() where tenant_id = ? and id = ?`,
			tenantID, agentID,
		)
		return err
	})
}

// --- Durable Print Queue (Enqueue, List, Cancel, Retry, Claim, Ack) ---

type EnqueuePrintJobInput struct {
	TenantID        int64
	SucursalID      int64
	LocationID      *int64
	PrinterID       *int64
	DocumentType    string
	DocumentRef     string
	Title           string
	PayloadText     string
	CreatedByUserID int64
}

func EnqueuePrintJob(ctx context.Context, in EnqueuePrintJobInput) (PrintJob, error) {
	title := strings.TrimSpace(in.Title)
	if in.TenantID <= 0 || title == "" {
		return PrintJob{}, errors.New("el título del trabajo de impresión es obligatorio")
	}
	docType := strings.ToLower(strings.TrimSpace(in.DocumentType))
	if docType == "" {
		docType = "test"
	}
	var out PrintJob
	err := tenancy.RunInTenant(ctx, in.TenantID, nil, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[PrintJob](txCtx,
			`insert into public.print_queue_jobs (
				tenant_id, sucursal_id, location_id, printer_id, document_type, document_ref,
				title, payload_text, status, attempts, max_attempts, created_by_user_id, created_at, updated_at
			) values (?, ?, ?, ?, ?, nullif(?, ''), ?, ?, 'queued', 0, 3, nullif(?, 0), now(), now())
			returning id, tenant_id, sucursal_id, location_id, printer_id, document_type, document_ref,
			          title, payload_text, status, attempts, max_attempts, last_error,
			          claimed_by_agent_id, claimed_at, printed_at, cancelled_at, created_at`,
			in.TenantID, in.SucursalID, in.LocationID, in.PrinterID, docType,
			strings.TrimSpace(in.DocumentRef), title, in.PayloadText, in.CreatedByUserID,
		)
		return qerr
	})
	return out, err
}

func ListPrintJobs(ctx context.Context, tenantID int64, statusFilter string, limit int) ([]PrintJob, error) {
	if limit <= 0 || limit > 200 {
		limit = 60
	}
	filter := strings.ToLower(strings.TrimSpace(statusFilter))
	var out []PrintJob
	err := tenancy.RunInTenant(ctx, tenantID, nil, func(txCtx context.Context) error {
		var qerr error
		if filter != "" && filter != "all" {
			out, qerr = db.Select[PrintJob](txCtx,
				`select j.id, j.tenant_id, j.sucursal_id, j.location_id, j.printer_id, j.document_type, j.document_ref,
				        j.title, j.payload_text, j.status, j.attempts, j.max_attempts, j.last_error,
				        j.claimed_by_agent_id, j.claimed_at, j.printed_at, j.cancelled_at,
				        p.name as printer_name, p.target_address as printer_target, p.connection_type,
				        l.name as location_name, j.created_at
				 from public.print_queue_jobs j
				 left join public.printers p on p.id = j.printer_id
				 left join public.clinic_locations l on l.id = j.location_id
				 where j.tenant_id = ? and j.status = ?
				 order by j.id desc
				 limit ?`,
				tenantID, filter, limit,
			)
		} else {
			out, qerr = db.Select[PrintJob](txCtx,
				`select j.id, j.tenant_id, j.sucursal_id, j.location_id, j.printer_id, j.document_type, j.document_ref,
				        j.title, j.payload_text, j.status, j.attempts, j.max_attempts, j.last_error,
				        j.claimed_by_agent_id, j.claimed_at, j.printed_at, j.cancelled_at,
				        p.name as printer_name, p.target_address as printer_target, p.connection_type,
				        l.name as location_name, j.created_at
				 from public.print_queue_jobs j
				 left join public.printers p on p.id = j.printer_id
				 left join public.clinic_locations l on l.id = j.location_id
				 where j.tenant_id = ?
				 order by j.id desc
				 limit ?`,
				tenantID, limit,
			)
		}
		return qerr
	})
	if out == nil {
		out = []PrintJob{}
	}
	return out, err
}

func CancelPrintJob(ctx context.Context, tenantID, jobID int64) (PrintJob, error) {
	var out PrintJob
	err := tenancy.RunInTenant(ctx, tenantID, nil, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[PrintJob](txCtx,
			`update public.print_queue_jobs
			 set status = 'cancelled', cancelled_at = now(), updated_at = now()
			 where tenant_id = ? and id = ? and status in ('queued', 'claimed', 'failed')
			 returning id, tenant_id, sucursal_id, location_id, printer_id, document_type, document_ref,
			           title, payload_text, status, attempts, max_attempts, last_error,
			           claimed_by_agent_id, claimed_at, printed_at, cancelled_at, created_at`,
			tenantID, jobID,
		)
		return qerr
	})
	if err != nil {
		return out, errors.New("no se puede cancelar este trabajo (ya impreso o inexistente)")
	}
	return out, nil
}

func RetryPrintJob(ctx context.Context, tenantID, jobID int64) (PrintJob, error) {
	var out PrintJob
	err := tenancy.RunInTenant(ctx, tenantID, nil, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[PrintJob](txCtx,
			`update public.print_queue_jobs
			 set status = 'queued',
			     last_error = null,
			     claimed_by_agent_id = null,
			     claimed_at = null,
			     cancelled_at = null,
			     updated_at = now()
			 where tenant_id = ? and id = ? and status in ('failed', 'cancelled', 'claimed')
			 returning id, tenant_id, sucursal_id, location_id, printer_id, document_type, document_ref,
			           title, payload_text, status, attempts, max_attempts, last_error,
			           claimed_by_agent_id, claimed_at, printed_at, cancelled_at, created_at`,
			tenantID, jobID,
		)
		return qerr
	})
	if err != nil {
		return out, errors.New("no se puede reintentar este trabajo")
	}
	return out, nil
}

func ClaimNextPrintJob(ctx context.Context, tenantID, sucursalID, agentID int64) (*PrintJob, error) {
	var job *PrintJob
	err := tenancy.RunInTenant(ctx, tenantID, nil, func(txCtx context.Context) error {
		candidate, qerr := db.SelectOne[PrintJob](txCtx,
			`select j.id, j.tenant_id, j.sucursal_id, j.location_id, j.printer_id, j.document_type, j.document_ref,
			        j.title, j.payload_text, j.status, j.attempts, j.max_attempts, j.last_error,
			        j.claimed_by_agent_id, j.claimed_at, j.printed_at, j.cancelled_at,
			        p.name as printer_name, p.target_address as printer_target, p.connection_type,
			        l.name as location_name, j.created_at
			 from public.print_queue_jobs j
			 left join public.printers p on p.id = j.printer_id
			 left join public.clinic_locations l on l.id = j.location_id
			 where j.tenant_id = ? and j.sucursal_id = ?
			   and (j.status = 'queued' or (j.status = 'claimed' and j.claimed_at < now() - interval '30 seconds'))
			 order by j.id asc
			 limit 1`,
			tenantID, sucursalID,
		)
		if qerr != nil {
			return nil
		}
		_, uerr := db.Exec(txCtx,
			`update public.print_queue_jobs
			 set status = 'claimed', claimed_by_agent_id = ?, claimed_at = now(), attempts = attempts + 1, updated_at = now()
			 where tenant_id = ? and id = ? and status in ('queued', 'claimed')`,
			agentID, tenantID, candidate.ID,
		)
		if uerr != nil {
			return uerr
		}
		candidate.Status = "claimed"
		candidate.ClaimedByAgentID = &agentID
		candidate.Attempts++
		job = &candidate
		return nil
	})
	return job, err
}

func AckPrintJob(ctx context.Context, tenantID, jobID, agentID int64, ok bool, errMsg string) error {
	return tenancy.RunInTenant(ctx, tenantID, nil, func(txCtx context.Context) error {
		if ok {
			_, _ = db.Exec(txCtx, `update public.print_station_agents set last_job_at = now(), updated_at = now() where tenant_id = ? and id = ?`, tenantID, agentID)
			_, err := db.Exec(txCtx,
				`update public.print_queue_jobs set status = 'printed', printed_at = now(), last_error = null, updated_at = now()
				 where tenant_id = ? and id = ?`,
				tenantID, jobID,
			)
			return err
		}
		_, err := db.Exec(txCtx,
			`update public.print_queue_jobs set status = 'failed', last_error = nullif(?, ''), updated_at = now()
			 where tenant_id = ? and id = ?`,
			strings.TrimSpace(errMsg), tenantID, jobID,
		)
		return err
	})
}
