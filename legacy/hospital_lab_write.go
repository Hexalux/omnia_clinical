package legacy

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/db"
)

var (
	ErrBedNotAvailable            = errors.New("la cama hospitalaria no está disponible")
	ErrAdmissionAlreadyDischarged = errors.New("la admisión hospitalaria ya fue dada de alta")
)

type CreateHospitalBedInput struct {
	Area   string `json:"area"`
	Codigo string `json:"codigo"`
}

type CreateHospitalAdmissionInput struct {
	PacienteID int64 `json:"paciente_id"`
	CamaID     int64 `json:"cama_id"`
}

type DischargeAdmissionInput struct {
	ResumenAlta string `json:"resumen_alta"`
}

type CreateLabResultInput struct {
	PartidaID     int64          `json:"partida_id"`
	MuestraID     int64          `json:"muestra_id"`
	Valores       map[string]any `json:"valores"`
	Observaciones string         `json:"observaciones,omitempty"`
}

type LabResultUUIDRecord struct {
	ID            string     `json:"id" db:"id"`
	TenantID      int64      `json:"tenant_id" db:"tenant_id"`
	OrdenID       int64      `json:"orden_id" db:"orden_id"`
	Version       int        `json:"version" db:"version"`
	Estado        string     `json:"estado" db:"estado"`
	Observaciones *string    `json:"observaciones" db:"observaciones"`
	ResultadoHash *string    `json:"resultado_hash" db:"resultado_hash"`
	ValidadoEn    *time.Time `json:"validado_en" db:"validado_en"`
}

func CreateHospitalBed(ctx context.Context, tenantID int64, in CreateHospitalBedInput) (HospitalBed, error) {
	var out HospitalBed
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = InsertHospitalBed(txCtx, tenantID, in)
		return qerr
	})
	return out, err
}

// InsertHospitalBed inserts a bed inside the tenant transaction carried by txCtx.
func InsertHospitalBed(txCtx context.Context, tenantID int64, in CreateHospitalBedInput) (HospitalBed, error) {
	return db.SelectOne[HospitalBed](txCtx,
		`insert into public.hospital_camas (tenant_id, area, codigo, estado, created_at, updated_at)
		 values (?, ?, ?, 'disponible', now(), now())
		 returning id, tenant_id, area, codigo, estado`,
		tenantID, strings.TrimSpace(in.Area), strings.TrimSpace(in.Codigo),
	)
}

// ErrPatientNotInTenant is returned when the patient does not belong to the clinic.
var ErrPatientNotInTenant = errors.New("el paciente no pertenece a esta clínica")

func AdmitHospitalPatient(ctx context.Context, tenantID int64, in CreateHospitalAdmissionInput) (HospitalAdmission, error) {
	var out HospitalAdmission
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		bed, err := db.SelectOne[HospitalBed](txCtx,
			`select id, tenant_id, area, codigo, estado from public.hospital_camas where tenant_id = ? and id = ? for update`,
			tenantID, in.CamaID,
		)
		if err != nil {
			return err
		}
		if bed.Estado != "disponible" {
			return ErrBedNotAvailable
		}
		// The patient foreign key is checked without row-level security, so confirm the
		// patient belongs to this clinic before admitting them.
		type patientRow struct {
			ID int64 `db:"id"`
		}
		if _, err := db.SelectOne[patientRow](txCtx,
			`select id from salud.pacientes where tenant_id = ? and id = ? and deleted_at is null`,
			tenantID, in.PacienteID,
		); err != nil {
			if db.IsNotFound(err) {
				return ErrPatientNotInTenant
			}
			return err
		}
		if _, err := db.Exec(txCtx,
			`update public.hospital_camas set estado = 'ocupada', updated_at = now() where tenant_id = ? and id = ?`,
			tenantID, in.CamaID,
		); err != nil {
			return err
		}
		out, err = db.SelectOne[HospitalAdmission](txCtx,
			`insert into public.hospital_admisiones (tenant_id, paciente_id, cama_id, estado, ingreso_en, created_at, updated_at)
			 values (?, ?, ?, 'activa', now(), now(), now())
			 returning id, tenant_id, paciente_id, cama_id, estado, ingreso_en, alta_en, resumen_alta`,
			tenantID, in.PacienteID, in.CamaID,
		)
		return err
	})
	return out, err
}

func DischargeHospitalPatient(ctx context.Context, tenantID, admissionID int64, resumenAlta string) (HospitalAdmission, error) {
	var out HospitalAdmission
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		adm, err := db.SelectOne[HospitalAdmission](txCtx,
			`select id, tenant_id, paciente_id, cama_id, estado, ingreso_en, alta_en, resumen_alta
			 from public.hospital_admisiones where tenant_id = ? and id = ? for update`,
			tenantID, admissionID,
		)
		if err != nil {
			return err
		}
		if adm.Estado == "alta" || adm.AltaEn != nil {
			return ErrAdmissionAlreadyDischarged
		}
		out, err = db.SelectOne[HospitalAdmission](txCtx,
			`update public.hospital_admisiones
			 set estado = 'alta', alta_en = now(), resumen_alta = ?, updated_at = now()
			 where tenant_id = ? and id = ?
			 returning id, tenant_id, paciente_id, cama_id, estado, ingreso_en, alta_en, resumen_alta`,
			nullableStr(resumenAlta), tenantID, admissionID,
		)
		if err != nil {
			return err
		}
		if adm.CamaID != nil && *adm.CamaID > 0 {
			_, err = db.Exec(txCtx,
				`update public.hospital_camas set estado = 'disponible', updated_at = now() where tenant_id = ? and id = ?`,
				tenantID, *adm.CamaID,
			)
		}
		return err
	})
	return out, err
}

func RecordLabResult(ctx context.Context, tenantID, ordenID, userID int64, in CreateLabResultInput) (LabResultUUIDRecord, error) {
	rawVals, err := json.Marshal(in.Valores)
	if err != nil {
		return LabResultUUIDRecord{}, err
	}
	resID := uuid.NewString()
	now := time.Now().UTC()
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s|%d|%d|%s|%s", resID, tenantID, ordenID, string(rawVals), now.Format(time.RFC3339Nano))))
	h := hex.EncodeToString(sum[:])

	var out LabResultUUIDRecord
	err = WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		type vRow struct {
			MaxV int `db:"max_v"`
		}
		vr, err := db.SelectOne[vRow](txCtx,
			`select coalesce(max(version),0)::int as max_v from salud.lab_resultados where tenant_id = ? and orden_id = ?`,
			tenantID, ordenID,
		)
		if err != nil {
			return err
		}
		nextVer := vr.MaxV + 1
		out, err = db.SelectOne[LabResultUUIDRecord](txCtx,
			`insert into salud.lab_resultados
			 (id, tenant_id, orden_id, partida_id, muestra_id, version, estado, valores, observaciones, resultado_hash, capturado_por, capturado_en, validado_por, validado_en)
			 values (?::uuid, ?, ?, ?, ?, ?, 'validado', ?::jsonb, ?, ?, ?, ?, ?, ?)
			 returning id::text as id, tenant_id, orden_id, version, estado, observaciones, resultado_hash, validado_en`,
			resID, tenantID, ordenID, in.PartidaID, in.MuestraID, nextVer, string(rawVals), nullableStr(in.Observaciones), h, userID, now, userID, now,
		)
		return err
	})
	return out, err
}
