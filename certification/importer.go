package certification

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"go.laravel.com/db"
)

type ImportOptions struct {
	Only      string
	ChunkSize int
	Limit     int
}

type ImportSummary struct {
	Catalog string `json:"catalog"`
	Status  string `json:"status"`
	Rows    int    `json:"rows"`
}

var (
	autoBootOnce sync.Once
	errStopLimit = errors.New("stop-limit")
)

type batchSpec struct {
	table      string
	columns    []string
	conflict   []string
	updateCols []string
}

func trunc(s string, maxRunes int) string {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	runes := []rune(s)
	return string(runes[:maxRunes])
}

func padLeft(s string, width int) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	for len(s) < width {
		s = "0" + s
	}
	return s
}

func cellAt(row []string, idx int) string {
	if idx < 0 || idx >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[idx])
}

func colByHeader(row, headers []string, names []string, fallback int) string {
	if len(headers) > 0 {
		for _, want := range names {
			w := strings.ToUpper(strings.TrimSpace(want))
			for i, h := range headers {
				if strings.ToUpper(strings.TrimSpace(h)) == w {
					return cellAt(row, i)
				}
			}
		}
	}
	return cellAt(row, fallback)
}

func nilIfEmpty(s string) any {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return s
}

func upsertBatch(ctx context.Context, spec batchSpec, rows [][]any) error {
	if len(rows) == 0 {
		return nil
	}

	// Deduplicate by conflict key within the chunk so PostgreSQL ON CONFLICT succeeds.
	conflictIdx := make([]int, len(spec.conflict))
	for i, c := range spec.conflict {
		for j, col := range spec.columns {
			if col == c {
				conflictIdx[i] = j
				break
			}
		}
	}
	seen := make(map[string]int, len(rows))
	deduped := make([][]any, 0, len(rows))
	for _, r := range rows {
		var kb strings.Builder
		for _, idx := range conflictIdx {
			kb.WriteString(fmt.Sprint(r[idx]))
			kb.WriteByte('|')
		}
		k := kb.String()
		if pos, exists := seen[k]; exists {
			deduped[pos] = r
		} else {
			seen[k] = len(deduped)
			deduped = append(deduped, r)
		}
	}

	var b strings.Builder
	b.WriteString("insert into ")
	b.WriteString(spec.table)
	b.WriteString(" (")
	b.WriteString(strings.Join(spec.columns, ", "))
	b.WriteString(") values ")

	args := make([]any, 0, len(deduped)*len(spec.columns))
	for i, r := range deduped {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteByte('(')
		for j := range spec.columns {
			if j > 0 {
				b.WriteString(", ")
			}
			b.WriteByte('?')
		}
		b.WriteByte(')')
		args = append(args, r...)
	}

	b.WriteString(" on conflict (")
	b.WriteString(strings.Join(spec.conflict, ", "))
	b.WriteString(") do update set ")
	for i, c := range spec.updateCols {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(c)
		b.WriteString(" = excluded.")
		b.WriteString(c)
	}

	_, err := db.Exec(ctx, b.String(), args...)
	return err
}

func streamImport(ctx context.Context, file string, chunkSize, limit int, spec batchSpec, mapper func(row, headers []string, idx int, now time.Time) []any) (int, error) {
	if chunkSize < 50 {
		chunkSize = 500
	}
	now := time.Now().UTC()
	var headers []string
	batch := make([][]any, 0, chunkSize)
	total := 0

	flush := func() error {
		if len(batch) == 0 {
			return nil
		}
		if err := upsertBatch(ctx, spec, batch); err != nil {
			return err
		}
		total += len(batch)
		batch = batch[:0]
		return nil
	}

	err := StreamXLSX(file, func(idx int, row []string) error {
		if idx == 0 {
			headers = row
		}
		mapped := mapper(row, headers, idx, now)
		if mapped == nil {
			return nil
		}
		batch = append(batch, mapped)
		if len(batch) >= chunkSize {
			if err := flush(); err != nil {
				return err
			}
		}
		if limit > 0 && total+len(batch) >= limit {
			if err := flush(); err != nil {
				return err
			}
			return errStopLimit
		}
		return nil
	})
	if err != nil && !errors.Is(err, errStopLimit) {
		return total, err
	}
	if err := flush(); err != nil {
		return total, err
	}
	return total, nil
}

// ImportDgisCatalogs imports official DGIS/INEGI Excel catalogs into PostgreSQL
// schema `catalogos` (and `salud.cie10_catalog`) idempotently in streaming batches.
func ImportDgisCatalogs(ctx context.Context, basePath string, opts ImportOptions) ([]ImportSummary, error) {
	if st, err := os.Stat(basePath); err != nil || !st.IsDir() {
		return nil, fmt.Errorf("no existe la carpeta de catálogos DGIS: %s", basePath)
	}
	if opts.ChunkSize <= 0 {
		opts.ChunkSize = 500
	}

	type job struct {
		key  string
		glob string
		run  func(file string) (int, error)
	}

	jobs := []job{
		{
			key:  "entidades",
			glob: filepath.Join("Estadisticos", "ENTIDAD_FEDERATIVA_*.xlsx"),
			run: func(file string) (int, error) {
				return streamImport(ctx, file, opts.ChunkSize, opts.Limit, batchSpec{
					table:      "catalogos.entidades_federativas",
					columns:    []string{"clave", "nombre", "abreviatura", "created_at", "updated_at"},
					conflict:   []string{"clave"},
					updateCols: []string{"nombre", "abreviatura", "updated_at"},
				}, func(row, headers []string, _ int, now time.Time) []any {
					clave := colByHeader(row, headers, []string{"CATALOG_KEY"}, 0)
					nombre := colByHeader(row, headers, []string{"ENTIDAD_FEDERATIVA"}, 1)
					if clave == "" || strings.EqualFold(clave, "CATALOG_KEY") {
						return nil
					}
					return []any{padLeft(clave, 2), trunc(nombre, 120), trunc(colByHeader(row, headers, []string{"ABREVIATURA"}, 2), 10), now, now}
				})
			},
		},
		{
			key:  "municipios",
			glob: filepath.Join("Estadisticos", "MUNICIPIOS_*.xlsx"),
			run: func(file string) (int, error) {
				return streamImport(ctx, file, opts.ChunkSize, opts.Limit, batchSpec{
					table:      "catalogos.municipios",
					columns:    []string{"entidad_clave", "municipio_clave", "cvegeo", "nombre", "created_at", "updated_at"},
					conflict:   []string{"cvegeo"},
					updateCols: []string{"entidad_clave", "municipio_clave", "nombre", "updated_at"},
				}, func(row, headers []string, _ int, now time.Time) []any {
					ent := colByHeader(row, headers, []string{"EFE_KEY"}, 0)
					mun := colByHeader(row, headers, []string{"CATALOG_KEY"}, 1)
					nombre := colByHeader(row, headers, []string{"MUNICIPIO"}, 2)
					cvegeo := colByHeader(row, headers, []string{"CVEGEO"}, 3)
					if ent == "" || strings.EqualFold(ent, "EFE_KEY") || cvegeo == "" {
						return nil
					}
					return []any{padLeft(ent, 2), padLeft(mun, 3), trunc(cvegeo, 5), trunc(nombre, 150), now, now}
				})
			},
		},
		{
			key:  "nacionalidades",
			glob: filepath.Join("Estadisticos", "CAT_NACIONALIDADES*.xlsx"),
			run: func(file string) (int, error) {
				return streamImport(ctx, file, opts.ChunkSize, opts.Limit, batchSpec{
					table:      "catalogos.nacionalidades",
					columns:    []string{"codigo_pais", "pais", "clave_nacionalidad", "created_at", "updated_at"},
					conflict:   []string{"clave_nacionalidad"},
					updateCols: []string{"codigo_pais", "pais", "updated_at"},
				}, func(row, headers []string, _ int, now time.Time) []any {
					clave := colByHeader(row, headers, []string{"CLAVE NACIONALIDAD"}, 2)
					pais := colByHeader(row, headers, []string{"PAIS"}, 1)
					if clave == "" || strings.EqualFold(clave, "CLAVE NACIONALIDAD") {
						return nil
					}
					return []any{nilIfEmpty(trunc(colByHeader(row, headers, []string{"CODIGO PAIS"}, 0), 10)), trunc(pais, 120), trunc(clave, 10), now, now}
				})
			},
		},
		{
			key:  "religiones",
			glob: filepath.Join("Estadisticos", "CAT_RELIGION_*.xlsx"),
			run: func(file string) (int, error) {
				return streamImport(ctx, file, opts.ChunkSize, opts.Limit, batchSpec{
					table:      "catalogos.religiones",
					columns:    []string{"clave_credo", "credo", "clave_grupo", "grupo", "clave_denominacion", "denominacion", "clave_religion", "religion", "created_at", "updated_at"},
					conflict:   []string{"clave_religion"},
					updateCols: []string{"credo", "grupo", "denominacion", "religion", "updated_at"},
				}, func(row, headers []string, _ int, now time.Time) []any {
					clave := colByHeader(row, headers, []string{"CLAVE RELIGION"}, 6)
					nombre := colByHeader(row, headers, []string{"RELIGIÓN", "RELIGION"}, 7)
					if clave == "" || strings.EqualFold(clave, "CLAVE RELIGION") {
						return nil
					}
					return []any{
						nilIfEmpty(trunc(colByHeader(row, headers, []string{"CLAVE CREDO"}, 0), 10)),
						nilIfEmpty(trunc(colByHeader(row, headers, []string{"CREDO"}, 1), 100)),
						nilIfEmpty(trunc(colByHeader(row, headers, []string{"CLAVE GRUPO"}, 2), 10)),
						nilIfEmpty(trunc(colByHeader(row, headers, []string{"GRUPO"}, 3), 120)),
						nilIfEmpty(trunc(colByHeader(row, headers, []string{"CLAVE DENOMINACIÓN", "CLAVE DENOMINACION"}, 4), 15)),
						nilIfEmpty(trunc(colByHeader(row, headers, []string{"DENOMINACIÓN", "DENOMINACION"}, 5), 150)),
						trunc(clave, 20),
						trunc(nombre, 200),
						now, now,
					}
				})
			},
		},
		{
			key:  "lenguas",
			glob: filepath.Join("Estadisticos", "LENGUA_INDIGENA_*.xlsx"),
			run: func(file string) (int, error) {
				return streamImport(ctx, file, opts.ChunkSize, opts.Limit, batchSpec{
					table:      "catalogos.lenguas_indigenas",
					columns:    []string{"clave_familia", "familia", "clave_grupo", "grupo", "clave_lengua", "lengua", "created_at", "updated_at"},
					conflict:   []string{"clave_lengua"},
					updateCols: []string{"familia", "grupo", "lengua", "updated_at"},
				}, func(row, headers []string, _ int, now time.Time) []any {
					clave := colByHeader(row, headers, []string{"CLAVE_LENGUA"}, 4)
					nombre := colByHeader(row, headers, []string{"LENGUA INDÍGENA", "LENGUA INDIGENA"}, 5)
					if clave == "" || strings.EqualFold(clave, "CLAVE_LENGUA") {
						return nil
					}
					return []any{
						nilIfEmpty(trunc(colByHeader(row, headers, []string{"CLAVE_FAMILIA"}, 0), 10)),
						nilIfEmpty(trunc(colByHeader(row, headers, []string{"FAMILIA"}, 1), 120)),
						nilIfEmpty(trunc(colByHeader(row, headers, []string{"CLAVE_GRUPO"}, 2), 10)),
						nilIfEmpty(trunc(colByHeader(row, headers, []string{"GRUPO"}, 3), 120)),
						trunc(clave, 15),
						trunc(nombre, 150),
						now, now,
					}
				})
			},
		},
		{
			key:  "formacion",
			glob: filepath.Join("Estadisticos", "FORMACION_ACADEMICA_*.xlsx"),
			run: func(file string) (int, error) {
				return streamImport(ctx, file, opts.ChunkSize, opts.Limit, batchSpec{
					table:      "catalogos.formacion_academica",
					columns:    []string{"clave", "nombre", "agrupacion", "grado", "created_at", "updated_at"},
					conflict:   []string{"clave"},
					updateCols: []string{"nombre", "agrupacion", "grado", "updated_at"},
				}, func(row, headers []string, _ int, now time.Time) []any {
					clave := colByHeader(row, headers, []string{"CATALOG_KEY"}, 0)
					nombre := colByHeader(row, headers, []string{"FORMACION_ACADEMICA"}, 1)
					if clave == "" || strings.EqualFold(clave, "CATALOG_KEY") {
						return nil
					}
					return []any{
						trunc(clave, 10),
						trunc(nombre, 150),
						nilIfEmpty(trunc(colByHeader(row, headers, []string{"AGRUPACION"}, 2), 100)),
						nilIfEmpty(trunc(colByHeader(row, headers, []string{"GRADO"}, 3), 20)),
						now, now,
					}
				})
			},
		},
		{
			key:  "cif",
			glob: filepath.Join("Medicos", "CIF*.xlsx"),
			run: func(file string) (int, error) {
				return streamImport(ctx, file, opts.ChunkSize, opts.Limit, batchSpec{
					table:      "catalogos.cif_discapacidad",
					columns:    []string{"clave", "descripcion", "created_at", "updated_at"},
					conflict:   []string{"clave"},
					updateCols: []string{"descripcion", "updated_at"},
				}, func(row, _ []string, _ int, now time.Time) []any {
					clave := cellAt(row, 0)
					desc := cellAt(row, 1)
					if clave == "" || desc == "" || strings.Contains(strings.ToUpper(clave), "CLASIFICACI") || strings.EqualFold(clave, "código") {
						return nil
					}
					return []any{trunc(clave, 25), trunc(desc, 300), now, now}
				})
			},
		},
		{
			key:  "cie9mc",
			glob: filepath.Join("Medicos", "PROCEDIMIENTO_*.xlsx"),
			run: func(file string) (int, error) {
				return streamImport(ctx, file, opts.ChunkSize, opts.Limit, batchSpec{
					table:      "catalogos.cie9mc_procedimientos",
					columns:    []string{"clave", "capitulo", "nombre", "sexo_permitido", "edad_minima", "edad_maxima", "principal", "created_at", "updated_at"},
					conflict:   []string{"clave"},
					updateCols: []string{"capitulo", "nombre", "sexo_permitido", "edad_minima", "edad_maxima", "principal", "updated_at"},
				}, func(row, headers []string, _ int, now time.Time) []any {
					clave := colByHeader(row, headers, []string{"CATALOG_KEY"}, 2)
					nombre := colByHeader(row, headers, []string{"PRO_NOMBRE"}, 3)
					if clave == "" || strings.EqualFold(clave, "CATALOG_KEY") {
						return nil
					}
					return []any{
						trunc(clave, 15),
						nilIfEmpty(trunc(colByHeader(row, headers, []string{"CAPITULO"}, 1), 10)),
						trunc(nombre, 300),
						nilIfEmpty(trunc(colByHeader(row, headers, []string{"SEX_TYPE"}, 8), 5)),
						nilIfEmpty(trunc(colByHeader(row, headers, []string{"PRO_EDAD_IA"}, 5), 15)),
						nilIfEmpty(trunc(colByHeader(row, headers, []string{"PRO_EDAD_FA"}, 7), 15)),
						nilIfEmpty(trunc(colByHeader(row, headers, []string{"PRO_PRINCIPAL"}, 10), 10)),
						now, now,
					}
				})
			},
		},
		{
			key:  "cie10",
			glob: filepath.Join("Medicos", "DIAGNOSTICOS_*", "*.xlsx"),
			run: func(file string) (int, error) {
				return streamImport(ctx, file, opts.ChunkSize, opts.Limit, batchSpec{
					table:      "salud.cie10_catalog",
					columns:    []string{"clave", "descripcion", "vigente", "created_at", "updated_at"},
					conflict:   []string{"clave"},
					updateCols: []string{"descripcion", "vigente", "updated_at"},
				}, func(row, headers []string, idx int, now time.Time) []any {
					if idx == 0 && strings.Contains(strings.ToUpper(strings.Join(row, "|")), "CATALOG_KEY") {
						return nil
					}
					clave := colByHeader(row, headers, []string{"CATALOG_KEY"}, 2)
					desc := colByHeader(row, headers, []string{"NOMBRE"}, 4)
					if clave == "" || desc == "" || strings.EqualFold(clave, "CATALOG_KEY") {
						return nil
					}
					return []any{trunc(clave, 10), trunc(desc, 255), true, now, now}
				})
			},
		},
		{
			key:  "clues",
			glob: filepath.Join("Estadisticos", "ESTABLECIMIENTO_SALUD_*.xlsx"),
			run: func(file string) (int, error) {
				return streamImport(ctx, file, opts.ChunkSize, opts.Limit, batchSpec{
					table:      "catalogos.establecimientos_clues",
					columns:    []string{"clues", "clave_institucion", "nombre_institucion", "entidad_clave", "municipio_clave", "localidad_clave", "jurisdiccion_clave", "tipo_establecimiento", "tipologia_clave", "nombre_tipologia", "nombre_unidad", "estatus_operacion", "created_at", "updated_at"},
					conflict:   []string{"clues"},
					updateCols: []string{"clave_institucion", "nombre_institucion", "entidad_clave", "municipio_clave", "localidad_clave", "tipo_establecimiento", "nombre_tipologia", "nombre_unidad", "estatus_operacion", "updated_at"},
				}, func(row, headers []string, _ int, now time.Time) []any {
					clues := colByHeader(row, headers, []string{"CLUES"}, 0)
					if clues == "" || strings.EqualFold(clues, "CLUES") {
						return nil
					}
					return []any{
						trunc(clues, 15),
						nilIfEmpty(trunc(colByHeader(row, headers, []string{"CLAVE DE LA INSTITUCION"}, 1), 20)),
						nilIfEmpty(trunc(colByHeader(row, headers, []string{"NOMBRE DE LA INSTITUCION"}, 2), 150)),
						nilIfEmpty(padLeft(colByHeader(row, headers, []string{"CLAVE DE LA ENTIDAD"}, 3), 2)),
						nilIfEmpty(padLeft(colByHeader(row, headers, []string{"CLAVE DEL MUNICIPIO"}, 5), 3)),
						nilIfEmpty(padLeft(colByHeader(row, headers, []string{"CLAVE DE LA LOCALIDAD"}, 7), 4)),
						nilIfEmpty(trunc(colByHeader(row, headers, []string{"CLAVE DE LA JURISDICCION"}, 9), 10)),
						nilIfEmpty(trunc(colByHeader(row, headers, []string{"NOMBRE TIPO ESTABLECIMIENTO"}, 12), 100)),
						nilIfEmpty(trunc(colByHeader(row, headers, []string{"CLAVE DE TIPOLOGIA"}, 13), 20)),
						nilIfEmpty(trunc(colByHeader(row, headers, []string{"NOMBRE DE TIPOLOGIA"}, 14), 150)),
						nilIfEmpty(trunc(colByHeader(row, headers, []string{"NOMBRE DE LA UNIDAD", "NOMBRE DE TIPOLOGIA"}, 15), 255)),
						nilIfEmpty(trunc(colByHeader(row, headers, []string{"ESTATUS DE OPERACION"}, 16), 60)),
						now, now,
					}
				})
			},
		},
		{
			key:  "localidades",
			glob: filepath.Join("Estadisticos", "LOCALIDADES_*.xlsx"),
			run: func(file string) (int, error) {
				return streamImport(ctx, file, opts.ChunkSize, opts.Limit, batchSpec{
					table:      "catalogos.localidades",
					columns:    []string{"entidad_clave", "municipio_clave", "localidad_clave", "cvegeo", "nombre", "created_at", "updated_at"},
					conflict:   []string{"cvegeo"},
					updateCols: []string{"entidad_clave", "municipio_clave", "localidad_clave", "nombre", "updated_at"},
				}, func(row, _ []string, idx int, now time.Time) []any {
					if idx == 0 && (strings.Contains(strings.ToUpper(cellAt(row, 4)), "CVEGEO") || cellAt(row, 0) == "" || cellAt(row, 0)[0] < '0' || cellAt(row, 0)[0] > '9') {
						return nil
					}
					ent := padLeft(cellAt(row, 0), 2)
					mun := padLeft(cellAt(row, 1), 3)
					loc := padLeft(cellAt(row, 2), 4)
					nombre := cellAt(row, 3)
					if ent == "" || nombre == "" || ent[0] < '0' || ent[0] > '9' {
						return nil
					}
					return []any{ent, mun, loc, trunc(ent+mun+loc, 9), trunc(nombre, 200), now, now}
				})
			},
		},
		{
			key:  "codigos_postales",
			glob: filepath.Join("Estadisticos", "CODIGO_POSTAL*.*"),
			run: func(file string) (int, error) {
				return importCodigosPostales(ctx, file, opts.ChunkSize, opts.Limit)
			},
		},
	}

	summaries := make([]ImportSummary, 0, len(jobs)+1)
	only := strings.TrimSpace(opts.Only)
	if only == "" || only == "generales" {
		n, err := SeedDgisGeneralCatalogs(ctx)
		if err != nil {
			summaries = append(summaries, ImportSummary{Catalog: "generales", Status: "error: " + err.Error(), Rows: 0})
		} else {
			summaries = append(summaries, ImportSummary{Catalog: "generales", Status: "sembrado", Rows: n})
		}
	}
	for _, j := range jobs {
		if only != "" && only != j.key {
			continue
		}
		matches, _ := filepath.Glob(filepath.Join(basePath, j.glob))
		if len(matches) == 0 {
			summaries = append(summaries, ImportSummary{Catalog: j.key, Status: "omitido (archivo no encontrado)", Rows: 0})
			continue
		}
		n, err := j.run(matches[0])
		if err != nil {
			summaries = append(summaries, ImportSummary{Catalog: j.key, Status: "error: " + err.Error(), Rows: n})
			continue
		}
		summaries = append(summaries, ImportSummary{Catalog: j.key, Status: "importado", Rows: n})
	}

	return summaries, nil
}

func importCodigosPostales(ctx context.Context, file string, chunkSize, limit int) (int, error) {
	if chunkSize < 50 {
		chunkSize = 500
	}
	spec := batchSpec{
		table:      "catalogos.codigos_postales",
		columns:    []string{"codigo_postal", "asentamiento", "tipo_asentamiento", "entidad_clave", "municipio_clave", "cvegeo_municipio", "created_at", "updated_at"},
		conflict:   []string{"codigo_postal", "asentamiento"},
		updateCols: []string{"tipo_asentamiento", "entidad_clave", "municipio_clave", "cvegeo_municipio", "updated_at"},
	}

	now := time.Now().UTC()
	batch := make([][]any, 0, chunkSize)
	total := 0

	flush := func() error {
		if len(batch) == 0 {
			return nil
		}
		if err := upsertBatch(ctx, spec, batch); err != nil {
			return err
		}
		total += len(batch)
		batch = batch[:0]
		return nil
	}

	var headers []string
	processRow := func(rowIdx int, row []string) error {
		if rowIdx == 0 {
			headers = row
			return nil
		}
		cpRaw := colByHeader(row, headers, []string{"d_codigo", "CODIGO_POSTAL", "CP"}, 0)
		if cpRaw == "" || strings.Contains(strings.ToUpper(cpRaw), "CODIGO") || cpRaw[0] < '0' || cpRaw[0] > '9' {
			return nil
		}
		cp := padLeft(cpRaw, 5)
		asentamiento := colByHeader(row, headers, []string{"d_asenta", "ASENTAMIENTO"}, 1)
		if cp == "00000" || asentamiento == "" {
			return nil
		}
		tipo := colByHeader(row, headers, []string{"d_tipo_asenta", "TIPO_ASENTAMIENTO"}, 2)
		ent := padLeft(colByHeader(row, headers, []string{"c_estado", "ENTIDAD_CLAVE"}, 7), 2)
		mun := padLeft(colByHeader(row, headers, []string{"c_mnpio", "MUNICIPIO_CLAVE"}, 11), 3)
		cvegeo := ""
		if ent != "" && mun != "" {
			cvegeo = trunc(ent+mun, 5)
		}

		batch = append(batch, []any{
			trunc(cp, 5),
			trunc(asentamiento, 200),
			nilIfEmpty(trunc(tipo, 100)),
			nilIfEmpty(trunc(ent, 2)),
			nilIfEmpty(trunc(mun, 3)),
			nilIfEmpty(cvegeo),
			now, now,
		})
		if len(batch) >= chunkSize {
			if err := flush(); err != nil {
				return err
			}
		}
		if limit > 0 && total+len(batch) >= limit {
			if err := flush(); err != nil {
				return err
			}
			return errStopLimit
		}
		return nil
	}

	var err error
	if strings.HasSuffix(strings.ToLower(file), ".xls") {
		lastSheet := -1
		err = StreamXLS(file, func(sheetIdx, rowIdx int, cells []string) error {
			if sheetIdx != lastSheet {
				lastSheet = sheetIdx
				headers = nil
			}
			return processRow(rowIdx, cells)
		})
	} else {
		err = StreamXLSX(file, processRow)
	}
	if err != nil && !errors.Is(err, errStopLimit) {
		return total, err
	}
	if err := flush(); err != nil {
		return total, err
	}
	return total, nil
}

// EnsureCatalogsLoadedAsync checks once on startup whether `catalogos.entidades_federativas`
// is empty and, if DGIS_CATALOGS_PATH exists, imports catalogs in a non-blocking goroutine.
func EnsureCatalogsLoadedAsync(ctx context.Context, basePath string) {
	if strings.TrimSpace(basePath) == "" {
		return
	}
	autoBootOnce.Do(func() {
		go func() {
			bgCtx := context.WithoutCancel(ctx)
			count := countQuery(bgCtx, `select count(*) from catalogos.entidades_federativas`)
			if count > 0 {
				return
			}
			slog.Info("DGIS auto-bootstrap: catalogos.entidades_federativas vacío, iniciando importación en segundo plano", "path", basePath)
			summaries, err := ImportDgisCatalogs(bgCtx, basePath, ImportOptions{ChunkSize: 500})
			if err != nil {
				slog.Warn("DGIS auto-bootstrap omitido", "error", err)
				return
			}
			slog.Info("DGIS auto-bootstrap completado", "catalogs", len(summaries))
		}()
	})
}
