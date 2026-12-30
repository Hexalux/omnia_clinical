package actions

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"go.laravel.com/db"
)

//go:embed data/catalogo_laboratorio_mx.json
var labCatalogMXJSON []byte

var (
	ErrLabResultNotFound = errors.New("resultado de analito no encontrado")
	ErrNoStudiesSelected = errors.New("selecciona al menos un estudio o perfil")
)

type LabRangeSeed struct {
	Sexo        string  `json:"sexo"`
	EdadMinDias int     `json:"edad_min_dias"`
	EdadMaxDias int     `json:"edad_max_dias"`
	Min         float64 `json:"min"`
	Max         float64 `json:"max"`
	Metodo      string  `json:"metodo"`
}

type LabAnalyteSeed struct {
	CodigoLOINC    string         `json:"codigo_loinc"`
	NombreEstandar string         `json:"nombre_estandar"`
	TipoMuestra    string         `json:"tipo_muestra"`
	UnidadMedida   string         `json:"unidad_medida"`
	TipoResultado  string         `json:"tipo_resultado"`
	RangosBase     []LabRangeSeed `json:"rangos_base"`
}

type LabStudySeed struct {
	CodigoInterno         string   `json:"codigo_interno"`
	NombreComercial       string   `json:"nombre_comercial"`
	EsPerfil              bool     `json:"es_perfil"`
	IndicacionesPaciente  string   `json:"indicaciones_paciente"`
	AnalitosLOINC         []string `json:"analitos_loinc"`
}

type LabCatalogFile struct {
	Analitos         []LabAnalyteSeed `json:"analitos"`
	EstudiosCatalogo []LabStudySeed   `json:"estudios_catalogo"`
}

type LabAnalyteRange struct {
	ID          int64
	AnalitoID   int64
	TenantID    *int64
	Sexo        string
	EdadMinDias int
	EdadMaxDias int
	RangoMin    float64
	RangoMax    float64
	Metodo      string
}

type LabCatalogStudyView struct {
	ID                   int64    `json:"id"`
	CodigoInterno        string   `json:"codigo_interno"`
	NombreComercial      string   `json:"nombre_comercial"`
	EsPerfil             bool     `json:"es_perfil"`
	IndicacionesPaciente string   `json:"indicaciones_paciente"`
	AnalitosCount        int      `json:"analitos_count"`
	AnalitosLOINC        []string `json:"analitos_loinc"`
	TiposMuestra         []string `json:"tipos_muestra"`
	Tubos                []string `json:"tubos"`
}

type LabTubeGroup struct {
	TipoMuestra string `json:"tipo_muestra"`
	Tubo        string `json:"tubo"`
	Cantidad    int    `json:"cantidad"`
}

type LabResultWorksheetRow struct {
	ID               int64      `json:"id" db:"id"`
	OrdenID          int64      `json:"orden_id" db:"orden_id"`
	PacienteID       int64      `json:"paciente_id" db:"paciente_id"`
	AnalitoID        int64      `json:"analito_id" db:"analito_id"`
	CodigoLOINC      string     `json:"codigo_loinc" db:"codigo_loinc"`
	NombreEstandar   string     `json:"nombre_estandar" db:"nombre_estandar"`
	TipoMuestra      string     `json:"tipo_muestra" db:"tipo_muestra"`
	RangoMinAplicado *float64   `json:"rango_min_aplicado" db:"rango_min_aplicado"`
	RangoMaxAplicado *float64   `json:"rango_max_aplicado" db:"rango_max_aplicado"`
	UnidadAplicada   string     `json:"unidad_aplicada" db:"unidad_aplicada"`
	MetodoUtilizado  string     `json:"metodo_utilizado" db:"metodo_utilizado"`
	ValorNumerico    *float64   `json:"valor_numerico" db:"valor_numerico"`
	ValorTexto       *string    `json:"valor_texto" db:"valor_texto"`
	FueraDeRango     string     `json:"fuera_de_rango" db:"fuera_de_rango"`
	CapturadoEn      *time.Time `json:"capturado_en" db:"capturado_en"`
}

type LabOrderWorksheet struct {
	OrdenID   int64                   `json:"orden_id"`
	Tubos     []LabTubeGroup          `json:"tubos"`
	Analitos  []LabResultWorksheetRow `json:"analitos"`
}

type LabCatalogSeedSummary struct {
	AnalitosCount int `json:"analitos_count"`
	RangosCount   int `json:"rangos_count"`
	EstudiosCount int `json:"estudios_count"`
}

type LabExpansionPlan struct {
	Analitos      []LabAnalyteSeed
	Tubos         []LabTubeGroup
	Indicaciones  []string
}

func LoadLabCatalogMX() (LabCatalogFile, error) {
	var cat LabCatalogFile
	if err := json.Unmarshal(labCatalogMXJSON, &cat); err != nil {
		return cat, fmt.Errorf("parse catalogo_laboratorio_mx.json: %w", err)
	}
	return cat, nil
}

func TubeRecommendationForSample(tipoMuestra string) string {
	low := strings.ToLower(strings.TrimSpace(tipoMuestra))
	switch {
	case strings.Contains(low, "edta"):
		return "Tubo tapa lila (EDTA)"
	case strings.Contains(low, "citrato"):
		return "Tubo tapa azul (Citrato)"
	case strings.Contains(low, "orina"):
		return "Frasco estéril para orina"
	case strings.Contains(low, "suero"):
		return "Tubo tapa roja / oro (gel separador)"
	default:
		return "Contenedor estándar (" + strings.TrimSpace(tipoMuestra) + ")"
	}
}

func EvaluateLabResult(valor float64, min *float64, max *float64) string {
	if min != nil && valor < *min {
		return "BAJO"
	}
	if max != nil && valor > *max {
		return "ALTO"
	}
	return "NORMAL"
}

func PickReferenceRange(ranges []LabAnalyteRange, tenantID int64, sexo string, edadDias int) *LabAnalyteRange {
	sexNorm := strings.ToUpper(strings.TrimSpace(sexo))
	if sexNorm != "M" && sexNorm != "F" {
		sexNorm = "A"
	}

	var best *LabAnalyteRange
	bestScore := -1

	for i := range ranges {
		r := &ranges[i]
		if r.TenantID != nil && *r.TenantID != tenantID {
			continue
		}
		if edadDias < r.EdadMinDias || edadDias > r.EdadMaxDias {
			continue
		}
		rSex := strings.ToUpper(strings.TrimSpace(r.Sexo))
		if rSex != "A" && rSex != sexNorm {
			continue
		}
		score := 0
		if r.TenantID != nil && *r.TenantID == tenantID {
			score += 10
		}
		if rSex == sexNorm && sexNorm != "A" {
			score += 5
		}
		if score > bestScore {
			bestScore = score
			best = r
		}
	}
	return best
}

func DeduplicateStudyAnalytes(cat LabCatalogFile, studyCodes []string) LabExpansionPlan {
	analyteByCode := make(map[string]LabAnalyteSeed, len(cat.Analitos))
	for _, a := range cat.Analitos {
		analyteByCode[strings.ToUpper(strings.TrimSpace(a.CodigoLOINC))] = a
	}
	studyByCode := make(map[string]LabStudySeed, len(cat.EstudiosCatalogo))
	for _, s := range cat.EstudiosCatalogo {
		studyByCode[strings.ToUpper(strings.TrimSpace(s.CodigoInterno))] = s
	}

	seenAnalytes := make(map[string]bool)
	seenNotes := make(map[string]bool)
	tubeCounts := make(map[string]int)
	var out LabExpansionPlan

	for _, raw := range studyCodes {
		code := strings.ToUpper(strings.TrimSpace(raw))
		study, ok := studyByCode[code]
		if !ok {
			continue
		}
		note := strings.TrimSpace(study.IndicacionesPaciente)
		if note != "" && !seenNotes[note] {
			seenNotes[note] = true
			out.Indicaciones = append(out.Indicaciones, note)
		}
		for _, loinc := range study.AnalitosLOINC {
			lCode := strings.ToUpper(strings.TrimSpace(loinc))
			if seenAnalytes[lCode] {
				continue
			}
			a, found := analyteByCode[lCode]
			if !found {
				continue
			}
			seenAnalytes[lCode] = true
			out.Analitos = append(out.Analitos, a)
			tubeCounts[a.TipoMuestra]++
		}
	}

	for sample, count := range tubeCounts {
		out.Tubos = append(out.Tubos, LabTubeGroup{
			TipoMuestra: sample,
			Tubo:        TubeRecommendationForSample(sample),
			Cantidad:    count,
		})
	}
	sort.Slice(out.Tubos, func(i, j int) bool {
		return out.Tubos[i].TipoMuestra < out.Tubos[j].TipoMuestra
	})
	return out
}

func SeedLabCatalogMX(ctx context.Context) (LabCatalogSeedSummary, error) {
	cat, err := LoadLabCatalogMX()
	if err != nil {
		return LabCatalogSeedSummary{}, err
	}

	var summary LabCatalogSeedSummary
	type idRow struct {
		ID int64 `db:"id"`
	}

	analyteIDByLOINC := make(map[string]int64, len(cat.Analitos))

	for _, a := range cat.Analitos {
		if _, err := db.Exec(ctx,
			`insert into public.lab_analitos (codigo_loinc, nombre_estandar, tipo_muestra, unidad_medida, tipo_resultado)
			 values (?, ?, ?, ?, ?)
			 on conflict (codigo_loinc) do nothing`,
			a.CodigoLOINC, a.NombreEstandar, a.TipoMuestra, a.UnidadMedida, a.TipoResultado,
		); err != nil {
			return summary, err
		}
		row, err := db.SelectOne[idRow](ctx, `select id from public.lab_analitos where codigo_loinc = ?`, a.CodigoLOINC)
		if err != nil {
			return summary, err
		}
		analyteIDByLOINC[a.CodigoLOINC] = row.ID
		summary.AnalitosCount++

		for _, r := range a.RangosBase {
			if _, err := db.Exec(ctx,
				`insert into public.lab_analito_rangos (analito_id, tenant_id, sexo, edad_min_dias, edad_max_dias, rango_min, rango_max, metodo)
				 values (?, null, ?, ?, ?, ?, ?, ?)
				 on conflict do nothing`,
				row.ID, strings.ToUpper(r.Sexo), r.EdadMinDias, r.EdadMaxDias, r.Min, r.Max, r.Metodo,
			); err != nil {
				return summary, err
			}
			summary.RangosCount++
		}
	}

	for _, s := range cat.EstudiosCatalogo {
		if _, err := db.Exec(ctx,
			`insert into public.lab_estudios_catalogo (tenant_id, codigo_interno, nombre_comercial, es_perfil, indicaciones_paciente, activo)
			 values (null, ?, ?, ?, ?, true)
			 on conflict do nothing`,
			s.CodigoInterno, s.NombreComercial, s.EsPerfil, s.IndicacionesPaciente,
		); err != nil {
			return summary, err
		}
		row, err := db.SelectOne[idRow](ctx,
			`select id from public.lab_estudios_catalogo where tenant_id is null and codigo_interno = ?`,
			s.CodigoInterno,
		)
		if err != nil {
			return summary, err
		}
		summary.EstudiosCount++

		for _, loinc := range s.AnalitosLOINC {
			aID, ok := analyteIDByLOINC[loinc]
			if !ok {
				continue
			}
			if _, err := db.Exec(ctx,
				`insert into public.lab_estudio_analitos (estudio_id, analito_id)
				 values (?, ?)
				 on conflict do nothing`,
				row.ID, aID,
			); err != nil {
				return summary, err
			}
		}
	}

	return summary, nil
}

func ListLabCatalogStudies(ctx context.Context, tenantID int64) ([]LabCatalogStudyView, error) {
	type studyRow struct {
		ID                   int64  `db:"id"`
		CodigoInterno        string `db:"codigo_interno"`
		NombreComercial      string `db:"nombre_comercial"`
		EsPerfil             bool   `db:"es_perfil"`
		IndicacionesPaciente string `db:"indicaciones_paciente"`
	}
	type linkRow struct {
		EstudioID   int64  `db:"estudio_id"`
		CodigoLOINC string `db:"codigo_loinc"`
		TipoMuestra string `db:"tipo_muestra"`
	}

	rows, err := db.Select[studyRow](ctx,
		`select id, codigo_interno, nombre_comercial, es_perfil, indicaciones_paciente
		 from public.lab_estudios_catalogo
		 where activo = true and (tenant_id is null or tenant_id = ?)
		 order by es_perfil desc, nombre_comercial asc`,
		tenantID,
	)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		if _, seedErr := SeedLabCatalogMX(ctx); seedErr == nil {
			rows, err = db.Select[studyRow](ctx,
				`select id, codigo_interno, nombre_comercial, es_perfil, indicaciones_paciente
				 from public.lab_estudios_catalogo
				 where activo = true and (tenant_id is null or tenant_id = ?)
				 order by es_perfil desc, nombre_comercial asc`,
				tenantID,
			)
			if err != nil {
				return nil, err
			}
		}
	}

	links, err := db.Select[linkRow](ctx,
		`select ea.estudio_id, a.codigo_loinc, a.tipo_muestra
		 from public.lab_estudio_analitos ea
		 join public.lab_analitos a on a.id = ea.analito_id`,
	)
	if err != nil {
		return nil, err
	}

	loincByStudy := make(map[int64][]string)
	sampleByStudy := make(map[int64]map[string]bool)
	for _, l := range links {
		loincByStudy[l.EstudioID] = append(loincByStudy[l.EstudioID], l.CodigoLOINC)
		if sampleByStudy[l.EstudioID] == nil {
			sampleByStudy[l.EstudioID] = make(map[string]bool)
		}
		sampleByStudy[l.EstudioID][l.TipoMuestra] = true
	}

	out := make([]LabCatalogStudyView, 0, len(rows))
	for _, r := range rows {
		codes := loincByStudy[r.ID]
		var samples []string
		var tubes []string
		for s := range sampleByStudy[r.ID] {
			samples = append(samples, s)
			tubes = append(tubes, TubeRecommendationForSample(s))
		}
		sort.Strings(samples)
		sort.Strings(tubes)
		out = append(out, LabCatalogStudyView{
			ID:                   r.ID,
			CodigoInterno:        r.CodigoInterno,
			NombreComercial:      r.NombreComercial,
			EsPerfil:             r.EsPerfil,
			IndicacionesPaciente: r.IndicacionesPaciente,
			AnalitosCount:        len(codes),
			AnalitosLOINC:        codes,
			TiposMuestra:         samples,
			Tubos:                tubes,
		})
	}
	return out, nil
}

func ExpandLabOrderAnalytes(ctx context.Context, tenantID, ordenID, pacienteID int64, sexo string, edadDias int, studyCodes []string) (LabOrderWorksheet, error) {
	if len(studyCodes) == 0 {
		return LabOrderWorksheet{}, ErrNoStudiesSelected
	}
	if _, err := SeedLabCatalogMX(ctx); err != nil {
		return LabOrderWorksheet{}, err
	}

	type analyteRow struct {
		ID             int64  `db:"id"`
		CodigoLOINC    string `db:"codigo_loinc"`
		NombreEstandar string `db:"nombre_estandar"`
		TipoMuestra    string `db:"tipo_muestra"`
		UnidadMedida   string `db:"unidad_medida"`
	}
	type rangeRow struct {
		ID          int64   `db:"id"`
		AnalitoID   int64   `db:"analito_id"`
		TenantID    *int64  `db:"tenant_id"`
		Sexo        string  `db:"sexo"`
		EdadMinDias int     `db:"edad_min_dias"`
		EdadMaxDias int     `db:"edad_max_dias"`
		RangoMin    float64 `db:"rango_min"`
		RangoMax    float64 `db:"rango_max"`
		Metodo      string  `db:"metodo"`
	}

	// Build placeholders for study codes
	cleaned := make([]any, 0, len(studyCodes)+1)
	placeholders := make([]string, 0, len(studyCodes))
	cleaned = append(cleaned, tenantID)
	for _, c := range studyCodes {
		val := strings.ToUpper(strings.TrimSpace(c))
		if val == "" {
			continue
		}
		placeholders = append(placeholders, "?")
		cleaned = append(cleaned, val)
	}
	if len(placeholders) == 0 {
		return LabOrderWorksheet{}, ErrNoStudiesSelected
	}

	analytes, err := db.Select[analyteRow](ctx,
		fmt.Sprintf(`select distinct a.id, a.codigo_loinc, a.nombre_estandar, a.tipo_muestra, a.unidad_medida
		 from public.lab_estudios_catalogo ec
		 join public.lab_estudio_analitos ea on ea.estudio_id = ec.id
		 join public.lab_analitos a on a.id = ea.analito_id
		 where (ec.tenant_id is null or ec.tenant_id = ?)
		   and upper(ec.codigo_interno) in (%s)
		 order by a.tipo_muestra, a.nombre_estandar`, strings.Join(placeholders, ",")),
		cleaned...,
	)
	if err != nil {
		return LabOrderWorksheet{}, err
	}

	allRanges, err := db.Select[rangeRow](ctx,
		`select id, analito_id, tenant_id, sexo, edad_min_dias, edad_max_dias, rango_min, rango_max, metodo
		 from public.lab_analito_rangos
		 where tenant_id is null or tenant_id = ?`,
		tenantID,
	)
	if err != nil {
		return LabOrderWorksheet{}, err
	}
	rangesByAnalyte := make(map[int64][]LabAnalyteRange)
	for _, r := range allRanges {
		rangesByAnalyte[r.AnalitoID] = append(rangesByAnalyte[r.AnalitoID], LabAnalyteRange{
			ID:          r.ID,
			AnalitoID:   r.AnalitoID,
			TenantID:    r.TenantID,
			Sexo:        r.Sexo,
			EdadMinDias: r.EdadMinDias,
			EdadMaxDias: r.EdadMaxDias,
			RangoMin:    r.RangoMin,
			RangoMax:    r.RangoMax,
			Metodo:      r.Metodo,
		})
	}

	for _, a := range analytes {
		best := PickReferenceRange(rangesByAnalyte[a.ID], tenantID, sexo, edadDias)
		var rMin, rMax *float64
		metodo := ""
		if best != nil {
			vMin, vMax := best.RangoMin, best.RangoMax
			rMin, rMax = &vMin, &vMax
			metodo = best.Metodo
		}
		if _, err := db.Exec(ctx,
			`insert into public.lab_resultados_analitos
			 (tenant_id, orden_id, paciente_id, analito_id, codigo_loinc, nombre_estandar, tipo_muestra,
			  rango_min_aplicado, rango_max_aplicado, unidad_aplicada, metodo_utilizado, fuera_de_rango)
			 values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'PENDIENTE')
			 on conflict (tenant_id, orden_id, analito_id) do nothing`,
			tenantID, ordenID, pacienteID, a.ID, a.CodigoLOINC, a.NombreEstandar, a.TipoMuestra,
			rMin, rMax, a.UnidadMedida, metodo,
		); err != nil {
			return LabOrderWorksheet{}, err
		}
	}

	return GetLabOrderWorksheet(ctx, tenantID, ordenID)
}

func GetLabOrderWorksheet(ctx context.Context, tenantID, ordenID int64) (LabOrderWorksheet, error) {
	rows, err := db.Select[LabResultWorksheetRow](ctx,
		`select id, orden_id, paciente_id, analito_id, codigo_loinc, nombre_estandar, tipo_muestra,
		        rango_min_aplicado, rango_max_aplicado, unidad_aplicada, metodo_utilizado,
		        valor_numerico, valor_texto, fuera_de_rango, capturado_en
		 from public.lab_resultados_analitos
		 where tenant_id = ? and orden_id = ?
		 order by tipo_muestra, nombre_estandar`,
		tenantID, ordenID,
	)
	if err != nil {
		return LabOrderWorksheet{}, err
	}
	tubeCounts := make(map[string]int)
	for _, r := range rows {
		tubeCounts[r.TipoMuestra]++
	}
	var tubes []LabTubeGroup
	for sample, count := range tubeCounts {
		tubes = append(tubes, LabTubeGroup{
			TipoMuestra: sample,
			Tubo:        TubeRecommendationForSample(sample),
			Cantidad:    count,
		})
	}
	sort.Slice(tubes, func(i, j int) bool {
		return tubes[i].TipoMuestra < tubes[j].TipoMuestra
	})
	return LabOrderWorksheet{
		OrdenID:  ordenID,
		Tubos:    tubes,
		Analitos: rows,
	}, nil
}

func CaptureLabAnalyteResult(ctx context.Context, tenantID, userID, resultID int64, valor float64) (LabResultWorksheetRow, error) {
	row, err := db.SelectOne[LabResultWorksheetRow](ctx,
		`select id, orden_id, paciente_id, analito_id, codigo_loinc, nombre_estandar, tipo_muestra,
		        rango_min_aplicado, rango_max_aplicado, unidad_aplicada, metodo_utilizado,
		        valor_numerico, valor_texto, fuera_de_rango, capturado_en
		 from public.lab_resultados_analitos
		 where tenant_id = ? and id = ?`,
		tenantID, resultID,
	)
	if err != nil {
		if db.IsNotFound(err) {
			return LabResultWorksheetRow{}, ErrLabResultNotFound
		}
		return LabResultWorksheetRow{}, err
	}
	flag := EvaluateLabResult(valor, row.RangoMinAplicado, row.RangoMaxAplicado)
	updated, err := db.SelectOne[LabResultWorksheetRow](ctx,
		`update public.lab_resultados_analitos
		 set valor_numerico = ?, fuera_de_rango = ?, capturado_por = ?, capturado_en = now(), updated_at = now()
		 where tenant_id = ? and id = ?
		 returning id, orden_id, paciente_id, analito_id, codigo_loinc, nombre_estandar, tipo_muestra,
		           rango_min_aplicado, rango_max_aplicado, unidad_aplicada, metodo_utilizado,
		           valor_numerico, valor_texto, fuera_de_rango, capturado_en`,
		valor, flag, userID, tenantID, resultID,
	)
	return updated, err
}
