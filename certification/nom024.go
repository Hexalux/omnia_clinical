package certification

import (
	"context"
	"fmt"

	"go.laravel.com/db"
)

type Nom024Pillar struct {
	Key    string `json:"key"`
	Title  string `json:"title"`
	Passed bool   `json:"passed"`
	Weight int    `json:"weight"`
	Earned int    `json:"earned"`
	Detail string `json:"detail"`
}

type Nom024Report struct {
	TenantID int64          `json:"tenant_id"`
	Score    int            `json:"score"`
	Status   string         `json:"status"`
	Pillars  []Nom024Pillar `json:"pillars"`
}

func countQuery(ctx context.Context, sql string, args ...any) int64 {
	n, err := db.SelectOne[int64](ctx, sql, args...)
	if err != nil {
		return 0
	}
	return n
}

// EvaluateNom024 evaluates the 6 official NOM-024-SSA3-2012 / DGIS compliance pillars
// directly against the PostgreSQL omnia_medical schemas (catalogos, public, salud, security).
func EvaluateNom024(ctx context.Context, tenantID int64) Nom024Report {
	entidades := countQuery(ctx, `select count(*) from catalogos.entidades_federativas`)
	municipios := countQuery(ctx, `select count(*) from catalogos.municipios`)
	cie9mc := countQuery(ctx, `select count(*) from catalogos.cie9mc_procedimientos`)
	cif := countQuery(ctx, `select count(*) from catalogos.cif_discapacidad`)
	generales := countQuery(ctx, `select count(*) from catalogos.dgis_catalogos_generales`)
	catalogsReady := entidades >= 32 && municipios > 0 && cie9mc > 0 && cif > 0 && generales > 0

	totalSucursales := countQuery(ctx, `select count(*) from public.sucursales where tenant_id = ? and coalesce(tipo_sede, 'clinica') = 'clinica'`, tenantID)
	sucursalesConClues := countQuery(ctx, `select count(*) from public.sucursales where tenant_id = ? and coalesce(tipo_sede, 'clinica') = 'clinica' and clues is not null and clues <> '' and responsable_sanitario is not null`, tenantID)
	cluesReady := totalSucursales > 0 && sucursalesConClues == totalSucursales

	totalPacientes := countQuery(ctx, `select count(*) from salud.pacientes where tenant_id = ?`, tenantID)
	pacientesNom024 := countQuery(ctx, `select count(*) from salud.pacientes where tenant_id = ? and entidad_residencia_clave is not null and derechohabiencia_clave is not null`, tenantID)
	demografiaReady := totalPacientes > 0 && pacientesNom024 > 0

	evaluacionesFirmadas := countQuery(ctx, `select count(*) from salud.evaluaciones_especializadas where tenant_id = ? and validado = true and estado in ('firmado','exportado') and firma_hash is not null`, tenantID)
	evaluacionesReady := evaluacionesFirmadas > 0

	auditLogs := countQuery(ctx, `select count(*) from security.data_access_logs where tenant_id = ?`, tenantID)
	rlsEnabled, _ := db.SelectOne[bool](ctx, `select c.relrowsecurity from pg_class c join pg_namespace n on n.oid = c.relnamespace where n.nspname = 'salud' and c.relname = 'evaluaciones_especializadas'`)
	seguridadReady := rlsEnabled

	lotesExportados := countQuery(ctx, `select count(*) from salud.dgis_lotes_exportacion where tenant_id = ?`, tenantID)
	exportacionReady := lotesExportados > 0

	pillars := []Nom024Pillar{
		{
			Key:    "catalogos_nacionales",
			Title:  "Catálogos Nacionales DGIS / INEGI",
			Passed: catalogsReady,
			Weight: 20,
			Earned: boolInt(catalogsReady, 20),
			Detail: fmt.Sprintf("Entidades: %d, Municipios: %d, CIE-9-MC: %d, CIF: %d.", entidades, municipios, cie9mc, cif),
		},
		{
			Key:    "establecimientos_clues",
			Title:  "Sucursales con CLUES y Responsable Sanitario",
			Passed: cluesReady,
			Weight: 20,
			Earned: boolInt(cluesReady, 20),
			Detail: fmt.Sprintf("%d de %d sucursal(es) acreditadas.", sucursalesConClues, totalSucursales),
		},
		{
			Key:    "demografia_pacientes",
			Title:  "Cobertura Demográfica NOM-024 en Pacientes",
			Passed: demografiaReady,
			Weight: 15,
			Earned: boolInt(demografiaReady, 15),
			Detail: fmt.Sprintf("%d de %d paciente(s) con entidad de residencia y derechohabiencia.", pacientesNom024, totalPacientes),
		},
		{
			Key:    "evaluaciones_firmadas",
			Title:  "Evaluaciones GIIS Validadas y Firmadas (SHA-256)",
			Passed: evaluacionesReady,
			Weight: 20,
			Earned: boolInt(evaluacionesReady, 20),
			Detail: fmt.Sprintf("%d evaluación(es) firmadas/exportadas con integridad criptográfica.", evaluacionesFirmadas),
		},
		{
			Key:    "seguridad_rls_auditoria",
			Title:  "Seguridad Perimetral, Auditoría y PostgreSQL RLS",
			Passed: seguridadReady,
			Weight: 10,
			Earned: boolInt(seguridadReady, 10),
			Detail: fmt.Sprintf("RLS activo: %t. Registros de auditoría clínica: %d.", rlsEnabled, auditLogs),
		},
		{
			Key:    "lotes_intercambio",
			Title:  "Lotes de Intercambio DGIS Generados",
			Passed: exportacionReady,
			Weight: 15,
			Earned: boolInt(exportacionReady, 15),
			Detail: fmt.Sprintf("%d lote(s) de intercambio DGIS generados.", lotesExportados),
		},
	}

	score := 0
	for _, p := range pillars {
		score += p.Earned
	}

	status := "inicial"
	if score >= 85 {
		status = "certificable"
	} else if score >= 50 {
		status = "en_progreso"
	}

	return Nom024Report{
		TenantID: tenantID,
		Score:    score,
		Status:   status,
		Pillars:  pillars,
	}
}

func boolInt(ok bool, val int) int {
	if ok {
		return val
	}
	return 0
}
