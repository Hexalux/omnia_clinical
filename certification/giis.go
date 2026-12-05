package certification

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/db"
)

type GuideInfo struct {
	Code  string `json:"code"`
	Norm  string `json:"norm"`
	Label string `json:"label"`
}

var OfficialGuides = []GuideInfo{
	{Code: "cex", Norm: "GIIS-A004-01-07", Label: "Consulta Externa"},
	{Code: "urg", Norm: "GIIS-URG", Label: "Urgencias"},
	{Code: "egr", Norm: "GIIS-B002-05-09", Label: "Egresos Hospitalarios"},
	{Code: "bucal", Norm: "GIIS-B016-05-05", Label: "Salud Bucal"},
	{Code: "detecciones", Norm: "GIIS-B019-05-04", Label: "Detecciones"},
	{Code: "planif_fam", Norm: "GIIS-PF", Label: "Planificación Familiar"},
	{Code: "salud_mental", Norm: "GIIS-SM", Label: "Salud Mental"},
	{Code: "lesiones_nom046", Norm: "GIIS-B013-03-07", Label: "Lesiones y Causas de Violencia (NOM-046)"},
}

var cie10Regex = regexp.MustCompile(`^[A-Z][0-9]{2}(\.[0-9A-Z]{1,4})?$`)

type ValidationResult struct {
	Valid  bool                `json:"valid"`
	Errors map[string][]string `json:"errors"`
}

func addErr(errs map[string][]string, field, msg string) {
	errs[field] = append(errs[field], msg)
}

func reqStr(payload map[string]any, field string, maxLen int, errs map[string][]string) string {
	v, ok := payload[field]
	if !ok || v == nil {
		addErr(errs, field, "Campo obligatorio.")
		return ""
	}
	s, ok := v.(string)
	if !ok || strings.TrimSpace(s) == "" {
		addErr(errs, field, "Debe ser texto no vacío.")
		return ""
	}
	s = strings.TrimSpace(s)
	if len(s) > maxLen {
		addErr(errs, field, fmt.Sprintf("Excede la longitud máxima (%d).", maxLen))
	}
	return s
}

func reqBool(payload map[string]any, field string, errs map[string][]string) {
	v, ok := payload[field]
	if !ok || v == nil {
		addErr(errs, field, "Campo booleano obligatorio.")
		return
	}
	if _, ok := v.(bool); !ok {
		addErr(errs, field, "Debe ser booleano (true/false).")
	}
}

func reqDate(payload map[string]any, field string, errs map[string][]string) (time.Time, bool) {
	s := reqStr(payload, field, 40, errs)
	if s == "" {
		return time.Time{}, false
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05", "2006-01-02 15:04:05", "2006-01-02"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t, true
		}
	}
	addErr(errs, field, "Fecha inválida (usa YYYY-MM-DD o RFC3339).")
	return time.Time{}, false
}

// ValidateGIIS validates a structured clinical evaluation payload against
// NOM-024-SSA3-2012 Alternativa A GIIS schemas and CIE-10 format/catalog.
func ValidateGIIS(ctx context.Context, guiaTipo string, payload map[string]any) ValidationResult {
	errs := map[string][]string{}
	if payload == nil {
		payload = map[string]any{}
	}

	switch guiaTipo {
	case "cex":
		reqStr(payload, "tipo_atencion_clave", 10, errs)
		reqDate(payload, "fecha_atencion", errs)
		reqStr(payload, "diagnostico_principal_cie10", 10, errs)
		reqBool(payload, "primera_vez", errs)
	case "urg":
		reqStr(payload, "tipo_urgencia_clave", 10, errs)
		reqStr(payload, "triage_clave", 10, errs)
		reqStr(payload, "destino_clave", 10, errs)
		reqDate(payload, "hora_ingreso", errs)
		reqStr(payload, "diagnostico_principal_cie10", 10, errs)
	case "egr":
		in, okIn := reqDate(payload, "fecha_ingreso", errs)
		out, okOut := reqDate(payload, "fecha_egreso", errs)
		if okIn && okOut && out.Before(in) {
			addErr(errs, "fecha_egreso", "La fecha de egreso debe ser posterior o igual a la fecha de ingreso.")
		}
		reqStr(payload, "motivo_egreso_clave", 10, errs)
		reqStr(payload, "diagnostico_principal_cie10", 10, errs)
	case "bucal":
		reqBool(payload, "esquema_basico_completo", errs)
		reqStr(payload, "diagnostico_principal_cie10", 10, errs)
		if v, ok := payload["indice_cpod"]; ok && v != nil {
			if n, ok := v.(float64); !ok || n < 0 || n > 32 {
				addErr(errs, "indice_cpod", "El índice CPOD debe estar entre 0 y 32.")
			}
		}
	case "detecciones":
		reqStr(payload, "tipo_deteccion", 60, errs)
		reqStr(payload, "resultado", 60, errs)
		reqDate(payload, "fecha_deteccion", errs)
	case "planif_fam":
		reqStr(payload, "metodo_anticonceptivo_clave", 20, errs)
		reqBool(payload, "usuaria_activa", errs)
		reqBool(payload, "orientacion_consejeria", errs)
	case "salud_mental":
		reqStr(payload, "tamizaje_tipo", 60, errs)
		reqBool(payload, "riesgo_suicida", errs)
		reqStr(payload, "diagnostico_principal_cie10", 10, errs)
	case "lesiones_nom046":
		reqStr(payload, "intencionalidad_clave", 10, errs)
		reqStr(payload, "lugar_ocurrencia", 100, errs)
		reqStr(payload, "agente_lesion", 100, errs)
		reqBool(payload, "violencia_familiar", errs)
		reqBool(payload, "aviso_ministerio_publico", errs)
		reqStr(payload, "diagnostico_principal_cie10", 10, errs)
	default:
		addErr(errs, "guia_tipo", "Guía GIIS desconocida: "+guiaTipo)
	}

	if rawCIE, ok := payload["diagnostico_principal_cie10"].(string); ok && strings.TrimSpace(rawCIE) != "" {
		cie := strings.ToUpper(strings.TrimSpace(rawCIE))
		existsInCatalog := false
		if ctx != nil {
			if cnt, err := db.SelectOne[int64](ctx, `select count(*) from salud.cie10_catalog where upper(clave) = ?`, cie); err == nil && cnt > 0 {
				existsInCatalog = true
			}
		}
		if !existsInCatalog && !cie10Regex.MatchString(cie) {
			addErr(errs, "diagnostico_principal_cie10", "La clave CIE-10 no cumple con el formato oficial o no existe en el catálogo.")
		}
	}

	if ctx != nil && guiaTipo == "cex" {
		if v, ok := payload["tipo_atencion_clave"].(string); ok && strings.TrimSpace(v) != "" {
			if total := countQuery(ctx, `select count(*) from catalogos.dgis_catalogos_generales where tipo = 'cex_tipo_atencion'`); total > 0 {
				if cnt := countQuery(ctx, `select count(*) from catalogos.dgis_catalogos_generales where tipo = 'cex_tipo_atencion' and clave = ?`, strings.TrimSpace(v)); cnt == 0 {
					addErr(errs, "tipo_atencion_clave", "El tipo de atención CEX no corresponde al catálogo oficial GIIS.")
				}
			}
		}
	}

	if ctx != nil && guiaTipo == "urg" {
		if v, ok := payload["triage_clave"].(string); ok && strings.TrimSpace(v) != "" {
			if total := countQuery(ctx, `select count(*) from catalogos.dgis_catalogos_generales where tipo = 'urg_triage'`); total > 0 {
				if cnt := countQuery(ctx, `select count(*) from catalogos.dgis_catalogos_generales where tipo = 'urg_triage' and clave = ?`, strings.TrimSpace(v)); cnt == 0 {
					addErr(errs, "triage_clave", "El nivel de Triage no corresponde al catálogo oficial URG.")
				}
			}
		}
	}

	return ValidationResult{
		Valid:  len(errs) == 0,
		Errors: errs,
	}
}
