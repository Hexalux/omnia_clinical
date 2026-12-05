package certification

import (
	"context"
	"time"
)

// SeedDgisGeneralCatalogs idempotently seeds official GIIS / NOM-024 general
// catalogs into `catalogos.dgis_catalogos_generales` (equivalent to DgisBaseCatalogsSeeder).
func SeedDgisGeneralCatalogs(ctx context.Context) (int, error) {
	now := time.Now().UTC()
	entries := [][3]string{
		// Derechohabiencia oficial GIIS
		{"derechohabiencia", "0", "NINGUNA"},
		{"derechohabiencia", "1", "IMSS"},
		{"derechohabiencia", "2", "ISSSTE"},
		{"derechohabiencia", "3", "PEMEX"},
		{"derechohabiencia", "4", "SEDENA"},
		{"derechohabiencia", "5", "SEMAR"},
		{"derechohabiencia", "6", "IMSS-BIENESTAR"},
		{"derechohabiencia", "8", "SEGURO PRIVADO"},
		{"derechohabiencia", "9", "NO ESPECIFICADA"},
		// Tipo de atención CEX
		{"cex_tipo_atencion", "1", "PRIMERA VEZ"},
		{"cex_tipo_atencion", "2", "SUBSECUENTE"},
		// Tipo de urgencia y triage URG
		{"urg_tipo_urgencia", "1", "URGENCIA CALIFICADA"},
		{"urg_tipo_urgencia", "2", "URGENCIA NO CALIFICADA"},
		{"urg_triage", "1", "ROJO — ATENCIÓN INMEDIATA (REANIMACIÓN)"},
		{"urg_triage", "2", "NARANJA — EMERGENCIA (10 MIN)"},
		{"urg_triage", "3", "AMARILLO — URGENTE (30 MIN)"},
		{"urg_triage", "4", "VERDE — URGENCIA MENOR (60-120 MIN)"},
		{"urg_triage", "5", "AZUL — NO URGENTE"},
		{"urg_destino", "1", "DOMICILIO"},
		{"urg_destino", "2", "HOSPITALIZACIÓN"},
		{"urg_destino", "3", "TRASLADO A OTRA UNIDAD"},
		{"urg_destino", "4", "DEFUNCIÓN"},
		// Motivos de egreso EGR
		{"egr_motivo_egreso", "1", "CURACIÓN"},
		{"egr_motivo_egreso", "2", "MEJORÍA"},
		{"egr_motivo_egreso", "3", "VOLUNTARIO"},
		{"egr_motivo_egreso", "4", "PASE A OTRO HOSPITAL"},
		{"egr_motivo_egreso", "5", "DEFUNCIÓN"},
		// Intencionalidad NOM-046 Lesiones
		{"lesion_intencionalidad", "1", "ACCIDENTAL"},
		{"lesion_intencionalidad", "2", "VIOLENCIA FAMILIAR"},
		{"lesion_intencionalidad", "3", "VIOLENCIA NO FAMILIAR"},
		{"lesion_intencionalidad", "4", "AUTOINFLIGIDA"},
		// Planificación familiar
		{"planif_fam_metodo", "1", "HORMONAL ORAL"},
		{"planif_fam_metodo", "2", "HORMONAL INYECTABLE"},
		{"planif_fam_metodo", "3", "IMPLANTE SUBDÉRMICO"},
		{"planif_fam_metodo", "4", "DIU"},
		{"planif_fam_metodo", "5", "PRESERVATIVO"},
		{"planif_fam_metodo", "6", "OTB / VASECTOMÍA"},
	}

	rows := make([][]any, 0, len(entries))
	for _, e := range entries {
		rows = append(rows, []any{e[0], e[1], e[2], now, now})
	}

	err := upsertBatch(ctx, batchSpec{
		table:      "catalogos.dgis_catalogos_generales",
		columns:    []string{"tipo", "clave", "nombre", "created_at", "updated_at"},
		conflict:   []string{"tipo", "clave"},
		updateCols: []string{"nombre", "updated_at"},
	}, rows)
	if err != nil {
		return 0, err
	}
	return len(rows), nil
}
