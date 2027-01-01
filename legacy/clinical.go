package legacy

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/db"
)

var ErrNoteNotSigned = errors.New("solo se pueden crear enmiendas sobre notas clínicas firmadas")

type PatientSummary struct {
	ID                     int64   `json:"id" db:"id"`
	TenantID               int64   `json:"tenant_id" db:"tenant_id"`
	Nombres                string  `json:"nombres" db:"nombres"`
	Apellidos              *string `json:"apellidos" db:"apellidos"`
	Sexo                   *string `json:"sexo" db:"sexo"`
	Telefono               *string `json:"telefono" db:"telefono"`
	EntidadResidenciaClave *string `json:"entidad_residencia_clave" db:"entidad_residencia_clave"`
	DerechohabienciaClave  *string `json:"derechohabiencia_clave" db:"derechohabiencia_clave"`
	CodigoPostal           *string `json:"codigo_postal" db:"codigo_postal"`
}

type ClinicalNoteRecord struct {
	ID         int64      `json:"id" db:"id"`
	TenantID   int64      `json:"tenant_id" db:"tenant_id"`
	PacienteID int64      `json:"paciente_id" db:"paciente_id"`
	AutorID    int64      `json:"autor_id" db:"autor_id"`
	TipoNota   string     `json:"tipo_nota" db:"tipo_nota"`
	Contenido  string     `json:"contenido" db:"contenido"`
	Version    int        `json:"version" db:"version"`
	Estado     string     `json:"estado" db:"estado"`
	FirmadaEn  *time.Time `json:"firmada_en" db:"firmada_en"`
	FirmaHash  *string    `json:"firma_hash" db:"firma_hash"`
	CreatedAt  time.Time  `json:"created_at" db:"created_at"`
}

type ClinicalAmendment struct {
	ID           int64     `json:"id" db:"id"`
	TenantID     int64     `json:"tenant_id" db:"tenant_id"`
	NotaID       int64     `json:"nota_id" db:"nota_id"`
	PacienteID   int64     `json:"paciente_id" db:"paciente_id"`
	AutorID      int64     `json:"autor_id" db:"autor_id"`
	Motivo       string    `json:"motivo" db:"motivo"`
	Contenido    string    `json:"contenido" db:"contenido"`
	EnmiendaHash string    `json:"enmienda_hash" db:"enmienda_hash"`
	CreadaEn     time.Time `json:"creada_en" db:"creada_en"`
}

type AgendaCita struct {
	ID               int64      `json:"id" db:"id"`
	TenantID         int64      `json:"tenant_id" db:"tenant_id"`
	PacienteID       *int64     `json:"paciente_id" db:"paciente_id"`
	ProfesionalID    *int64     `json:"profesional_id" db:"profesional_id"`
	ConsultorioID    *int64     `json:"consultorio_id" db:"consultorio_id"`
	Tipo             *string    `json:"tipo" db:"tipo"`
	Estado           string     `json:"estado" db:"estado"`
	IniciaEn         time.Time  `json:"inicia_en" db:"inicia_en"`
	TerminaEn        *time.Time `json:"termina_en" db:"termina_en"`
	Motivo           *string    `json:"motivo" db:"motivo"`
	ProspectoNom     *string    `json:"prospecto_nombre" db:"prospecto_nombre"`
	LlegoEn          *time.Time `json:"llego_en,omitempty" db:"llego_en"`
	EnConsultaEn     *time.Time `json:"en_consulta_en,omitempty" db:"en_consulta_en"`
	FinConsultaEn    *time.Time `json:"fin_consulta_en,omitempty" db:"fin_consulta_en"`
	PagoEstado       string     `json:"pago_estado" db:"pago_estado"`
	GoogleEventID    *string    `json:"google_event_id,omitempty" db:"google_event_id"`
	GoogleCalendarID *string    `json:"google_calendar_id,omitempty" db:"google_calendar_id"`
	GoogleMeetURL    *string    `json:"google_meet_url,omitempty" db:"google_meet_url"`
	GoogleSyncedAt   *time.Time `json:"google_synced_at,omitempty" db:"google_synced_at"`
}

type Consultorio struct {
	ID           int64   `json:"id" db:"id"`
	TenantID     int64   `json:"tenant_id" db:"tenant_id"`
	SucursalID   *int64  `json:"sucursal_id" db:"sucursal_id"`
	Nombre       string  `json:"nombre" db:"nombre"`
	Codigo       *string `json:"codigo" db:"codigo"`
	Especialidad *string `json:"especialidad" db:"especialidad"`
	Activo       bool    `json:"activo" db:"activo"`
}

type HospitalBed struct {
	ID       int64  `json:"id" db:"id"`
	TenantID int64  `json:"tenant_id" db:"tenant_id"`
	Area     string `json:"area" db:"area"`
	Codigo   string `json:"codigo" db:"codigo"`
	Estado   string `json:"estado" db:"estado"`
}

type HospitalAdmission struct {
	ID          int64      `json:"id" db:"id"`
	TenantID    int64      `json:"tenant_id" db:"tenant_id"`
	PacienteID  int64      `json:"paciente_id" db:"paciente_id"`
	CamaID      *int64     `json:"cama_id" db:"cama_id"`
	Estado      string     `json:"estado" db:"estado"`
	IngresoEn   *time.Time `json:"ingreso_en" db:"ingreso_en"`
	AltaEn      *time.Time `json:"alta_en" db:"alta_en"`
	ResumenAlta *string    `json:"resumen_alta" db:"resumen_alta"`
}

type UrgenciasEpisode struct {
	ID          int64     `json:"id" db:"id"`
	TenantID    int64     `json:"tenant_id" db:"tenant_id"`
	PacienteID  int64     `json:"paciente_id" db:"paciente_id"`
	Prioridad   string    `json:"prioridad" db:"prioridad"`
	Estado      string    `json:"estado" db:"estado"`
	Motivo      *string   `json:"motivo" db:"motivo"`
	Disposicion *string   `json:"disposicion" db:"disposicion"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

type LabOrderRecord struct {
	ID           int64      `json:"id" db:"id"`
	TenantID     int64      `json:"tenant_id" db:"tenant_id"`
	Folio        *string    `json:"folio" db:"folio"`
	PacienteID   int64      `json:"paciente_id" db:"paciente_id"`
	Prioridad    *string    `json:"prioridad" db:"prioridad"`
	Estado       string     `json:"estado" db:"estado"`
	SolicitadaEn *time.Time `json:"solicitada_en" db:"solicitada_en"`
	CompletadaEn *time.Time `json:"completada_en" db:"completada_en"`
}

type LabResultRecord struct {
	ID            int64      `json:"id" db:"id"`
	TenantID      int64      `json:"tenant_id" db:"tenant_id"`
	OrdenID       int64      `json:"orden_id" db:"orden_id"`
	Version       int        `json:"version" db:"version"`
	Estado        string     `json:"estado" db:"estado"`
	Observaciones *string    `json:"observaciones" db:"observaciones"`
	ResultadoHash *string    `json:"resultado_hash" db:"resultado_hash"`
	ValidadoEn    *time.Time `json:"validado_en" db:"validado_en"`
}

func clampLimit(limit, def, max int) int {
	if limit <= 0 {
		return def
	}
	if limit > max {
		return max
	}
	return limit
}

func ListPatients(ctx context.Context, tenantID int64, q string, limit int) ([]PatientSummary, error) {
	limit = clampLimit(limit, 30, 100)
	q = strings.TrimSpace(q)
	if q == "" {
		return SelectInTenant[PatientSummary](ctx, tenantID,
			`select id, tenant_id, nombres, apellidos, sexo, telefono, entidad_residencia_clave, derechohabiencia_clave, codigo_postal
			 from salud.pacientes where tenant_id = ? and deleted_at is null order by id desc limit ?`,
			tenantID, limit,
		)
	}
	like := "%" + q + "%"
	return SelectInTenant[PatientSummary](ctx, tenantID,
		`select id, tenant_id, nombres, apellidos, sexo, telefono, entidad_residencia_clave, derechohabiencia_clave, codigo_postal
		 from salud.pacientes
		 where tenant_id = ? and deleted_at is null
		   and (
		     nombres ilike ?
		     or coalesce(apellidos,'') ilike ?
		     or concat_ws(' ', nombres, apellidos) ilike ?
		     or coalesce(telefono,'') ilike ?
		   )
		 order by id desc limit ?`,
		tenantID, like, like, like, like, limit,
	)
}

func ListClinicalNotes(ctx context.Context, tenantID, patientID int64, limit int) ([]ClinicalNoteRecord, error) {
	limit = clampLimit(limit, 30, 100)
	if patientID > 0 {
		return SelectInTenant[ClinicalNoteRecord](ctx, tenantID,
			`select id, tenant_id, paciente_id, autor_id, tipo_nota, contenido, version, estado, firmada_en, firma_hash, created_at
			 from salud.notas_clinicas where tenant_id = ? and paciente_id = ? order by id desc limit ?`,
			tenantID, patientID, limit,
		)
	}
	return SelectInTenant[ClinicalNoteRecord](ctx, tenantID,
		`select id, tenant_id, paciente_id, autor_id, tipo_nota, contenido, version, estado, firmada_en, firma_hash, created_at
		 from salud.notas_clinicas where tenant_id = ? order by id desc limit ?`,
		tenantID, limit,
	)
}

func AmendSignedNote(ctx context.Context, tenantID, noteID, authorID int64, motivo, contenido string) (ClinicalAmendment, error) {
	var created ClinicalAmendment
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		note, err := db.SelectOne[ClinicalNoteRecord](txCtx,
			`select id, tenant_id, paciente_id, autor_id, tipo_nota, contenido, version, estado, firmada_en, firma_hash, created_at
			 from salud.notas_clinicas where tenant_id = ? and id = ?`,
			tenantID, noteID,
		)
		if err != nil {
			return err
		}
		if note.FirmadaEn == nil {
			return ErrNoteNotSigned
		}

		now := time.Now().UTC()
		sum := sha256.Sum256([]byte(fmt.Sprintf("%d|%d|%d|%s|%s|%s", tenantID, note.ID, authorID, motivo, contenido, now.Format(time.RFC3339Nano))))
		h := hex.EncodeToString(sum[:])

		created, err = db.SelectOne[ClinicalAmendment](txCtx,
			`insert into salud.enmiendas_clinicas (tenant_id, nota_id, paciente_id, autor_id, motivo, contenido, enmienda_hash, creada_en)
			 values (?, ?, ?, ?, ?, ?, ?, ?)
			 returning id, tenant_id, nota_id, paciente_id, autor_id, motivo, contenido, enmienda_hash, creada_en`,
			tenantID, note.ID, note.PacienteID, authorID, motivo, contenido, h, now,
		)
		return err
	})
	return created, err
}

func ListAgenda(ctx context.Context, tenantID int64, estado string, limit int) ([]AgendaCita, error) {
	limit = clampLimit(limit, 50, 200)
	if estado != "" {
		return SelectInTenant[AgendaCita](ctx, tenantID,
			`select id, tenant_id, paciente_id, profesional_id, consultorio_id, tipo, estado, inicia_en, termina_en, motivo, prospecto_nombre
			 from salud.agenda_citas where tenant_id = ? and estado = ? order by inicia_en desc limit ?`,
			tenantID, estado, limit,
		)
	}
	return SelectInTenant[AgendaCita](ctx, tenantID,
		`select id, tenant_id, paciente_id, profesional_id, consultorio_id, tipo, estado, inicia_en, termina_en, motivo, prospecto_nombre
		 from salud.agenda_citas where tenant_id = ? order by inicia_en desc limit ?`,
		tenantID, limit,
	)
}

func ListConsultorios(ctx context.Context, tenantID int64) ([]Consultorio, error) {
	return SelectInTenant[Consultorio](ctx, tenantID,
		`select id, tenant_id, sucursal_id, nombre, codigo, especialidad, activo from salud.consultorios where tenant_id = ? order by nombre asc`,
		tenantID,
	)
}

func ListHospitalBeds(ctx context.Context, tenantID int64) ([]HospitalBed, error) {
	return SelectInTenant[HospitalBed](ctx, tenantID,
		`select id, tenant_id, area, codigo, estado from public.hospital_camas where tenant_id = ? order by area, codigo`,
		tenantID,
	)
}

func ListHospitalAdmissions(ctx context.Context, tenantID int64, estado string, limit int) ([]HospitalAdmission, error) {
	limit = clampLimit(limit, 50, 200)
	if estado != "" {
		return SelectInTenant[HospitalAdmission](ctx, tenantID,
			`select id, tenant_id, paciente_id, cama_id, estado, ingreso_en, alta_en, resumen_alta
			 from public.hospital_admisiones where tenant_id = ? and estado = ? order by id desc limit ?`,
			tenantID, estado, limit,
		)
	}
	return SelectInTenant[HospitalAdmission](ctx, tenantID,
		`select id, tenant_id, paciente_id, cama_id, estado, ingreso_en, alta_en, resumen_alta
		 from public.hospital_admisiones where tenant_id = ? order by id desc limit ?`,
		tenantID, limit,
	)
}

func ListUrgencias(ctx context.Context, tenantID int64, limit int) ([]UrgenciasEpisode, error) {
	limit = clampLimit(limit, 50, 200)
	return SelectInTenant[UrgenciasEpisode](ctx, tenantID,
		`select id, tenant_id, paciente_id, prioridad, estado, motivo, disposicion, created_at
		 from public.urgencias_episodios where tenant_id = ? order by id desc limit ?`,
		tenantID, limit,
	)
}

func ListLabOrders(ctx context.Context, tenantID int64, estado string, limit int) ([]LabOrderRecord, error) {
	limit = clampLimit(limit, 50, 200)
	if estado != "" {
		return SelectInTenant[LabOrderRecord](ctx, tenantID,
			`select id, tenant_id, folio, paciente_id, prioridad, estado, solicitada_en, completada_en
			 from salud.lab_ordenes where tenant_id = ? and estado = ? order by id desc limit ?`,
			tenantID, estado, limit,
		)
	}
	return SelectInTenant[LabOrderRecord](ctx, tenantID,
		`select id, tenant_id, folio, paciente_id, prioridad, estado, solicitada_en, completada_en
		 from salud.lab_ordenes where tenant_id = ? order by id desc limit ?`,
		tenantID, limit,
	)
}

func ListLabResults(ctx context.Context, tenantID, ordenID int64) ([]LabResultRecord, error) {
	return SelectInTenant[LabResultRecord](ctx, tenantID,
		`select id, tenant_id, orden_id, version, estado, observaciones, resultado_hash, validado_en
		 from salud.lab_resultados where tenant_id = ? and orden_id = ? order by version desc, id desc`,
		tenantID, ordenID,
	)
}
