package actions

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.laravel.com/db"

	"app/tenancy"
)

type VaccineScheduleEntry struct {
	Code           string `json:"code"`
	Name           string `json:"name"`
	DoseLabel      string `json:"dose_label"`
	RecommendedAge string `json:"recommended_age"`
	Route          string `json:"route"`
	Site           string `json:"site"`
}

// NationalVaccineSchedule mirrors the Mexican Cartilla Nacional de Salud
// immunization schedule for children under 5 (NOM-031-SSA2-1999).
var NationalVaccineSchedule = []VaccineScheduleEntry{
	{Code: "bcg", Name: "BCG (Tuberculosis meníngea)", DoseLabel: "Única", RecommendedAge: "Al nacer", Route: "Intradérmica", Site: "Brazo derecho (región deltoidea)"},
	{Code: "hepb", Name: "Hepatitis B", DoseLabel: "1ra", RecommendedAge: "Al nacer", Route: "Intramuscular", Site: "Vasto externo muslo izquierdo"},
	{Code: "hexavalente", Name: "Hexavalente Acelular (DTaP-VIP-Hib-HB)", DoseLabel: "1ra", RecommendedAge: "2 meses", Route: "Intramuscular", Site: "Vasto externo muslo derecho"},
	{Code: "hexavalente", Name: "Hexavalente Acelular (DTaP-VIP-Hib-HB)", DoseLabel: "2da", RecommendedAge: "4 meses", Route: "Intramuscular", Site: "Vasto externo muslo derecho"},
	{Code: "hexavalente", Name: "Hexavalente Acelular (DTaP-VIP-Hib-HB)", DoseLabel: "3ra", RecommendedAge: "6 meses", Route: "Intramuscular", Site: "Vasto externo muslo derecho"},
	{Code: "hexavalente", Name: "Hexavalente Acelular (DTaP-VIP-Hib-HB)", DoseLabel: "Refuerzo", RecommendedAge: "18 meses", Route: "Intramuscular", Site: "Vasto externo / deltoides"},
	{Code: "rotavirus", Name: "Rotavirus", DoseLabel: "1ra", RecommendedAge: "2 meses", Route: "Oral", Site: "Vía oral"},
	{Code: "rotavirus", Name: "Rotavirus", DoseLabel: "2da", RecommendedAge: "4 meses", Route: "Oral", Site: "Vía oral"},
	{Code: "neumococo", Name: "Neumococo conjugada", DoseLabel: "1ra", RecommendedAge: "2 meses", Route: "Intramuscular", Site: "Vasto externo muslo izquierdo"},
	{Code: "neumococo", Name: "Neumococo conjugada", DoseLabel: "2da", RecommendedAge: "4 meses", Route: "Intramuscular", Site: "Vasto externo muslo izquierdo"},
	{Code: "neumococo", Name: "Neumococo conjugada", DoseLabel: "Refuerzo", RecommendedAge: "12 meses", Route: "Intramuscular", Site: "Vasto externo muslo izquierdo"},
	{Code: "influenza", Name: "Influenza estacional", DoseLabel: "1ra", RecommendedAge: "6 meses", Route: "Intramuscular", Site: "Vasto externo muslo"},
	{Code: "influenza", Name: "Influenza estacional", DoseLabel: "2da", RecommendedAge: "7 meses", Route: "Intramuscular", Site: "Vasto externo muslo"},
	{Code: "srp", Name: "SRP (Sarampión, Rubéola, Parotiditis)", DoseLabel: "1ra", RecommendedAge: "12 meses", Route: "Subcutánea", Site: "Brazo izquierdo (región deltoidea)"},
	{Code: "srp", Name: "SRP (Sarampión, Rubéola, Parotiditis)", DoseLabel: "2da", RecommendedAge: "18 meses / 6 años", Route: "Subcutánea", Site: "Brazo izquierdo (región deltoidea)"},
	{Code: "dpt", Name: "DPT (Difteria, Tos ferina, Tétanos)", DoseLabel: "Refuerzo", RecommendedAge: "4 años", Route: "Intramuscular", Site: "Brazo izquierdo (región deltoidea)"},
}

type PatientVaccination struct {
	ID                   int64     `json:"id" db:"id"`
	TenantID             int64     `json:"tenant_id" db:"tenant_id"`
	PacienteID           int64     `json:"paciente_id" db:"paciente_id"`
	VaccineCode          string    `json:"vaccine_code" db:"vaccine_code"`
	VaccineName          string    `json:"vaccine_name" db:"vaccine_name"`
	DoseLabel            string    `json:"dose_label" db:"dose_label"`
	RecommendedAge       *string   `json:"recommended_age" db:"recommended_age"`
	AppliedAt            *string   `json:"applied_at" db:"applied_at"`
	LotNumber            *string   `json:"lot_number" db:"lot_number"`
	ExpiresOn            *string   `json:"expires_on" db:"expires_on"`
	Site                 *string   `json:"site" db:"site"`
	Route                *string   `json:"route" db:"route"`
	NextDoseAt           *string   `json:"next_dose_at" db:"next_dose_at"`
	Status               string    `json:"status" db:"status"`
	ESAVINotes           *string   `json:"esavi_notes" db:"esavi_notes"`
	AdministeredByUserID *int64    `json:"administered_by_user_id" db:"administered_by_user_id"`
	Notes                *string   `json:"notes" db:"notes"`
	CreatedAt            time.Time `json:"created_at" db:"created_at"`
}

type RecordVaccinationInput struct {
	TenantID             int64
	PacienteID           int64
	VaccineCode          string
	VaccineName          string
	DoseLabel            string
	RecommendedAge       string
	AppliedAt            string
	LotNumber            string
	ExpiresOn            string
	Site                 string
	Route                string
	NextDoseAt           string
	Status               string
	ESAVINotes           string
	AdministeredByUserID int64
	Notes                string
}

func ListPatientVaccinations(ctx context.Context, tenantID, pacienteID int64) ([]PatientVaccination, error) {
	if tenantID <= 0 || pacienteID <= 0 {
		return []PatientVaccination{}, nil
	}
	var out []PatientVaccination
	err := tenancy.RunInTenant(ctx, tenantID, nil, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.Select[PatientVaccination](txCtx,
			`select id, tenant_id, paciente_id, vaccine_code, vaccine_name, dose_label,
			        recommended_age, applied_at::text as applied_at, lot_number, expires_on::text as expires_on,
			        site, route, next_dose_at::text as next_dose_at, status, esavi_notes,
			        administered_by_user_id, notes, created_at
			 from public.patient_vaccinations
			 where tenant_id = ? and paciente_id = ?
			 order by coalesce(applied_at, created_at::date) desc, id desc`,
			tenantID, pacienteID,
		)
		return qerr
	})
	if out == nil {
		out = []PatientVaccination{}
	}
	return out, err
}

func RecordPatientVaccination(ctx context.Context, in RecordVaccinationInput) (PatientVaccination, error) {
	if in.TenantID <= 0 || in.PacienteID <= 0 {
		return PatientVaccination{}, errors.New("paciente o clínica inválidos")
	}
	code := strings.ToLower(strings.TrimSpace(in.VaccineCode))
	name := strings.TrimSpace(in.VaccineName)
	dose := strings.TrimSpace(in.DoseLabel)
	if name == "" || dose == "" {
		return PatientVaccination{}, errors.New("el biológico y la dosis son obligatorios")
	}
	if code == "" {
		code = "otra"
	}
	status := strings.ToLower(strings.TrimSpace(in.Status))
	switch status {
	case "applied", "pending", "deferred":
	default:
		status = "applied"
	}

	appliedAt := strings.TrimSpace(in.AppliedAt)
	if appliedAt == "" && status == "applied" {
		appliedAt = time.Now().UTC().Format("2006-01-02")
	}

	var out PatientVaccination
	err := tenancy.RunInTenant(ctx, in.TenantID, nil, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[PatientVaccination](txCtx,
			`insert into public.patient_vaccinations (
				tenant_id, paciente_id, vaccine_code, vaccine_name, dose_label,
				recommended_age, applied_at, lot_number, expires_on, site, route,
				next_dose_at, status, esavi_notes, administered_by_user_id, notes, created_at, updated_at
			) values (
				?, ?, ?, ?, ?,
				nullif(?, ''), nullif(?, '')::date, nullif(?, ''), nullif(?, '')::date, nullif(?, ''), nullif(?, ''),
				nullif(?, '')::date, ?, nullif(?, ''), nullif(?, 0), nullif(?, ''), now(), now()
			)
			returning id, tenant_id, paciente_id, vaccine_code, vaccine_name, dose_label,
			          recommended_age, applied_at::text as applied_at, lot_number, expires_on::text as expires_on,
			          site, route, next_dose_at::text as next_dose_at, status, esavi_notes,
			          administered_by_user_id, notes, created_at`,
			in.TenantID, in.PacienteID, code, name, dose,
			strings.TrimSpace(in.RecommendedAge), appliedAt, strings.TrimSpace(in.LotNumber),
			strings.TrimSpace(in.ExpiresOn), strings.TrimSpace(in.Site), strings.TrimSpace(in.Route),
			strings.TrimSpace(in.NextDoseAt), status, strings.TrimSpace(in.ESAVINotes),
			in.AdministeredByUserID, strings.TrimSpace(in.Notes),
		)
		return qerr
	})
	return out, err
}

func DeletePatientVaccination(ctx context.Context, tenantID, pacienteID, id int64) error {
	if tenantID <= 0 || pacienteID <= 0 || id <= 0 {
		return errors.New("registro de vacuna inválido")
	}
	return tenancy.RunInTenant(ctx, tenantID, nil, func(txCtx context.Context) error {
		_, err := db.Exec(txCtx,
			`delete from public.patient_vaccinations where tenant_id = ? and paciente_id = ? and id = ?`,
			tenantID, pacienteID, id,
		)
		return err
	})
}
