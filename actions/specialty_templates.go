package actions

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/db"

	"app/legacy"
	"app/security"
)

type SpecialtyDefinition struct {
	Key      string `json:"key"`
	Label    string `json:"label"`
	NormaRef string `json:"norma_ref"`
}

var PrioritySpecialties = map[string]SpecialtyDefinition{
	"nutricion": {
		Key:      "nutricion",
		Label:    "Nutrición y Antropometría",
		NormaRef: "NOM-008-SSA3-2017",
	},
	"odontologia": {
		Key:      "odontologia",
		Label:    "Odontología y Odontograma Digital",
		NormaRef: "NOM-013-SSA2-2015",
	},
	"medicina_interna": {
		Key:      "medicina_interna",
		Label:    "Medicina Interna (Crónicos / SUIVE)",
		NormaRef: "NOM-015-SSA2-2010 / NOM-030-SSA2-2009",
	},
	"fisioterapia": {
		Key:      "fisioterapia",
		Label:    "Fisioterapia y Rehabilitación",
		NormaRef: "NOM-015-SSA3-2012",
	},
	"obstetricia": {
		Key:      "obstetricia",
		Label:    "Obstetricia y Control Prenatal",
		NormaRef: "NOM-007-SSA2-2016",
	},
	"planificacion_familiar": {
		Key:      "planificacion_familiar",
		Label:    "Planificación Familiar y Anticoncepción",
		NormaRef: "NOM-005-SSA-2026",
	},
	"pediatria": {
		Key:      "pediatria",
		Label:    "Pediatría y Control del Niño Sano",
		NormaRef: "NOM-031-SSA2-1999",
	},
	"medicina_familiar": {
		Key:      "medicina_familiar",
		Label:    "Medicina Familiar (Niño Sano / Integral)",
		NormaRef: "NOM-031-SSA2-1999 / NOM-004-SSA3-2012",
	},
	"medicina_estetica": {
		Key:      "medicina_estetica",
		Label:    "Medicina Estética y Mapa Facial",
		NormaRef: "NOM-004-SSA3-2012",
	},
	"psicologia": {
		Key:      "psicologia",
		Label:    "Psicología / Psiquiatría (Escalas)",
		NormaRef: "NOM-025-SSA2-2014",
	},
	"tricologia": {
		Key:      "tricologia",
		Label:    "Tricología y Salud Capilar",
		NormaRef: "NOM-004-SSA3-2012",
	},
	"anestesiologia": {
		Key:      "anestesiologia",
		Label:    "Anestesiología (Pre / Trans / Post)",
		NormaRef: "NOM-006-SSA3-2011",
	},
	"oncologia": {
		Key:      "oncologia",
		Label:    "Oncología y Cuidados Paliativos",
		NormaRef: "NOM-011-SSA3-2014 / NOM-041-SSA2-2011",
	},
	"hemodialisis": {
		Key:      "hemodialisis",
		Label:    "Hemodiálisis y Nefrología",
		NormaRef: "NOM-003-SSA3-2010",
	},
}

type SpecialtyClinicalRecord struct {
	ID               int64     `json:"id" db:"id"`
	TenantID         int64     `json:"tenant_id" db:"tenant_id"`
	PacienteID       int64     `json:"paciente_id" db:"paciente_id"`
	EncuentroID      *int64    `json:"encuentro_id" db:"encuentro_id"`
	AuthorUserID     int64     `json:"author_user_id" db:"author_user_id"`
	SpecialtyKey     string    `json:"specialty_key" db:"specialty_key"`
	NormaRef         string    `json:"norma_ref" db:"norma_ref"`
	DiagnosticoCIE10 *string   `json:"diagnostico_cie10" db:"diagnostico_cie10"`
	PayloadJSON      string    `json:"payload_json" db:"payload_json"`
	Summary          *string   `json:"summary" db:"summary"`
	SignatureHash    string    `json:"signature_hash" db:"signature_hash"`
	CreatedAt        time.Time `json:"created_at" db:"created_at"`
}

type CreateSpecialtyRecordInput struct {
	TenantID         int64
	PacienteID       int64
	EncuentroID      *int64
	AuthorUserID     int64
	SpecialtyKey     string
	DiagnosticoCIE10 string
	Payload          map[string]any
	Summary          string
}

type SUIVE1Row struct {
	CIE10     string `json:"cie10"`
	CLUES     string `json:"clues"`
	Total     int    `json:"total"`
	Masculino int    `json:"masculino"`
	Femenino  int    `json:"femenino"`
	Menor1    int    `json:"menor_1"`
	De1a4     int    `json:"de_1_4"`
	De5a9     int    `json:"de_5_9"`
	De10a14   int    `json:"de_10_14"`
	De15a19   int    `json:"de_15_19"`
	De20a24   int    `json:"de_20_24"`
	De25a44   int    `json:"de_25_44"`
	De45a49   int    `json:"de_45_49"`
	De50a59   int    `json:"de_50_59"`
	De60a64   int    `json:"de_60_64"`
	De65yMas  int    `json:"de_65_mas"`
	Ignorado  int    `json:"ignorado"`
}

func ListSpecialtyDefinitions() []SpecialtyDefinition {
	order := []string{
		"nutricion", "odontologia", "medicina_interna", "fisioterapia",
		"obstetricia", "planificacion_familiar", "pediatria", "medicina_familiar", "medicina_estetica",
		"psicologia", "tricologia", "anestesiologia", "oncologia", "hemodialisis",
	}
	out := make([]SpecialtyDefinition, 0, len(order))
	for _, k := range order {
		if def, ok := PrioritySpecialties[k]; ok {
			out = append(out, def)
		}
	}
	return out
}

func CreateTenantConsultorio(ctx context.Context, tenantID int64, sucursalID *int64, nombre, codigo, especialidad string) (int64, error) {
	nombre = strings.TrimSpace(nombre)
	if tenantID <= 0 || nombre == "" {
		return 0, errors.New("el nombre del consultorio o sala es obligatorio")
	}
	code := strings.ToUpper(strings.TrimSpace(codigo))
	if code == "" {
		return 0, errors.New("el código del consultorio o sala es obligatorio")
	}
	esp := strings.ToLower(strings.TrimSpace(especialidad))
	if _, ok := PrioritySpecialties[esp]; !ok {
		return 0, fmt.Errorf("especialidad NOM no soportada: %s", esp)
	}
	if sucursalID != nil && *sucursalID > 0 {
		type ownRow struct {
			TipoSede string `db:"tipo_sede"`
		}
		own, err := db.SelectOne[ownRow](legacy.Conn(ctx),
			`select coalesce(tipo_sede,'clinica') as tipo_sede from public.sucursales where tenant_id = ? and id = ? limit 1`,
			tenantID, *sucursalID,
		)
		if err != nil {
			return 0, errors.New("la sucursal seleccionada no pertenece a esta clínica")
		}
		if strings.EqualFold(strings.TrimSpace(own.TipoSede), "cedis") {
			return 0, errors.New("no se pueden asignar consultorios médicos a una sede tipo CEDIS / Almacén")
		}
	}

	type idRow struct {
		ID int64 `db:"id"`
	}
	var createdID int64
	if err := legacy.WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		row, err := db.SelectOne[idRow](txCtx,
			`insert into salud.consultorios (tenant_id, sucursal_id, nombre, codigo, especialidad, activo, created_at, updated_at)
			 values (?, ?, ?, ?, ?, true, now(), now())
			 returning id`,
			tenantID, sucursalID, nombre, code, esp,
		)
		if err != nil {
			return err
		}
		createdID = row.ID
		return nil
	}); err != nil {
		return 0, err
	}
	_ = security.RecordAudit(ctx, "tenant.consultorio_created", "salud.consultorios", createdID, map[string]any{
		"nombre":       nombre,
		"codigo":       code,
		"especialidad": esp,
	})
	return createdID, nil
}

// ResolveDefaultSpecialtyForPatient determines which NOM specialty template to pre-select
// when opening a patient's chart: checks latest appointment's consultorio, then latest specialty record,
// then tenant's first configured consultorio specialty.
func ResolveDefaultSpecialtyForPatient(ctx context.Context, tenantID, pacienteID int64) string {
	type espRow struct {
		Esp *string `db:"esp"`
	}
	var resolved string
	_ = legacy.WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		if tableExists(txCtx, "salud.agenda_citas") && tableExists(txCtx, "salud.consultorios") {
			if r, err := db.SelectOne[espRow](txCtx,
				`select co.especialidad as esp
				 from salud.agenda_citas c
				 join salud.consultorios co on co.id = c.consultorio_id
				 where c.tenant_id = ? and c.paciente_id = ? and nullif(trim(co.especialidad),'') is not null
				 order by c.inicia_en desc
				 limit 1`,
				tenantID, pacienteID,
			); err == nil && r.Esp != nil {
				key := strings.ToLower(strings.TrimSpace(*r.Esp))
				if _, ok := PrioritySpecialties[key]; ok {
					resolved = key
					return nil
				}
			}
		}
		return nil
	})
	if resolved != "" {
		return resolved
	}

	if tableExists(ctx, "public.specialty_clinical_records") {
		if r, err := db.SelectOne[espRow](ctx,
			`select specialty_key as esp
			 from public.specialty_clinical_records
			 where tenant_id = ? and paciente_id = ?
			 order by created_at desc
			 limit 1`,
			tenantID, pacienteID,
		); err == nil && r.Esp != nil {
			key := strings.ToLower(strings.TrimSpace(*r.Esp))
			if _, ok := PrioritySpecialties[key]; ok {
				return key
			}
		}
	}

	_ = legacy.WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		if tableExists(txCtx, "salud.consultorios") {
			if r, err := db.SelectOne[espRow](txCtx,
				`select especialidad as esp
				 from salud.consultorios
				 where tenant_id = ? and activo = true and nullif(trim(especialidad),'') is not null
				 order by id asc
				 limit 1`,
				tenantID,
			); err == nil && r.Esp != nil {
				key := strings.ToLower(strings.TrimSpace(*r.Esp))
				if _, ok := PrioritySpecialties[key]; ok {
					resolved = key
					return nil
				}
			}
		}
		return nil
	})
	if resolved != "" {
		return resolved
	}
	return "nutricion"
}

func CreateSpecialtyRecord(ctx context.Context, in CreateSpecialtyRecordInput) (SpecialtyClinicalRecord, error) {
	key := strings.ToLower(strings.TrimSpace(in.SpecialtyKey))
	def, ok := PrioritySpecialties[key]
	if !ok {
		return SpecialtyClinicalRecord{}, fmt.Errorf("especialidad no soportada: %q", in.SpecialtyKey)
	}
	if in.TenantID <= 0 || in.PacienteID <= 0 || in.AuthorUserID <= 0 {
		return SpecialtyClinicalRecord{}, errors.New("tenant_id, paciente_id y author_user_id son obligatorios")
	}

	payloadMap := in.Payload
	if payloadMap == nil {
		payloadMap = map[string]any{}
	}
	payloadBytes, err := json.Marshal(payloadMap)
	if err != nil {
		return SpecialtyClinicalRecord{}, err
	}

	now := time.Now().UTC()
	hasher := sha256.New()
	hasher.Write([]byte(fmt.Sprintf("%d|%d|%d|%s|%s|%s", in.TenantID, in.PacienteID, in.AuthorUserID, key, string(payloadBytes), now.Format(time.RFC3339))))
	sigHash := hex.EncodeToString(hasher.Sum(nil))

	rec, err := db.SelectOne[SpecialtyClinicalRecord](ctx,
		`insert into public.specialty_clinical_records
		 (tenant_id, paciente_id, encuentro_id, author_user_id, specialty_key, norma_ref, diagnostico_cie10,
		  payload_json, summary, signature_hash, created_at, updated_at)
		 values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		 returning id, tenant_id, paciente_id, encuentro_id, author_user_id, specialty_key, norma_ref,
		           diagnostico_cie10, payload_json, summary, signature_hash, created_at`,
		in.TenantID, in.PacienteID, in.EncuentroID, in.AuthorUserID, key, def.NormaRef,
		nullIfEmpty(strings.ToUpper(strings.TrimSpace(in.DiagnosticoCIE10))),
		string(payloadBytes), nullIfEmpty(in.Summary), sigHash, now, now,
	)
	if err != nil {
		return SpecialtyClinicalRecord{}, err
	}

	_ = security.RecordAudit(ctx, "expediente.specialty_record_created", "public.specialty_clinical_records", rec.ID, map[string]any{
		"paciente_id":   in.PacienteID,
		"specialty_key": key,
		"norma_ref":     def.NormaRef,
		"sha256":        sigHash,
	})
	return rec, nil
}

func ListPatientSpecialtyRecords(ctx context.Context, tenantID, pacienteID int64, limit int) ([]SpecialtyClinicalRecord, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	return db.Select[SpecialtyClinicalRecord](ctx,
		`select id, tenant_id, paciente_id, encuentro_id, author_user_id, specialty_key, norma_ref,
		        diagnostico_cie10, payload_json, summary, signature_hash, created_at
		 from public.specialty_clinical_records
		 where tenant_id = ? and paciente_id = ?
		 order by created_at desc
		 limit ?`,
		tenantID, pacienteID, limit,
	)
}

// GenerateSUIVE1Report aggregates new CIE-10 diagnoses by official SUIVE-1 age groups and sex (NOM-017-SSA2-2012).
func GenerateSUIVE1Report(ctx context.Context, tenantID int64, from, to time.Time) []SUIVE1Row {
	clues := "SIN-CLUES"
	if tableExists(ctx, "public.sucursales") {
		type cRow struct {
			CLUES *string `db:"clues"`
		}
		if r, err := db.SelectOne[cRow](ctx, `select clues from public.sucursales where tenant_id = ? and nullif(clues,'') is not null order by id asc limit 1`, tenantID); err == nil && r.CLUES != nil {
			clues = strings.TrimSpace(*r.CLUES)
		}
	}

	type rawCase struct {
		CIE10           string    `db:"cie10"`
		Sexo            *string   `db:"sexo"`
		FechaNacimiento *string   `db:"fecha_nacimiento"`
		CreatedAt       time.Time `db:"created_at"`
	}

	endExclusive := to.AddDate(0, 0, 1)
	var cases []rawCase

	if tableExists(ctx, "public.specialty_clinical_records") {
		q := `select sr.diagnostico_cie10 as cie10, p.sexo, p.fecha_nacimiento::text as fecha_nacimiento, sr.created_at
		      from public.specialty_clinical_records sr
		      left join salud.pacientes p on p.id = sr.paciente_id and p.tenant_id = sr.tenant_id
		      where sr.tenant_id = ?
		        and nullif(trim(sr.diagnostico_cie10), '') is not null
		        and sr.created_at >= ? and sr.created_at < ?`
		if !tableExists(ctx, "salud.pacientes") {
			q = `select sr.diagnostico_cie10 as cie10, null::text as sexo, null::text as fecha_nacimiento, sr.created_at
			     from public.specialty_clinical_records sr
			     where sr.tenant_id = ?
			       and nullif(trim(sr.diagnostico_cie10), '') is not null
			       and sr.created_at >= ? and sr.created_at < ?`
		}
		if rows, err := db.Select[rawCase](ctx, q, tenantID, from, endExclusive); err == nil {
			cases = append(cases, rows...)
		}
	}

	if tableExists(ctx, "public.electronic_prescriptions") {
		q := `select rx.diagnostico_cie10 as cie10, p.sexo, p.fecha_nacimiento::text as fecha_nacimiento, rx.created_at
		      from public.electronic_prescriptions rx
		      left join salud.pacientes p on p.id = rx.paciente_id and p.tenant_id = rx.tenant_id
		      where rx.tenant_id = ?
		        and nullif(trim(rx.diagnostico_cie10), '') is not null
		        and rx.created_at >= ? and rx.created_at < ?`
		if !tableExists(ctx, "salud.pacientes") {
			q = `select rx.diagnostico_cie10 as cie10, null::text as sexo, null::text as fecha_nacimiento, rx.created_at
			     from public.electronic_prescriptions rx
			     where rx.tenant_id = ?
			       and nullif(trim(rx.diagnostico_cie10), '') is not null
			       and rx.created_at >= ? and rx.created_at < ?`
		}
		if rows, err := db.Select[rawCase](ctx, q, tenantID, from, endExclusive); err == nil {
			cases = append(cases, rows...)
		}
	}

	byCode := map[string]*SUIVE1Row{}
	order := []string{}
	for _, c := range cases {
		code := strings.ToUpper(strings.TrimSpace(c.CIE10))
		if code == "" {
			continue
		}
		row, exists := byCode[code]
		if !exists {
			row = &SUIVE1Row{CIE10: code, CLUES: clues}
			byCode[code] = row
			order = append(order, code)
		}
		row.Total++
		if c.Sexo != nil {
			switch strings.ToUpper(strings.TrimSpace(*c.Sexo)) {
			case "M", "H", "MASCULINO", "HOMBRE":
				row.Masculino++
			case "F", "FEMENINO", "MUJER":
				row.Femenino++
			}
		}

		age := computeAgeYears(c.FechaNacimiento, c.CreatedAt)
		switch {
		case age < 0:
			row.Ignorado++
		case age < 1:
			row.Menor1++
		case age <= 4:
			row.De1a4++
		case age <= 9:
			row.De5a9++
		case age <= 14:
			row.De10a14++
		case age <= 19:
			row.De15a19++
		case age <= 24:
			row.De20a24++
		case age <= 44:
			row.De25a44++
		case age <= 49:
			row.De45a49++
		case age <= 59:
			row.De50a59++
		case age <= 64:
			row.De60a64++
		default:
			row.De65yMas++
		}
	}

	out := make([]SUIVE1Row, 0, len(order))
	for _, code := range order {
		out = append(out, *byCode[code])
	}
	return out
}

func computeAgeYears(dob *string, at time.Time) int {
	if dob == nil || strings.TrimSpace(*dob) == "" {
		return -1
	}
	raw := strings.TrimSpace(*dob)
	if len(raw) >= 10 {
		raw = raw[:10]
	}
	t, err := time.Parse("2006-01-02", raw)
	if err != nil {
		return -1
	}
	age := at.Year() - t.Year()
	if at.Month() < t.Month() || (at.Month() == t.Month() && at.Day() < t.Day()) {
		age--
	}
	return age
}
