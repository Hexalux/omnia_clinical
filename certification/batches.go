package certification

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"go.laravel.com/db"
)

type DgisBatchRecord struct {
	ID             int64      `json:"id" db:"id"`
	TenantID       int64      `json:"tenant_id" db:"tenant_id"`
	SucursalID     *int64     `json:"sucursal_id" db:"sucursal_id"`
	GeneradoPor    int64      `json:"generado_por" db:"generado_por"`
	Folio          string     `json:"folio" db:"folio"`
	GuiaTipo       string     `json:"guia_tipo" db:"guia_tipo"`
	Formato        string     `json:"formato" db:"formato"`
	PeriodoInicio  string     `json:"periodo_inicio" db:"periodo_inicio"`
	PeriodoFin     string     `json:"periodo_fin" db:"periodo_fin"`
	TotalRegistros int        `json:"total_registros" db:"total_registros"`
	ArchivoNombre  string     `json:"archivo_nombre" db:"archivo_nombre"`
	ArchivoSHA256  string     `json:"archivo_sha256" db:"archivo_sha256"`
	Contenido      string     `json:"contenido,omitempty" db:"contenido"`
	Estado         string     `json:"estado" db:"estado"`
	DescargadoEn   *time.Time `json:"descargado_en" db:"descargado_en"`
	CreatedAt      time.Time  `json:"created_at" db:"created_at"`
}

func GenerateAndPersistBatch(
	ctx context.Context,
	tenantID, actorID int64,
	guiaTipo, formato, periodoInicio, periodoFin string,
	sucursalID *int64,
) (DgisBatchRecord, error) {
	start, err := time.Parse("2006-01-02", periodoInicio)
	if err != nil {
		return DgisBatchRecord{}, fmt.Errorf("periodo_inicio inválido (usa YYYY-MM-DD)")
	}
	end, err := time.Parse("2006-01-02", periodoFin)
	if err != nil {
		return DgisBatchRecord{}, fmt.Errorf("periodo_fin inválido (usa YYYY-MM-DD)")
	}
	end = end.Add(24*time.Hour - time.Nanosecond)

	var evals []SpecializedEvaluation
	if sucursalID != nil && *sucursalID > 0 {
		evals, err = db.Select[SpecializedEvaluation](ctx,
			`select id, tenant_id, encuentro_id, paciente_id, profesional_id, sucursal_id, guia_tipo, guia_version, clues, payload, validado, errores_validacion::text, estado, firmado_en, firma_hash, created_at
			 from salud.evaluaciones_especializadas
			 where tenant_id = ? and guia_tipo = ? and validado = true and estado in ('validado','firmado','exportado') and sucursal_id = ? and created_at between ? and ?
			 order by id asc`,
			tenantID, guiaTipo, *sucursalID, start.UTC(), end.UTC(),
		)
	} else {
		evals, err = db.Select[SpecializedEvaluation](ctx,
			`select id, tenant_id, encuentro_id, paciente_id, profesional_id, sucursal_id, guia_tipo, guia_version, clues, payload, validado, errores_validacion::text, estado, firmado_en, firma_hash, created_at
			 from salud.evaluaciones_especializadas
			 where tenant_id = ? and guia_tipo = ? and validado = true and estado in ('validado','firmado','exportado') and created_at between ? and ?
			 order by id asc`,
			tenantID, guiaTipo, start.UTC(), end.UTC(),
		)
	}
	if err != nil {
		return DgisBatchRecord{}, err
	}
	if len(evals) == 0 {
		return DgisBatchRecord{}, fmt.Errorf("no existen evaluaciones validadas o firmadas en el periodo seleccionado")
	}

	records := make([]DgisRecord, 0, len(evals))
	evalIDs := make([]int64, 0, len(evals))
	for _, ev := range evals {
		var p map[string]any
		_ = json.Unmarshal(ev.Payload, &p)
		cie10, _ := p["diagnostico_principal_cie10"].(string)
		clues := ""
		if ev.CLUES != nil {
			clues = *ev.CLUES
		}
		records = append(records, DgisRecord{
			EvaluationID: ev.ID,
			PatientID:    ev.PacienteID,
			CLUES:        clues,
			CIE10:        cie10,
			OccurredAt:   ev.CreatedAt.UTC().Format("2006-01-02"),
			Payload:      p,
		})
		evalIDs = append(evalIDs, ev.ID)
	}

	rendered, err := RenderDgisBatch(guiaTipo, formato, records)
	if err != nil {
		return DgisBatchRecord{}, err
	}

	now := time.Now().UTC()
	var saved DgisBatchRecord
	err = db.Transaction(ctx, func(txCtx context.Context) error {
		var txErr error
		saved, txErr = db.SelectOne[DgisBatchRecord](txCtx,
			`insert into salud.dgis_lotes_exportacion
				(tenant_id, sucursal_id, generado_por, folio, guia_tipo, formato, periodo_inicio, periodo_fin, total_registros, archivo_nombre, archivo_sha256, contenido, estado, created_at, updated_at)
			 values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'generado', ?, ?)
			 returning id, tenant_id, sucursal_id, generado_por, folio, guia_tipo, formato, periodo_inicio::text, periodo_fin::text, total_registros, archivo_nombre, archivo_sha256, contenido, estado, descargado_en, created_at`,
			tenantID, sucursalID, actorID, rendered.Folio, guiaTipo, formato, periodoInicio, periodoFin, rendered.Count, rendered.FileName, rendered.SHA256, rendered.Content, now, now,
		)
		if txErr != nil {
			return txErr
		}

		for _, id := range evalIDs {
			if _, txErr = db.Exec(txCtx, `update salud.evaluaciones_especializadas set estado = 'exportado', updated_at = ? where tenant_id = ? and id = ?`, now, tenantID, id); txErr != nil {
				return txErr
			}
		}
		return nil
	})
	return saved, err
}

func ListBatches(ctx context.Context, tenantID int64, limit int) ([]DgisBatchRecord, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	return db.Select[DgisBatchRecord](ctx,
		`select id, tenant_id, sucursal_id, generado_por, folio, guia_tipo, formato, periodo_inicio::text, periodo_fin::text, total_registros, archivo_nombre, archivo_sha256, '' as contenido, estado, descargado_en, created_at
		 from salud.dgis_lotes_exportacion
		 where tenant_id = ?
		 order by id desc limit ?`,
		tenantID, limit,
	)
}

func DownloadBatch(ctx context.Context, tenantID, batchID int64) (DgisBatchRecord, error) {
	now := time.Now().UTC()
	return db.SelectOne[DgisBatchRecord](ctx,
		`update salud.dgis_lotes_exportacion
		 set descargado_en = coalesce(descargado_en, ?), updated_at = ?
		 where tenant_id = ? and id = ?
		 returning id, tenant_id, sucursal_id, generado_por, folio, guia_tipo, formato, periodo_inicio::text, periodo_fin::text, total_registros, archivo_nombre, archivo_sha256, contenido, estado, descargado_en, created_at`,
		now, now, tenantID, batchID,
	)
}
