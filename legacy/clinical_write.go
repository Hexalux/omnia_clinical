package legacy

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
)

var ErrNoteAlreadySigned = errors.New("la nota clínica ya fue firmada y es inmutable")

type CreatePatientInput struct {
	Nombres                string  `json:"nombres"`
	Apellidos              string  `json:"apellidos"`
	FechaNacimiento        string  `json:"fecha_nacimiento"` // YYYY-MM-DD
	Sexo                   string  `json:"sexo"`             // M, F, I
	CURP                   string  `json:"curp,omitempty"`
	Telefono               string  `json:"telefono,omitempty"`
	Email                  string  `json:"email,omitempty"`
	EntidadResidenciaClave string  `json:"entidad_residencia_clave,omitempty"`
	DerechohabienciaClave  string  `json:"derechohabiencia_clave,omitempty"`
	CodigoPostal           string  `json:"codigo_postal,omitempty"`
}

type CreateNoteInput struct {
	EncuentroID int64  `json:"encuentro_id,omitempty"`
	PacienteID  int64  `json:"paciente_id"`
	TipoNota    string `json:"tipo_nota"`
	Contenido   string `json:"contenido"`
}

type CreateCitaInput struct {
	PacienteID      *int64 `json:"paciente_id,omitempty"`
	ProfesionalID   int64  `json:"profesional_id"`
	ConsultorioID   *int64 `json:"consultorio_id,omitempty"`
	Tipo            string `json:"tipo,omitempty"`
	IniciaEn        string `json:"inicia_en"`  // RFC3339
	TerminaEn       string `json:"termina_en"` // RFC3339
	Motivo          string `json:"motivo,omitempty"`
	ProspectoNombre string `json:"prospecto_nombre,omitempty"`
}

type CreateUrgenciasInput struct {
	PacienteID int64  `json:"paciente_id"`
	Prioridad  string `json:"prioridad"` // rojo, naranja, amarillo, verde, azul
	Motivo     string `json:"motivo"`
}

type CreateLabOrderInput struct {
	PacienteID           int64  `json:"paciente_id"`
	Folio                string `json:"folio,omitempty"`
	Prioridad            string `json:"prioridad,omitempty"`
	IndicacionesClinicas string `json:"indicaciones_clinicas,omitempty"`
}

func nullableStr(s string) *string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return &s
}

func CreatePatient(ctx context.Context, tenantID int64, in CreatePatientInput) (PatientSummary, error) {
	var encCURP *string
	if strings.TrimSpace(in.CURP) != "" {
		c, err := crypt.EncryptString(ctx, strings.ToUpper(strings.TrimSpace(in.CURP)))
		if err != nil {
			return PatientSummary{}, err
		}
		encCURP = &c
	}

	var out PatientSummary
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[PatientSummary](txCtx,
			`insert into salud.pacientes
			 (tenant_id, nombres, apellidos, curp, fecha_nacimiento, sexo, telefono, email,
			  entidad_residencia_clave, derechohabiencia_clave, codigo_postal, created_at, updated_at)
			 values (?, ?, ?, ?, ?::date, ?, ?, ?, ?, ?, ?, now(), now())
			 returning id, tenant_id, nombres, apellidos, sexo, telefono, entidad_residencia_clave, derechohabiencia_clave, codigo_postal`,
			tenantID,
			strings.TrimSpace(in.Nombres),
			strings.TrimSpace(in.Apellidos),
			encCURP,
			strings.TrimSpace(in.FechaNacimiento),
			strings.ToUpper(strings.TrimSpace(in.Sexo)),
			nullableStr(in.Telefono),
			nullableStr(in.Email),
			nullableStr(in.EntidadResidenciaClave),
			nullableStr(in.DerechohabienciaClave),
			nullableStr(in.CodigoPostal),
		)
		return qerr
	})
	return out, err
}

func CreateClinicalNote(ctx context.Context, tenantID, authorID int64, in CreateNoteInput) (ClinicalNoteRecord, error) {
	var out ClinicalNoteRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		encuentroID := in.EncuentroID
		if encuentroID <= 0 {
			type idRow struct {
				ID int64 `db:"id"`
			}
			r, err := db.SelectOne[idRow](txCtx,
				`insert into salud.encuentros_clinicos (tenant_id, paciente_id, profesional_id, tipo, estado, iniciado_en, created_at, updated_at)
				 values (?, ?, ?, 'consulta', 'abierto', now(), now(), now())
				 returning id`,
				tenantID, in.PacienteID, authorID,
			)
			if err != nil {
				return err
			}
			encuentroID = r.ID
		}

		var qerr error
		out, qerr = db.SelectOne[ClinicalNoteRecord](txCtx,
			`insert into salud.notas_clinicas
			 (tenant_id, encuentro_id, paciente_id, autor_id, tipo_nota, contenido, version, estado, created_at, updated_at)
			 values (?, ?, ?, ?, ?, ?, 1, 'borrador', now(), now())
			 returning id, tenant_id, paciente_id, autor_id, tipo_nota, contenido, version, estado, firmada_en, firma_hash, created_at`,
			tenantID, encuentroID, in.PacienteID, authorID, strings.TrimSpace(in.TipoNota), strings.TrimSpace(in.Contenido),
		)
		return qerr
	})
	return out, err
}

func SignClinicalNote(ctx context.Context, tenantID, noteID, signerID int64) (ClinicalNoteRecord, error) {
	var out ClinicalNoteRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		note, err := db.SelectOne[ClinicalNoteRecord](txCtx,
			`select id, tenant_id, paciente_id, autor_id, tipo_nota, contenido, version, estado, firmada_en, firma_hash, created_at
			 from salud.notas_clinicas where tenant_id = ? and id = ? for update`,
			tenantID, noteID,
		)
		if err != nil {
			return err
		}
		if note.FirmadaEn != nil || note.Estado == "firmada" {
			return ErrNoteAlreadySigned
		}

		now := time.Now().UTC()
		sum := sha256.Sum256([]byte(fmt.Sprintf("%d|%d|%d|%s|%s|%s",
			tenantID, note.ID, signerID, note.TipoNota, note.Contenido, now.Format(time.RFC3339Nano))))
		h := hex.EncodeToString(sum[:])

		out, err = db.SelectOne[ClinicalNoteRecord](txCtx,
			`update salud.notas_clinicas
			 set estado = 'firmada', firmada_en = ?, firmada_por = ?, firma_hash = ?, updated_at = now()
			 where tenant_id = ? and id = ?
			 returning id, tenant_id, paciente_id, autor_id, tipo_nota, contenido, version, estado, firmada_en, firma_hash, created_at`,
			now, signerID, h, tenantID, noteID,
		)
		return err
	})
	return out, err
}

func CreateAgendaCita(ctx context.Context, tenantID, requesterID int64, in CreateCitaInput) (AgendaCita, error) {
	inicia, err := time.Parse(time.RFC3339, strings.TrimSpace(in.IniciaEn))
	if err != nil {
		return AgendaCita{}, fmt.Errorf("inicia_en debe estar en formato RFC3339: %w", err)
	}
	termina, err := time.Parse(time.RFC3339, strings.TrimSpace(in.TerminaEn))
	if err != nil || !termina.After(inicia) {
		return AgendaCita{}, errors.New("termina_en debe ser RFC3339 y posterior a inicia_en")
	}
	tipo := strings.TrimSpace(in.Tipo)
	if tipo == "" {
		tipo = "consulta"
	}

	var out AgendaCita
	err = WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[AgendaCita](txCtx,
			`insert into salud.agenda_citas
			 (tenant_id, paciente_id, profesional_id, solicitada_por, consultorio_id, tipo, estado, inicia_en, termina_en, motivo, prospecto_nombre, created_at, updated_at)
			 values (?, ?, ?, ?, ?, ?, 'programada', ?, ?, ?, ?, now(), now())
			 returning id, tenant_id, paciente_id, profesional_id, consultorio_id, tipo, estado, inicia_en, termina_en, motivo, prospecto_nombre`,
			tenantID, in.PacienteID, in.ProfesionalID, requesterID, in.ConsultorioID, tipo, inicia, termina, nullableStr(in.Motivo), nullableStr(in.ProspectoNombre),
		)
		return qerr
	})
	return out, err
}

func CreateUrgenciasEpisode(ctx context.Context, tenantID, userID int64, in CreateUrgenciasInput) (UrgenciasEpisode, error) {
	prioridad := strings.ToLower(strings.TrimSpace(in.Prioridad))
	if prioridad == "" {
		prioridad = "amarillo"
	}
	var out UrgenciasEpisode
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[UrgenciasEpisode](txCtx,
			`insert into public.urgencias_episodios
			 (tenant_id, paciente_id, atendido_por, prioridad, estado, motivo, created_at, updated_at)
			 values (?, ?, ?, ?, 'triage', ?, now(), now())
			 returning id, tenant_id, paciente_id, prioridad, estado, motivo, disposicion, created_at`,
			tenantID, in.PacienteID, userID, prioridad, strings.TrimSpace(in.Motivo),
		)
		return qerr
	})
	return out, err
}

func CreateLabOrder(ctx context.Context, tenantID, requesterID int64, in CreateLabOrderInput) (LabOrderRecord, error) {
	folio := strings.TrimSpace(in.Folio)
	if folio == "" {
		folio = fmt.Sprintf("LAB-%s-%04d", time.Now().Format("20060102"), time.Now().UnixNano()%10000)
	}
	prioridad := strings.TrimSpace(in.Prioridad)
	if prioridad == "" {
		prioridad = "normal"
	}
	var out LabOrderRecord
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[LabOrderRecord](txCtx,
			`insert into salud.lab_ordenes
			 (tenant_id, folio, paciente_id, solicitado_por, prioridad, estado, indicaciones_clinicas, solicitada_en, created_at, updated_at)
			 values (?, ?, ?, ?, ?, 'solicitada', ?, now(), now(), now())
			 returning id, tenant_id, folio, paciente_id, prioridad, estado, solicitada_en, completada_en`,
			tenantID, folio, in.PacienteID, requesterID, prioridad, nullableStr(in.IndicacionesClinicas),
		)
		return qerr
	})
	return out, err
}
