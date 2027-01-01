package legacy

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
)

var (
	ErrCertDisabled = errors.New("el certificado profesional está deshabilitado")
)

type PatientDetail struct {
	ID                        int64   `json:"id" db:"id"`
	TenantID                  int64   `json:"tenant_id" db:"tenant_id"`
	Nombres                   string  `json:"nombres" db:"nombres"`
	Apellidos                 *string `json:"apellidos" db:"apellidos"`
	PrimerApellido            *string `json:"primer_apellido" db:"primer_apellido"`
	SegundoApellido           *string `json:"segundo_apellido" db:"segundo_apellido"`
	FechaNacimiento           *string `json:"fecha_nacimiento" db:"fecha_nacimiento"`
	Sexo                      *string `json:"sexo" db:"sexo"`
	TipoSangre                *string `json:"tipo_sangre" db:"tipo_sangre"`
	Telefono                  *string `json:"telefono" db:"telefono"`
	Email                     *string `json:"email" db:"email"`
	HasCURP                   bool    `json:"has_curp" db:"has_curp"`
	EntidadNacimientoClave    *string `json:"entidad_nacimiento_clave" db:"entidad_nacimiento_clave"`
	EntidadResidenciaClave    *string `json:"entidad_residencia_clave" db:"entidad_residencia_clave"`
	MunicipioResidenciaCvegeo *string `json:"municipio_residencia_cvegeo" db:"municipio_residencia_cvegeo"`
	LocalidadResidenciaCvegeo *string `json:"localidad_residencia_cvegeo" db:"localidad_residencia_cvegeo"`
	CodigoPostal              *string `json:"codigo_postal" db:"codigo_postal"`
	NacionalidadClave         *string `json:"nacionalidad_clave" db:"nacionalidad_clave"`
	DerechohabienciaClave     *string `json:"derechohabiencia_clave" db:"derechohabiencia_clave"`
	ReligionClave             *string `json:"religion_clave" db:"religion_clave"`
	LenguaIndigenaClave       *string `json:"lengua_indigena_clave" db:"lengua_indigena_clave"`
	FormacionAcademicaClave   *string `json:"formacion_academica_clave" db:"formacion_academica_clave"`
	HablaLenguaIndigena       *bool   `json:"habla_lengua_indigena" db:"habla_lengua_indigena"`
	SeConsideraIndigena       *bool   `json:"se_considera_indigena" db:"se_considera_indigena"`
}

type UpdateDemografiaInput struct {
	PrimerApellido            string
	SegundoApellido           string
	TipoSangre                string
	EntidadNacimientoClave    string
	EntidadResidenciaClave    string
	MunicipioResidenciaCvegeo string
	LocalidadResidenciaCvegeo string
	CodigoPostal              string
	NacionalidadClave         string
	DerechohabienciaClave     string
	ReligionClave             string
	LenguaIndigenaClave       string
	FormacionAcademicaClave   string
	HablaLenguaIndigena       bool
	SeConsideraIndigena       bool
}

type AntecedentesRecord struct {
	ID         int64     `json:"id" db:"id"`
	PacienteID int64     `json:"paciente_id" db:"paciente_id"`
	AHF        *string   `json:"ahf" db:"ahf"`
	APP        *string   `json:"app" db:"app"`
	APNP       *string   `json:"apnp" db:"apnp"`
	AGO        *string   `json:"ago" db:"ago"`
	Alergias   *string   `json:"alergias" db:"alergias"`
	UpdatedAt  time.Time `json:"updated_at" db:"updated_at"`
}

type UpsertAntecedentesInput struct {
	AHF      string
	APP      string
	APNP     string
	AGO      string
	Alergias string
}

type EncuentroRecord struct {
	ID            int64      `json:"id" db:"id"`
	TenantID      int64      `json:"tenant_id" db:"tenant_id"`
	PacienteID    int64      `json:"paciente_id" db:"paciente_id"`
	ProfesionalID int64      `json:"profesional_id" db:"profesional_id"`
	AgendaCitaID  *int64     `json:"agenda_cita_id" db:"agenda_cita_id"`
	Tipo          string     `json:"tipo" db:"tipo"`
	Estado        string     `json:"estado" db:"estado"`
	IniciadoEn    time.Time  `json:"iniciado_en" db:"iniciado_en"`
	FirmadoEn     *time.Time `json:"firmado_en" db:"firmado_en"`
	FirmaHash     *string    `json:"firma_hash" db:"firma_hash"`
}

type ConsentimientoRecord struct {
	ID          int64      `json:"id" db:"id"`
	TenantID    int64      `json:"tenant_id" db:"tenant_id"`
	PacienteID  int64      `json:"paciente_id" db:"paciente_id"`
	EncuentroID *int64     `json:"encuentro_id" db:"encuentro_id"`
	Tipo        string     `json:"tipo" db:"tipo"`
	Contenido   string     `json:"contenido" db:"contenido"`
	Estado      string     `json:"estado" db:"estado"`
	FirmadoPor  *int64     `json:"firmado_por" db:"firmado_por"`
	FirmadoEn   *time.Time `json:"firmado_en" db:"firmado_en"`
	FirmaHash   *string    `json:"firma_hash" db:"firma_hash"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
}

type SignosVitalesRecord struct {
	ID                     int64     `json:"id" db:"id"`
	ConsultaID             int64     `json:"consulta_id" db:"consulta_id"`
	PacienteID             int64     `json:"paciente_id" db:"paciente_id"`
	Peso                   *float64  `json:"peso" db:"peso"`
	Talla                  *float64  `json:"talla" db:"talla"`
	Temperatura            *float64  `json:"temperatura" db:"temperatura"`
	TensionArterial        *string   `json:"tension_arterial" db:"tension_arterial"`
	FrecuenciaCardiaca     *int      `json:"frecuencia_cardiaca" db:"frecuencia_cardiaca"`
	FrecuenciaRespiratoria *int      `json:"frecuencia_respiratoria" db:"frecuencia_respiratoria"`
	SpO2                   *int      `json:"spo2" db:"spo2"`
	IMC                    *float64  `json:"imc" db:"imc"`
	CreatedAt              time.Time `json:"created_at" db:"created_at"`
}

type CreateSignosVitalesInput struct {
	PacienteID             int64
	Peso                   *float64
	Talla                  *float64
	Temperatura            *float64
	TensionArterial        string
	FrecuenciaCardiaca     *int
	FrecuenciaRespiratoria *int
}

type CIE10CatalogItem struct {
	ID            int64   `json:"id" db:"id"`
	Clave         string  `json:"clave" db:"clave"`
	Descripcion   string  `json:"descripcion" db:"descripcion"`
	SexoPermitido *string `json:"sexo_permitido" db:"sexo_permitido"`
	EdadMinima    *string `json:"edad_minima" db:"edad_minima"`
	EdadMaxima    *string `json:"edad_maxima" db:"edad_maxima"`
	Vigente       bool    `json:"vigente" db:"vigente"`
}

// CertificadoProfesionalSafe strictly omits private_key_envelope.
type CertificadoProfesionalSafe struct {
	ID          int64      `json:"id" db:"id"`
	TenantID    int64      `json:"tenant_id" db:"tenant_id"`
	UserID      int64      `json:"user_id" db:"user_id"`
	Fingerprint string     `json:"fingerprint" db:"fingerprint"`
	Certificate string     `json:"certificate" db:"certificate"`
	DisabledAt  *time.Time `json:"disabled_at" db:"disabled_at"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
}

type FirmaAvanzadaRecord struct {
	ID            int64     `json:"id" db:"id"`
	TenantID      int64     `json:"tenant_id" db:"tenant_id"`
	NotaID        int64     `json:"nota_id" db:"nota_id"`
	UserID        int64     `json:"user_id" db:"user_id"`
	CertificadoID int64     `json:"certificado_id" db:"certificado_id"`
	DocumentHash  string    `json:"document_hash" db:"document_hash"`
	Evidence      string    `json:"evidence" db:"evidence"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
}

type RevisionJuridicaRecord struct {
	ID         int64     `json:"id" db:"id"`
	TenantID   int64     `json:"tenant_id" db:"tenant_id"`
	UserID     int64     `json:"user_id" db:"user_id"`
	Scope      string    `json:"scope" db:"scope"`
	Decision   string    `json:"decision" db:"decision"`
	Evidence   string    `json:"evidence" db:"evidence"`
	ValidUntil time.Time `json:"valid_until" db:"valid_until"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

func GetClinicalNote(ctx context.Context, tenantID, noteID int64) (ClinicalNoteRecord, error) {
	var out ClinicalNoteRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[ClinicalNoteRecord](txCtx,
			`select id, tenant_id, paciente_id, autor_id, tipo_nota, contenido, version, estado, firmada_en, firma_hash, created_at
			 from salud.notas_clinicas where tenant_id = ? and id = ?`,
			tenantID, noteID,
		)
		return qerr
	})
	return out, err
}

func GetPatientDetail(ctx context.Context, tenantID, pacienteID int64) (PatientDetail, error) {
	var out PatientDetail
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[PatientDetail](txCtx,
			`select id, tenant_id, nombres, apellidos, primer_apellido, segundo_apellido,
			        to_char(fecha_nacimiento, 'YYYY-MM-DD') as fecha_nacimiento, sexo, tipo_sangre,
			        telefono, email, (curp is not null and curp <> '') as has_curp,
			        entidad_nacimiento_clave, entidad_residencia_clave, municipio_residencia_cvegeo,
			        localidad_residencia_cvegeo, codigo_postal, nacionalidad_clave, derechohabiencia_clave,
			        religion_clave, lengua_indigena_clave, formacion_academica_clave,
			        habla_lengua_indigena, se_considera_indigena
			 from salud.pacientes where tenant_id = ? and id = ? and deleted_at is null`,
			tenantID, pacienteID,
		)
		return qerr
	})
	return out, err
}

func UpdatePatientDemografiaNOM024(ctx context.Context, tenantID, pacienteID int64, in UpdateDemografiaInput) (PatientDetail, error) {
	var out PatientDetail
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[PatientDetail](txCtx,
			`update salud.pacientes
			 set primer_apellido = ?, segundo_apellido = ?, tipo_sangre = ?,
			     entidad_nacimiento_clave = ?, entidad_residencia_clave = ?,
			     municipio_residencia_cvegeo = ?, localidad_residencia_cvegeo = ?,
			     codigo_postal = ?, nacionalidad_clave = ?, derechohabiencia_clave = ?,
			     religion_clave = ?, lengua_indigena_clave = ?, formacion_academica_clave = ?,
			     habla_lengua_indigena = ?, se_considera_indigena = ?, updated_at = now()
			 where tenant_id = ? and id = ? and deleted_at is null
			 returning id, tenant_id, nombres, apellidos, primer_apellido, segundo_apellido,
			           to_char(fecha_nacimiento, 'YYYY-MM-DD') as fecha_nacimiento, sexo, tipo_sangre,
			           telefono, email, (curp is not null and curp <> '') as has_curp,
			           entidad_nacimiento_clave, entidad_residencia_clave, municipio_residencia_cvegeo,
			           localidad_residencia_cvegeo, codigo_postal, nacionalidad_clave, derechohabiencia_clave,
			           religion_clave, lengua_indigena_clave, formacion_academica_clave,
			           habla_lengua_indigena, se_considera_indigena`,
			nullableStr(in.PrimerApellido), nullableStr(in.SegundoApellido), nullableStr(in.TipoSangre),
			nullableStr(in.EntidadNacimientoClave), nullableStr(in.EntidadResidenciaClave),
			nullableStr(in.MunicipioResidenciaCvegeo), nullableStr(in.LocalidadResidenciaCvegeo),
			nullableStr(in.CodigoPostal), nullableStr(in.NacionalidadClave), nullableStr(in.DerechohabienciaClave),
			nullableStr(in.ReligionClave), nullableStr(in.LenguaIndigenaClave), nullableStr(in.FormacionAcademicaClave),
			in.HablaLenguaIndigena, in.SeConsideraIndigena, tenantID, pacienteID,
		)
		return qerr
	})
	return out, err
}

func GetAntecedentes(ctx context.Context, tenantID, pacienteID int64) (*AntecedentesRecord, error) {
	var out *AntecedentesRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		rows, err := db.Select[AntecedentesRecord](txCtx,
			`select a.id, a.paciente_id, a.ahf, a.app, a.apnp, a.ago, a.alergias, coalesce(a.updated_at, now()) as updated_at
			 from salud.antecedentes a
			 join salud.pacientes p on p.id = a.paciente_id
			 where p.tenant_id = ? and a.paciente_id = ? order by a.id desc limit 1`,
			tenantID, pacienteID,
		)
		if err != nil {
			return err
		}
		if len(rows) > 0 {
			out = &rows[0]
		}
		return nil
	})
	return out, err
}

func UpsertAntecedentes(ctx context.Context, tenantID, pacienteID int64, in UpsertAntecedentesInput) (AntecedentesRecord, error) {
	var out AntecedentesRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		// Verify patient belongs to tenant
		type pid struct {
			ID int64 `db:"id"`
		}
		if _, err := db.SelectOne[pid](txCtx,
			`select id from salud.pacientes where tenant_id = ? and id = ? and deleted_at is null`,
			tenantID, pacienteID,
		); err != nil {
			return err
		}

		existing, err := db.Select[AntecedentesRecord](txCtx,
			`select id, paciente_id, ahf, app, apnp, ago, alergias, coalesce(updated_at, now()) as updated_at
			 from salud.antecedentes where paciente_id = ? order by id desc limit 1`,
			pacienteID,
		)
		if err != nil {
			return err
		}
		if len(existing) == 0 {
			out, err = db.SelectOne[AntecedentesRecord](txCtx,
				`insert into salud.antecedentes (paciente_id, ahf, app, apnp, ago, alergias, created_at, updated_at)
				 values (?, ?, ?, ?, ?, ?, now(), now())
				 returning id, paciente_id, ahf, app, apnp, ago, alergias, coalesce(updated_at, now()) as updated_at`,
				pacienteID, nullableStr(in.AHF), nullableStr(in.APP), nullableStr(in.APNP), nullableStr(in.AGO), nullableStr(in.Alergias),
			)
			return err
		}
		out, err = db.SelectOne[AntecedentesRecord](txCtx,
			`update salud.antecedentes
			 set ahf = ?, app = ?, apnp = ?, ago = ?, alergias = ?, updated_at = now()
			 where id = ?
			 returning id, paciente_id, ahf, app, apnp, ago, alergias, coalesce(updated_at, now()) as updated_at`,
			nullableStr(in.AHF), nullableStr(in.APP), nullableStr(in.APNP), nullableStr(in.AGO), nullableStr(in.Alergias), existing[0].ID,
		)
		return err
	})
	return out, err
}

func ListPatientEncuentros(ctx context.Context, tenantID, pacienteID int64, limit int) ([]EncuentroRecord, error) {
	limit = clampLimit(limit, 25, 100)
	return SelectInTenant[EncuentroRecord](ctx, tenantID,
		`select id, tenant_id, paciente_id, profesional_id, agenda_cita_id, tipo, estado, iniciado_en, firmado_en, firma_hash
		 from salud.encuentros_clinicos where tenant_id = ? and paciente_id = ? order by id desc limit ?`,
		tenantID, pacienteID, limit,
	)
}

func CreateEncuentro(ctx context.Context, tenantID, userID, pacienteID int64, tipo string, agendaCitaID *int64) (EncuentroRecord, error) {
	tipo = strings.TrimSpace(tipo)
	if tipo == "" {
		tipo = "consulta"
	}
	var out EncuentroRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[EncuentroRecord](txCtx,
			`insert into salud.encuentros_clinicos
			 (tenant_id, paciente_id, profesional_id, agenda_cita_id, tipo, estado, iniciado_en, created_at, updated_at)
			 values (?, ?, ?, ?, ?, 'borrador', now(), now(), now())
			 returning id, tenant_id, paciente_id, profesional_id, agenda_cita_id, tipo, estado, iniciado_en, firmado_en, firma_hash`,
			tenantID, pacienteID, userID, agendaCitaID, tipo,
		)
		return qerr
	})
	return out, err
}

func AtenderAgendaCita(ctx context.Context, tenantID, citaID, userID int64) (EncuentroRecord, error) {
	var out EncuentroRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		cita, err := db.SelectOne[AgendaCita](txCtx,
			`select id, tenant_id, paciente_id, profesional_id, consultorio_id, tipo, estado, inicia_en, termina_en, motivo, prospecto_nombre
			 from salud.agenda_citas where tenant_id = ? and id = ?`,
			tenantID, citaID,
		)
		if err != nil {
			return err
		}
		if cita.PacienteID == nil || *cita.PacienteID <= 0 {
			return errors.New("la cita no tiene un paciente vinculado en el expediente")
		}

		existing, err := db.Select[EncuentroRecord](txCtx,
			`select id, tenant_id, paciente_id, profesional_id, agenda_cita_id, tipo, estado, iniciado_en, firmado_en, firma_hash
			 from salud.encuentros_clinicos where tenant_id = ? and agenda_cita_id = ? limit 1`,
			tenantID, citaID,
		)
		if err != nil {
			return err
		}
		if len(existing) > 0 {
			out = existing[0]
			_, _ = db.Exec(txCtx,
				`update salud.agenda_citas
				 set estado = case when estado in ('programada','confirmada','reprogramada','llego') then 'en_consulta' else estado end,
				     en_consulta_en = coalesce(en_consulta_en, now()),
				     updated_at = now()
				 where tenant_id = ? and id = ?`,
				tenantID, citaID,
			)
			return nil
		}

		out, err = db.SelectOne[EncuentroRecord](txCtx,
			`insert into salud.encuentros_clinicos
			 (tenant_id, paciente_id, profesional_id, agenda_cita_id, tipo, estado, iniciado_en, created_at, updated_at)
			 values (?, ?, ?, ?, 'consulta', 'borrador', now(), now(), now())
			 returning id, tenant_id, paciente_id, profesional_id, agenda_cita_id, tipo, estado, iniciado_en, firmado_en, firma_hash`,
			tenantID, *cita.PacienteID, userID, citaID,
		)
		if err != nil {
			return err
		}
		_, _ = db.Exec(txCtx,
			`update salud.agenda_citas
			 set estado = 'en_consulta',
			     en_consulta_en = coalesce(en_consulta_en, now()),
			     updated_at = now()
			 where tenant_id = ? and id = ?`,
			tenantID, citaID,
		)
		return nil
	})
	return out, err
}

// FinalizarAgendaCita closes the linked encounter and transitions the appointment to
// fin_consulta (when payment is pending) or completada (when paid or included in a package).
func FinalizarAgendaCita(ctx context.Context, tenantID, citaID int64, pagoEstado string) (AgendaCita, error) {
	ps := strings.ToLower(strings.TrimSpace(pagoEstado))
	if ps != "pagado" && ps != "incluido_paquete" {
		ps = "pendiente"
	}
	nextEstado := "fin_consulta"
	if ps == "pagado" || ps == "incluido_paquete" {
		nextEstado = "completada"
	}
	var out AgendaCita
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[AgendaCita](txCtx,
			`update salud.agenda_citas
			 set estado = ?,
			     pago_estado = ?,
			     fin_consulta_en = coalesce(fin_consulta_en, now()),
			     updated_at = now()
			 where tenant_id = ? and id = ?
			 returning id, tenant_id, paciente_id, profesional_id, consultorio_id, tipo, estado, inicia_en, termina_en, motivo, prospecto_nombre,
			           llego_en, en_consulta_en, fin_consulta_en, coalesce(pago_estado, 'pendiente') as pago_estado,
			           google_event_id, google_calendar_id, google_meet_url, google_synced_at`,
			nextEstado, ps, tenantID, citaID,
		)
		if qerr != nil {
			return qerr
		}
		_, _ = db.Exec(txCtx,
			`update salud.encuentros_clinicos
			 set estado = 'completado', updated_at = now()
			 where tenant_id = ? and agenda_cita_id = ? and estado = 'borrador'`,
			tenantID, citaID,
		)
		return nil
	})
	return out, err
}

func ListPatientConsentimientos(ctx context.Context, tenantID, pacienteID int64, limit int) ([]ConsentimientoRecord, error) {
	limit = clampLimit(limit, 25, 100)
	return SelectInTenant[ConsentimientoRecord](ctx, tenantID,
		`select id, tenant_id, paciente_id, encuentro_id, tipo, contenido, estado, firmado_por, firmado_en, firma_hash, coalesce(created_at, now()) as created_at
		 from salud.consentimientos where tenant_id = ? and paciente_id = ? order by id desc limit ?`,
		tenantID, pacienteID, limit,
	)
}

func CreateConsentimiento(ctx context.Context, tenantID, userID, pacienteID int64, tipo, contenido string, firmar bool) (ConsentimientoRecord, error) {
	tipo = strings.TrimSpace(tipo)
	contenido = strings.TrimSpace(contenido)
	estado := "borrador"
	var firmadoPor *int64
	var firmadoEn *time.Time
	var firmaHash *string
	if firmar {
		estado = "firmado"
		now := time.Now().UTC()
		firmadoPor = &userID
		firmadoEn = &now
		sum := sha256.Sum256([]byte(fmt.Sprintf("%d|%d|%s|%s|%s", tenantID, pacienteID, tipo, contenido, now.Format(time.RFC3339Nano))))
		h := hex.EncodeToString(sum[:])
		firmaHash = &h
	}
	var out ConsentimientoRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[ConsentimientoRecord](txCtx,
			`insert into salud.consentimientos
			 (tenant_id, paciente_id, tipo, contenido, estado, firmado_por, firmado_en, firma_hash, created_at, updated_at)
			 values (?, ?, ?, ?, ?, ?, ?, ?, now(), now())
			 returning id, tenant_id, paciente_id, encuentro_id, tipo, contenido, estado, firmado_por, firmado_en, firma_hash, coalesce(created_at, now()) as created_at`,
			tenantID, pacienteID, tipo, contenido, estado, firmadoPor, firmadoEn, firmaHash,
		)
		return qerr
	})
	return out, err
}

func ListPatientSignosVitales(ctx context.Context, tenantID, pacienteID int64, limit int) ([]SignosVitalesRecord, error) {
	limit = clampLimit(limit, 25, 100)
	return SelectInTenant[SignosVitalesRecord](ctx, tenantID,
		`select sv.id, sv.consulta_id, sv.paciente_id, sv.peso::float8 as peso, sv.talla::float8 as talla,
		        sv.temperatura::float8 as temperatura, sv.tension_arterial, sv.frecuencia_cardiaca,
		        sv.frecuencia_respiratoria, sv.spo2, sv.imc::float8 as imc, coalesce(sv.created_at, now()) as created_at
		 from salud.signos_vitales sv
		 join salud.pacientes p on p.id = sv.paciente_id
		 where p.tenant_id = ? and sv.paciente_id = ? order by sv.id desc limit ?`,
		tenantID, pacienteID, limit,
	)
}

func CreateSignosVitales(ctx context.Context, tenantID, userID int64, in CreateSignosVitalesInput) (SignosVitalesRecord, error) {
	var out SignosVitalesRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		type idRow struct {
			ID int64 `db:"id"`
		}
		medicos, err := db.Select[idRow](txCtx,
			`select id from salud.medicos where tenant_id = ? and deleted_at is null order by id asc limit 1`,
			tenantID,
		)
		if err != nil {
			return err
		}
		var medicoID int64
		if len(medicos) > 0 {
			medicoID = medicos[0].ID
		} else {
			med, err := db.SelectOne[idRow](txCtx,
				`insert into salud.medicos (tenant_id, especialidad, created_at, updated_at)
				 values (?, 'Medicina General', now(), now()) returning id`,
				tenantID,
			)
			if err != nil {
				return err
			}
			medicoID = med.ID
		}

		consulta, err := db.SelectOne[idRow](txCtx,
			`insert into salud.consultas (tenant_id, paciente_id, medico_id, motivo_consulta, created_at, updated_at)
			 values (?, ?, ?, 'Toma de signos vitales', now(), now())
			 returning id`,
			tenantID, in.PacienteID, medicoID,
		)
		if err != nil {
			return err
		}
		out, err = db.SelectOne[SignosVitalesRecord](txCtx,
			`insert into salud.signos_vitales
			 (consulta_id, paciente_id, peso, talla, temperatura, tension_arterial, frecuencia_cardiaca, frecuencia_respiratoria, created_at, updated_at)
			 values (?, ?, ?, ?, ?, ?, ?, ?, now(), now())
			 returning id, consulta_id, paciente_id, peso::float8 as peso, talla::float8 as talla,
			           temperatura::float8 as temperatura, tension_arterial, frecuencia_cardiaca,
			           frecuencia_respiratoria, coalesce(created_at, now()) as created_at`,
			consulta.ID, in.PacienteID, in.Peso, in.Talla, in.Temperatura,
			nullableStr(in.TensionArterial), in.FrecuenciaCardiaca, in.FrecuenciaRespiratoria,
		)
		return err
	})
	return out, err
}

func ListPatientNotes(ctx context.Context, tenantID, pacienteID int64, limit int) ([]ClinicalNoteRecord, error) {
	limit = clampLimit(limit, 25, 100)
	return SelectInTenant[ClinicalNoteRecord](ctx, tenantID,
		`select id, tenant_id, paciente_id, autor_id, tipo_nota, contenido, version, estado, firmada_en, firma_hash, created_at
		 from salud.notas_clinicas where tenant_id = ? and paciente_id = ? order by id desc limit ?`,
		tenantID, pacienteID, limit,
	)
}

func SearchCIE10Catalog(ctx context.Context, q string, limit int) ([]CIE10CatalogItem, error) {
	limit = clampLimit(limit, 25, 100)
	q = strings.TrimSpace(q)
	conn := Conn(ctx)
	if q == "" {
		return db.Select[CIE10CatalogItem](conn,
			`select id, clave, descripcion, sexo_permitido, edad_minima, edad_maxima, vigente
			 from salud.cie10_catalog where vigente = true order by clave asc limit ?`,
			limit,
		)
	}
	like := "%" + q + "%"
	return db.Select[CIE10CatalogItem](conn,
		`select id, clave, descripcion, sexo_permitido, edad_minima, edad_maxima, vigente
		 from salud.cie10_catalog
		 where vigente = true and (clave ilike ? or descripcion ilike ?)
		 order by clave asc limit ?`,
		like, like, limit,
	)
}

func setRLSUser(txCtx context.Context, userID int64) error {
	_, err := db.Exec(txCtx, `select set_config('app.current_user_id', ?, true)`, fmt.Sprintf("%d", userID))
	return err
}

func ListCertificadosSafe(ctx context.Context, tenantID, userID int64) ([]CertificadoProfesionalSafe, error) {
	var out []CertificadoProfesionalSafe
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		if err := setRLSUser(txCtx, userID); err != nil {
			return err
		}
		var qerr error
		out, qerr = db.Select[CertificadoProfesionalSafe](txCtx,
			`select id, tenant_id, user_id, fingerprint, certificate, disabled_at, coalesce(created_at, now()) as created_at
			 from salud.certificados_profesionales where tenant_id = ? and user_id = ? order by id desc`,
			tenantID, userID,
		)
		return qerr
	})
	return out, err
}

func EnrollCertificado(ctx context.Context, tenantID, userID int64, certPEM, encryptedKeyEnvelope string) (CertificadoProfesionalSafe, error) {
	sum := sha256.Sum256([]byte(strings.TrimSpace(certPEM)))
	fp := hex.EncodeToString(sum[:])
	var out CertificadoProfesionalSafe
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		if err := setRLSUser(txCtx, userID); err != nil {
			return err
		}
		var qerr error
		out, qerr = db.SelectOne[CertificadoProfesionalSafe](txCtx,
			`insert into salud.certificados_profesionales
			 (tenant_id, user_id, fingerprint, certificate, private_key_envelope, created_at, updated_at)
			 values (?, ?, ?, ?, ?, now(), now())
			 returning id, tenant_id, user_id, fingerprint, certificate, disabled_at, coalesce(created_at, now()) as created_at`,
			tenantID, userID, fp, strings.TrimSpace(certPEM), nullableStr(encryptedKeyEnvelope),
		)
		return qerr
	})
	return out, err
}

func DisableCertificado(ctx context.Context, tenantID, userID, certID int64) (CertificadoProfesionalSafe, error) {
	var out CertificadoProfesionalSafe
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		if err := setRLSUser(txCtx, userID); err != nil {
			return err
		}
		var qerr error
		out, qerr = db.SelectOne[CertificadoProfesionalSafe](txCtx,
			`update salud.certificados_profesionales set disabled_at = now(), updated_at = now()
			 where tenant_id = ? and user_id = ? and id = ?
			 returning id, tenant_id, user_id, fingerprint, certificate, disabled_at, coalesce(created_at, now()) as created_at`,
			tenantID, userID, certID,
		)
		return qerr
	})
	return out, err
}

func ListFirmasAvanzadas(ctx context.Context, tenantID int64, limit int) ([]FirmaAvanzadaRecord, error) {
	limit = clampLimit(limit, 25, 100)
	return SelectInTenant[FirmaAvanzadaRecord](ctx, tenantID,
		`select id, tenant_id, nota_id, user_id, certificado_id, document_hash, evidence, created_at
		 from salud.firmas_avanzadas where tenant_id = ? order by id desc limit ?`,
		tenantID, limit,
	)
}

func SignNoteAdvanced(ctx context.Context, tenantID, userID, notaID, certID int64) (FirmaAvanzadaRecord, error) {
	var out FirmaAvanzadaRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		if err := setRLSUser(txCtx, userID); err != nil {
			return err
		}
		cert, err := db.SelectOne[CertificadoProfesionalSafe](txCtx,
			`select id, tenant_id, user_id, fingerprint, certificate, disabled_at, coalesce(created_at, now()) as created_at
			 from salud.certificados_profesionales where tenant_id = ? and id = ? and user_id = ?`,
			tenantID, certID, userID,
		)
		if err != nil {
			return err
		}
		if cert.DisabledAt != nil {
			return ErrCertDisabled
		}

		note, err := db.SelectOne[ClinicalNoteRecord](txCtx,
			`select id, tenant_id, paciente_id, autor_id, tipo_nota, contenido, version, estado, firmada_en, firma_hash, created_at
			 from salud.notas_clinicas where tenant_id = ? and id = ?`,
			tenantID, notaID,
		)
		if err != nil {
			return err
		}

		now := time.Now().UTC()
		docSum := sha256.Sum256([]byte(fmt.Sprintf("%d|%d|%s|%s|%d", note.TenantID, note.ID, note.TipoNota, note.Contenido, note.Version)))
		docHash := hex.EncodeToString(docSum[:])

		evBytes, _ := json.Marshal(map[string]any{
			"algorithm":   "SHA-256/CMS-Envelope",
			"fingerprint": cert.Fingerprint,
			"nota_id":     note.ID,
			"signed_by":   userID,
			"signed_at":   now.Format(time.RFC3339),
		})

		out, err = db.SelectOne[FirmaAvanzadaRecord](txCtx,
			`insert into salud.firmas_avanzadas
			 (tenant_id, nota_id, user_id, certificado_id, document_hash, evidence, created_at)
			 values (?, ?, ?, ?, ?, ?, now())
			 returning id, tenant_id, nota_id, user_id, certificado_id, document_hash, evidence, created_at`,
			tenantID, notaID, userID, certID, docHash, string(evBytes),
		)
		return err
	})
	return out, err
}

func ListRevisionesJuridicas(ctx context.Context, tenantID int64) ([]RevisionJuridicaRecord, error) {
	return SelectInTenant[RevisionJuridicaRecord](ctx, tenantID,
		`select id, tenant_id, user_id, scope, decision, evidence, valid_until, created_at
		 from salud.revisiones_juridicas where tenant_id = ? order by id desc`,
		tenantID,
	)
}

func CreateRevisionJuridica(ctx context.Context, tenantID, userID int64, scope, decision, evidence string, validDays int) (RevisionJuridicaRecord, error) {
	if validDays <= 0 {
		validDays = 365
	}
	if strings.TrimSpace(decision) == "" {
		decision = "registrada"
	}
	validUntil := time.Now().UTC().AddDate(0, 0, validDays)
	var out RevisionJuridicaRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[RevisionJuridicaRecord](txCtx,
			`insert into salud.revisiones_juridicas
			 (tenant_id, user_id, scope, decision, evidence, valid_until, created_at)
			 values (?, ?, ?, ?, ?, ?, now())
			 returning id, tenant_id, user_id, scope, decision, evidence, valid_until, created_at`,
			tenantID, userID, strings.TrimSpace(scope), strings.TrimSpace(decision), strings.TrimSpace(evidence), validUntil,
		)
		return qerr
	})
	return out, err
}

// PatientBirthDates returns the birth dates (YYYY-MM-DD) of the given patients of one clinic, for
// pickers that list PatientSummary rows but show the date before saving.
func PatientBirthDates(ctx context.Context, tenantID int64, ids []int64) (map[int64]string, error) {
	out := make(map[int64]string, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	parts := make([]string, 0, len(ids))
	for _, id := range ids {
		parts = append(parts, strconv.FormatInt(id, 10))
	}
	type row struct {
		ID              int64   `db:"id"`
		FechaNacimiento *string `db:"fecha_nacimiento"`
	}
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		rows, err := db.Select[row](txCtx,
			`select id, to_char(fecha_nacimiento, 'YYYY-MM-DD') as fecha_nacimiento
			 from salud.pacientes
			 where tenant_id = ? and deleted_at is null and id = any(string_to_array(?, ',')::bigint[])`,
			tenantID, strings.Join(parts, ","),
		)
		if err != nil {
			return err
		}
		for _, r := range rows {
			if r.FechaNacimiento != nil && *r.FechaNacimiento != "" {
				out[r.ID] = *r.FechaNacimiento
			}
		}
		return nil
	})
	return out, err
}
