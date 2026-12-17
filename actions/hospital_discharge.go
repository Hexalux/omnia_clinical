package actions

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"html/template"
	"strings"
	"time"

	"go.laravel.com/db"

	"app/legacy"
	"app/security"
)

type HospitalDischargeNote struct {
	ID                        int64     `json:"id" db:"id"`
	TenantID                  int64     `json:"tenant_id" db:"tenant_id"`
	PacienteID                int64     `json:"paciente_id" db:"paciente_id"`
	AdmisionID                *int64    `json:"admision_id" db:"admision_id"`
	AuthorUserID              *int64    `json:"author_user_id" db:"author_user_id"`
	Folio                     string    `json:"folio" db:"folio"`
	ClinicaNombre             string    `json:"clinica_nombre" db:"clinica_nombre"`
	CLUES                     *string   `json:"clues" db:"clues"`
	PacienteNombre            string    `json:"paciente_nombre" db:"paciente_nombre"`
	MedicoNombre              string    `json:"medico_nombre" db:"medico_nombre"`
	MedicoCedula              *string   `json:"medico_cedula" db:"medico_cedula"`
	FechaIngreso              time.Time `json:"fecha_ingreso" db:"fecha_ingreso"`
	FechaEgreso               time.Time `json:"fecha_egreso" db:"fecha_egreso"`
	MotivoEgreso              string    `json:"motivo_egreso" db:"motivo_egreso"`
	DiagnosticoIngresoCIE10   *string   `json:"diagnostico_ingreso_cie10" db:"diagnostico_ingreso_cie10"`
	DiagnosticoFinalCIE10     string    `json:"diagnostico_final_cie10" db:"diagnostico_final_cie10"`
	ResumenEvolucion          string    `json:"resumen_evolucion" db:"resumen_evolucion"`
	ManejoIntrahospitalario   string    `json:"manejo_intrahospitalario" db:"manejo_intrahospitalario"`
	ProblemasPendientes       *string   `json:"problemas_pendientes" db:"problemas_pendientes"`
	PlanEgresoTratamiento     string    `json:"plan_egreso_tratamiento" db:"plan_egreso_tratamiento"`
	RecomendacionesVigilancia *string   `json:"recomendaciones_vigilancia" db:"recomendaciones_vigilancia"`
	Pronostico                string    `json:"pronostico" db:"pronostico"`
	SignatureHash             string    `json:"signature_hash" db:"signature_hash"`
	CreatedAt                 time.Time `json:"created_at" db:"created_at"`
}

type CreateHospitalDischargeInput struct {
	TenantID                  int64
	PacienteID                int64
	AdmisionID                *int64
	AuthorUserID              int64
	ClinicaNombre             string
	CLUES                     string
	PacienteNombre            string
	MedicoNombre              string
	MedicoCedula              string
	FechaIngreso              time.Time
	FechaEgreso               time.Time
	MotivoEgreso              string
	DiagnosticoIngresoCIE10   string
	DiagnosticoFinalCIE10     string
	ResumenEvolucion          string
	ManejoIntrahospitalario   string
	ProblemasPendientes       string
	PlanEgresoTratamiento     string
	RecomendacionesVigilancia string
	Pronostico                string
	CerrarAdmision            bool
}

type PatientUrgenciaSummary struct {
	ID            int64     `json:"id" db:"id"`
	TenantID      int64     `json:"tenant_id" db:"tenant_id"`
	PacienteID    int64     `json:"paciente_id" db:"paciente_id"`
	Prioridad     string    `json:"prioridad" db:"prioridad"`
	Estado        string    `json:"estado" db:"estado"`
	Motivo        *string   `json:"motivo" db:"motivo"`
	Observaciones *string   `json:"observaciones" db:"observaciones"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
}

type PatientHospitalSummary struct {
	Admissions []legacy.HospitalAdmission `json:"admissions"`
	Urgencias  []PatientUrgenciaSummary   `json:"urgencias"`
}

var allowedDischargeMotives = map[string]string{
	"mejoria":          "Mejoría clínica",
	"maximo_beneficio": "Máximo beneficio",
	"traslado":         "Traslado a otra unidad médica",
	"alta_voluntaria":  "Alta voluntaria",
	"defuncion":        "Defunción",
}

func generateDischargeFolio() string {
	var b [3]byte
	_, _ = rand.Read(b[:])
	return fmt.Sprintf("EG-%s-%s", time.Now().UTC().Format("20060102"), strings.ToUpper(hex.EncodeToString(b[:])))
}

func CreateHospitalDischargeNote(ctx context.Context, in CreateHospitalDischargeInput) (HospitalDischargeNote, error) {
	if in.TenantID <= 0 || in.PacienteID <= 0 {
		return HospitalDischargeNote{}, errors.New("tenant_id y paciente_id son obligatorios")
	}
	motivo := strings.ToLower(strings.TrimSpace(in.MotivoEgreso))
	if _, ok := allowedDischargeMotives[motivo]; !ok {
		return HospitalDischargeNote{}, errors.New("motivo de egreso inválido (usa mejoria, maximo_beneficio, traslado, alta_voluntaria o defuncion)")
	}
	diagFinal := strings.TrimSpace(in.DiagnosticoFinalCIE10)
	resumen := strings.TrimSpace(in.ResumenEvolucion)
	manejo := strings.TrimSpace(in.ManejoIntrahospitalario)
	plan := strings.TrimSpace(in.PlanEgresoTratamiento)
	pronostico := strings.TrimSpace(in.Pronostico)
	if diagFinal == "" || resumen == "" || manejo == "" || plan == "" || pronostico == "" {
		return HospitalDischargeNote{}, errors.New("diagnóstico final, resumen de evolución, manejo intrahospitalario, plan al egreso y pronóstico son obligatorios (NOM-004 numeral 8.9)")
	}

	closeAdmission := in.CerrarAdmision && in.AdmisionID != nil && *in.AdmisionID > 0
	var linkedIngreso, linkedAlta *time.Time
	if in.AdmisionID != nil && *in.AdmisionID > 0 {
		adm, admErr := legacy.GetHospitalAdmission(ctx, in.TenantID, *in.AdmisionID)
		if admErr != nil {
			if db.IsNotFound(admErr) {
				return HospitalDischargeNote{}, errors.New("la admisión indicada no existe en esta clínica")
			}
			return HospitalDischargeNote{}, admErr
		}
		if adm.PacienteID != in.PacienteID {
			return HospitalDischargeNote{}, errors.New("la admisión indicada pertenece a otro paciente")
		}
		if closeAdmission && (adm.Estado == "alta" || adm.AltaEn != nil) {
			return HospitalDischargeNote{}, errors.New("la admisión indicada ya fue dada de alta")
		}
		linkedIngreso = adm.IngresoEn
		linkedAlta = adm.AltaEn
	}

	now := time.Now().UTC()
	egreso := in.FechaEgreso
	if egreso.IsZero() && linkedAlta != nil && !linkedAlta.IsZero() {
		// Una nota retrospectiva de una admisión ya dada de alta conserva la fecha real del alta.
		egreso = linkedAlta.UTC()
	}
	if egreso.IsZero() {
		egreso = now
	}
	ingreso := in.FechaIngreso
	if ingreso.IsZero() && linkedIngreso != nil && !linkedIngreso.IsZero() {
		// Sin fecha capturada, la nota toma el ingreso real de la admisión ligada.
		ingreso = linkedIngreso.UTC()
	}
	if ingreso.IsZero() {
		ingreso = egreso
	}
	if ingreso.After(egreso) {
		return HospitalDischargeNote{}, errors.New("la fecha de ingreso no puede ser posterior a la fecha de egreso")
	}

	clinica := strings.TrimSpace(in.ClinicaNombre)
	if clinica == "" {
		clinica = "Omnia Clinical"
	}
	pacName := strings.TrimSpace(in.PacienteNombre)
	if pacName == "" {
		pacName = fmt.Sprintf("Paciente #%d", in.PacienteID)
	}
	medName := strings.TrimSpace(in.MedicoNombre)
	if medName == "" {
		medName = "Médico Tratante"
	}

	folio := generateDischargeFolio()
	h := sha256.Sum256([]byte(fmt.Sprintf("%s|%d|%d|%s|%s|%s|%d", folio, in.TenantID, in.PacienteID, motivo, diagFinal, resumen, now.UnixNano())))
	sigHash := hex.EncodeToString(h[:])

	var authorID *int64
	if in.AuthorUserID > 0 {
		id := in.AuthorUserID
		authorID = &id
	}

	rec, err := db.SelectOne[HospitalDischargeNote](ctx,
		`insert into public.hospital_discharge_notes
		 (tenant_id, paciente_id, admision_id, author_user_id, folio, clinica_nombre, clues,
		  paciente_nombre, medico_nombre, medico_cedula, fecha_ingreso, fecha_egreso,
		  motivo_egreso, diagnostico_ingreso_cie10, diagnostico_final_cie10,
		  resumen_evolucion, manejo_intrahospitalario, problemas_pendientes,
		  plan_egreso_tratamiento, recomendaciones_vigilancia, pronostico, signature_hash,
		  created_at, updated_at)
		 values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		 returning id, tenant_id, paciente_id, admision_id, author_user_id, folio, clinica_nombre, clues,
		           paciente_nombre, medico_nombre, medico_cedula, fecha_ingreso, fecha_egreso,
		           motivo_egreso, diagnostico_ingreso_cie10, diagnostico_final_cie10,
		           resumen_evolucion, manejo_intrahospitalario, problemas_pendientes,
		           plan_egreso_tratamiento, recomendaciones_vigilancia, pronostico, signature_hash, created_at`,
		in.TenantID, in.PacienteID, in.AdmisionID, authorID, folio, clinica, nullIfEmpty(in.CLUES),
		pacName, medName, nullIfEmpty(in.MedicoCedula), ingreso.UTC(), egreso.UTC(),
		motivo, nullIfEmpty(in.DiagnosticoIngresoCIE10), diagFinal,
		resumen, manejo, nullIfEmpty(in.ProblemasPendientes),
		plan, nullIfEmpty(in.RecomendacionesVigilancia), pronostico, sigHash,
		now, now,
	)
	if err != nil {
		return HospitalDischargeNote{}, err
	}

	var closeErr error
	if closeAdmission {
		if _, err := legacy.DischargeHospitalPatient(ctx, in.TenantID, *in.AdmisionID, fmt.Sprintf("[%s] %s — %s", rec.Folio, allowedDischargeMotives[motivo], diagFinal)); err != nil {
			closeErr = fmt.Errorf("la nota de egreso %s se guardó, pero no se pudo cerrar la admisión: %w", rec.Folio, err)
		}
	}

	_ = security.RecordAudit(ctx, "expediente.hospital_discharge_created", "public.hospital_discharge_notes", rec.ID, map[string]any{
		"paciente_id":   in.PacienteID,
		"folio":         rec.Folio,
		"motivo_egreso": rec.MotivoEgreso,
	})
	return rec, closeErr
}

func ListPatientDischargeNotes(ctx context.Context, tenantID, pacienteID int64, limit int) ([]HospitalDischargeNote, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	return db.Select[HospitalDischargeNote](ctx,
		`select id, tenant_id, paciente_id, admision_id, author_user_id, folio, clinica_nombre, clues,
		        paciente_nombre, medico_nombre, medico_cedula, fecha_ingreso, fecha_egreso,
		        motivo_egreso, diagnostico_ingreso_cie10, diagnostico_final_cie10,
		        resumen_evolucion, manejo_intrahospitalario, problemas_pendientes,
		        plan_egreso_tratamiento, recomendaciones_vigilancia, pronostico, signature_hash, created_at
		 from public.hospital_discharge_notes
		 where tenant_id = ? and paciente_id = ?
		 order by fecha_egreso desc, id desc
		 limit ?`,
		tenantID, pacienteID, limit,
	)
}

func FindDischargeNoteForTenant(ctx context.Context, tenantID, id int64) (HospitalDischargeNote, error) {
	return db.SelectOne[HospitalDischargeNote](ctx,
		`select id, tenant_id, paciente_id, admision_id, author_user_id, folio, clinica_nombre, clues,
		        paciente_nombre, medico_nombre, medico_cedula, fecha_ingreso, fecha_egreso,
		        motivo_egreso, diagnostico_ingreso_cie10, diagnostico_final_cie10,
		        resumen_evolucion, manejo_intrahospitalario, problemas_pendientes,
		        plan_egreso_tratamiento, recomendaciones_vigilancia, pronostico, signature_hash, created_at
		 from public.hospital_discharge_notes
		 where tenant_id = ? and id = ?
		 limit 1`,
		tenantID, id,
	)
}

func GetPatientHospitalSummary(ctx context.Context, tenantID, pacienteID int64) PatientHospitalSummary {
	out := PatientHospitalSummary{
		Admissions: []legacy.HospitalAdmission{},
		Urgencias:  []PatientUrgenciaSummary{},
	}
	if tableExists(ctx, "public.hospital_admisiones") {
		if rows, err := legacy.SelectInTenant[legacy.HospitalAdmission](ctx, tenantID,
			`select id, tenant_id, paciente_id, cama_id, estado, ingreso_en, alta_en, resumen_alta
			 from public.hospital_admisiones
			 where tenant_id = ? and paciente_id = ?
			 order by ingreso_en desc
			 limit 20`,
			tenantID, pacienteID,
		); err == nil {
			out.Admissions = rows
		}
	}
	if tableExists(ctx, "public.urgencias_episodios") {
		if rows, err := legacy.SelectInTenant[PatientUrgenciaSummary](ctx, tenantID,
			`select id, tenant_id, paciente_id, prioridad, estado, motivo, disposicion as observaciones,
			        coalesce(created_at, updated_at, now()) as created_at
			 from public.urgencias_episodios
			 where tenant_id = ? and paciente_id = ?
			 order by id desc
			 limit 20`,
			tenantID, pacienteID,
		); err == nil {
			out.Urgencias = rows
		}
	}
	return out
}

var dischargeNotePrintTmpl = template.Must(template.New("nom004-discharge").Parse(`<!doctype html>
<html lang="es">
<head>
<meta charset="utf-8" />
<title>Nota de Egreso Hospitalario — {{.Rec.Folio}}</title>
<style>
  body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; color: #0f172a; margin: 28px auto; max-width: 820px; font-size: 13px; line-height: 1.55; }
  .header { border-bottom: 2px solid #0f172a; padding-bottom: 12px; margin-bottom: 16px; display: flex; justify-content: space-between; align-items: flex-start; }
  .clinic { font-size: 18px; font-weight: 700; }
  .meta { font-size: 11px; color: #475569; }
  h1 { font-size: 16px; margin: 12px 0 8px; text-transform: uppercase; }
  .grid { display: grid; grid-template-columns: 1fr 1fr; gap: 8px 16px; background: #f8fafc; border: 1px solid #cbd5e1; border-radius: 8px; padding: 12px; margin-bottom: 14px; }
  .sec { margin-bottom: 12px; }
  .sec-t { font-size: 11px; font-weight: 700; text-transform: uppercase; color: #334155; margin-bottom: 3px; }
  .box { border: 1px solid #cbd5e1; border-radius: 8px; padding: 10px 12px; background: #fff; white-space: pre-wrap; }
  .sig { margin-top: 32px; border-top: 1px solid #334155; width: 320px; padding-top: 6px; font-size: 12px; }
  .footer { margin-top: 24px; border-top: 1px solid #cbd5e1; padding-top: 8px; font-size: 10px; color: #64748b; }
  @media print { body { margin: 0; } .no-print { display: none; } }
</style>
</head>
<body>
  <div class="no-print" style="text-align:right;margin-bottom:10px;">
    <button onclick="window.print()" style="padding:6px 14px;background:#0f172a;color:#fff;border:none;border-radius:6px;cursor:pointer;font-weight:600;">Imprimir / Guardar PDF</button>
  </div>
  <div class="header">
    <div>
      <div class="clinic">{{.Rec.ClinicaNombre}}</div>
      <div class="meta">{{if .CLUES}}CLUES: {{.CLUES}} · {{end}}Referencia: NOM-004-SSA3-2012 (Numeral 8.9 — Nota de Egreso)</div>
    </div>
    <div style="text-align:right;">
      <div style="font-family:monospace;font-weight:700;">{{.Rec.Folio}}</div>
      <div class="meta">{{.MotivoLabel}}</div>
    </div>
  </div>

  <h1>Formato Oficial de Alta / Nota de Egreso Hospitalario</h1>

  <div class="grid">
    <div><strong>Paciente:</strong> {{.Rec.PacienteNombre}} (#{{.Rec.PacienteID}})</div>
    <div><strong>Motivo de egreso:</strong> {{.MotivoLabel}}</div>
    <div><strong>Fecha/hora ingreso:</strong> {{.IngresoStr}}</div>
    <div><strong>Fecha/hora egreso:</strong> {{.EgresoStr}}</div>
    <div><strong>Diagnóstico de ingreso (CIE-10):</strong> {{.DiagIngreso}}</div>
    <div><strong>Diagnóstico final (CIE-10):</strong> {{.Rec.DiagnosticoFinalCIE10}}</div>
  </div>

  <div class="sec"><div class="sec-t">1. Resumen de evolución y estado actual</div><div class="box">{{.Rec.ResumenEvolucion}}</div></div>
  <div class="sec"><div class="sec-t">2. Manejo durante la estancia hospitalaria (procedimientos, medicamentos y equipos)</div><div class="box">{{.Rec.ManejoIntrahospitalario}}</div></div>
  {{if .Pendientes}}<div class="sec"><div class="sec-t">3. Problemas clínicos pendientes</div><div class="box">{{.Pendientes}}</div></div>{{end}}
  <div class="sec"><div class="sec-t">4. Plan de manejo y tratamiento al egreso</div><div class="box">{{.Rec.PlanEgresoTratamiento}}</div></div>
  {{if .Recomendaciones}}<div class="sec"><div class="sec-t">5. Recomendaciones para vigilancia ambulatoria y signos de alarma</div><div class="box">{{.Recomendaciones}}</div></div>{{end}}
  <div class="sec"><div class="sec-t">6. Pronóstico</div><div class="box">{{.Rec.Pronostico}}</div></div>

  <div class="sig">
    <strong>{{.Rec.MedicoNombre}}</strong><br />
    <span class="meta">Cédula profesional: {{.Cedula}} · Firma del médico que autoriza el egreso</span>
  </div>

  <div class="footer">
    Omnia Clinical — Construido apegado a NOM-004-SSA3-2012 y NOM-024-SSA3-2012 · Sello SHA-256: <span style="font-family:monospace;">{{.Rec.SignatureHash}}</span>
  </div>
</body>
</html>`))

func RenderDischargeNoteHTML(rec HospitalDischargeNote) (string, error) {
	deref := func(p *string, fallback string) string {
		if p == nil || strings.TrimSpace(*p) == "" {
			return fallback
		}
		return strings.TrimSpace(*p)
	}
	motivoLabel := allowedDischargeMotives[rec.MotivoEgreso]
	if motivoLabel == "" {
		motivoLabel = rec.MotivoEgreso
	}
	var buf bytes.Buffer
	if err := dischargeNotePrintTmpl.Execute(&buf, map[string]any{
		"Rec":             rec,
		"CLUES":           deref(rec.CLUES, ""),
		"MotivoLabel":     motivoLabel,
		"IngresoStr":      rec.FechaIngreso.Format("02/01/2006 15:04 UTC"),
		"EgresoStr":       rec.FechaEgreso.Format("02/01/2006 15:04 UTC"),
		"DiagIngreso":     deref(rec.DiagnosticoIngresoCIE10, "No especificado"),
		"Pendientes":      deref(rec.ProblemasPendientes, ""),
		"Recomendaciones": deref(rec.RecomendacionesVigilancia, ""),
		"Cedula":          deref(rec.MedicoCedula, "Pendiente"),
	}); err != nil {
		return "", err
	}
	return buf.String(), nil
}
