package certification

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/db"
)

type CatalogEntry struct {
	Code        string `json:"code"`
	Description string `json:"description"`
}

// Allow-listed DGIS/INEGI catalog tables in omnia_medical PostgreSQL schema `catalogos`.
var dgisTableSpecs = map[string]struct {
	Table string
	Code  string
	Label string
}{
	"entidades":        {Table: "catalogos.entidades_federativas", Code: "clave", Label: "nombre"},
	"municipios":       {Table: "catalogos.municipios", Code: "cvegeo", Label: "nombre"},
	"localidades":      {Table: "catalogos.localidades", Code: "cvegeo", Label: "nombre"},
	"codigos_postales": {Table: "catalogos.codigos_postales", Code: "codigo_postal", Label: "asentamiento"},
	"clues":            {Table: "catalogos.establecimientos_clues", Code: "clues", Label: "nombre_unidad"},
	"cie9mc":           {Table: "catalogos.cie9mc_procedimientos", Code: "clave", Label: "nombre"},
	"cif":              {Table: "catalogos.cif_discapacidad", Code: "clave", Label: "descripcion"},
	"generales":        {Table: "catalogos.dgis_catalogos_generales", Code: "clave", Label: "nombre"},
	"formacion":        {Table: "catalogos.formacion_academica", Code: "clave", Label: "nombre"},
	"lenguas":          {Table: "catalogos.lenguas_indigenas", Code: "clave_lengua", Label: "lengua"},
	"nacionalidades":   {Table: "catalogos.nacionalidades", Code: "clave_nacionalidad", Label: "pais"},
	"religiones":       {Table: "catalogos.religiones", Code: "clave_religion", Label: "religion"},
	"cie10":            {Table: "salud.cie10_catalog", Code: "clave", Label: "descripcion"},
}

func SearchDgisCatalog(ctx context.Context, catalogKey, query string, limit int) ([]CatalogEntry, error) {
	spec, ok := dgisTableSpecs[catalogKey]
	if !ok {
		return nil, fmt.Errorf("catálogo DGIS no reconocido: %s", catalogKey)
	}
	if limit <= 0 || limit > 100 {
		limit = 25
	}

	type row struct {
		Code        string `db:"code"`
		Description string `db:"description"`
	}

	q := strings.TrimSpace(query)
	var rows []row
	var err error
	if q == "" {
		sql := fmt.Sprintf("select %s::text as code, %s::text as description from %s order by 1 limit ?", spec.Code, spec.Label, spec.Table)
		rows, err = db.Select[row](ctx, sql, limit)
	} else {
		like := "%" + q + "%"
		sql := fmt.Sprintf("select %s::text as code, %s::text as description from %s where %s::text ilike ? or %s::text ilike ? order by 1 limit ?", spec.Code, spec.Label, spec.Table, spec.Code, spec.Label)
		rows, err = db.Select[row](ctx, sql, like, like, limit)
	}
	if err != nil {
		return nil, err
	}

	out := make([]CatalogEntry, 0, len(rows))
	for _, r := range rows {
		out = append(out, CatalogEntry{Code: r.Code, Description: r.Description})
	}
	return out, nil
}

// SAT CFDI 4.0 core catalogs in memory (zero DB overhead, sub-microsecond lookups).
var satCatalogs = map[string][]CatalogEntry{
	"regimenes_fiscales": {
		{Code: "601", Description: "General de Ley Personas Morales"},
		{Code: "603", Description: "Personas Morales con Fines no Lucrativos"},
		{Code: "605", Description: "Sueldos y Salarios e Ingresos Asimilados a Salarios"},
		{Code: "612", Description: "Personas Físicas con Actividades Empresariales y Profesionales"},
		{Code: "616", Description: "Sin obligaciones fiscales"},
		{Code: "626", Description: "Régimen Simplificado de Confianza"},
	},
	"usos_cfdi": {
		{Code: "D01", Description: "Honorarios médicos, dentales y gastos hospitalarios"},
		{Code: "D02", Description: "Gastos médicos por incapacidad o discapacidad"},
		{Code: "G01", Description: "Adquisición de mercancías"},
		{Code: "G03", Description: "Gastos en general"},
		{Code: "S01", Description: "Sin efectos fiscales"},
		{Code: "CP01", Description: "Pagos"},
	},
	"formas_pago": {
		{Code: "01", Description: "Efectivo"},
		{Code: "02", Description: "Cheque nominativo"},
		{Code: "03", Description: "Transferencia electrónica de fondos"},
		{Code: "04", Description: "Tarjeta de crédito"},
		{Code: "28", Description: "Tarjeta de débito"},
		{Code: "99", Description: "Por definir"},
	},
	"metodos_pago": {
		{Code: "PUE", Description: "Pago en una sola exhibición"},
		{Code: "PPD", Description: "Pago en parcialidades o diferido"},
	},
	"claves_unidad": {
		{Code: "E48", Description: "Unidad de servicio"},
		{Code: "H87", Description: "Pieza"},
		{Code: "XBX", Description: "Caja"},
		{Code: "ACT", Description: "Actividad"},
	},
}

func SearchSatCatalog(catalogKey, query string) ([]CatalogEntry, error) {
	items, ok := satCatalogs[catalogKey]
	if !ok {
		return nil, fmt.Errorf("catálogo SAT no reconocido: %s", catalogKey)
	}
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return items, nil
	}

	filtered := make([]CatalogEntry, 0, len(items))
	for _, it := range items {
		if strings.Contains(strings.ToLower(it.Code), q) || strings.Contains(strings.ToLower(it.Description), q) {
			filtered = append(filtered, it)
		}
	}
	return filtered, nil
}
