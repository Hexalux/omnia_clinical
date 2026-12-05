package certification

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"go.laravel.com/db"
)

var (
	ErrEvaluationAlreadySigned = errors.New("la evaluación especializada ya fue firmada e inmovilizada")
	ErrEvaluationNotValidated  = errors.New("no es posible firmar una evaluación en borrador con errores de validación GIIS")
)

type SpecializedEvaluation struct {
	ID                int64           `json:"id" db:"id"`
	TenantID          int64           `json:"tenant_id" db:"tenant_id"`
	EncuentroID       *int64          `json:"encuentro_id" db:"encuentro_id"`
	PacienteID        int64           `json:"paciente_id" db:"paciente_id"`
	ProfesionalID     int64           `json:"profesional_id" db:"profesional_id"`
	SucursalID        *int64          `json:"sucursal_id" db:"sucursal_id"`
	GuiaTipo          string          `json:"guia_tipo" db:"guia_tipo"`
	GuiaVersion       string          `json:"guia_version" db:"guia_version"`
	CLUES             *string         `json:"clues" db:"clues"`
	Payload           json.RawMessage `json:"payload" db:"payload"`
	Validado          bool            `json:"validado" db:"validado"`
	ErroresValidacion *string         `json:"errores_validacion" db:"errores_validacion"`
	Estado            string          `json:"estado" db:"estado"`
	FirmadoEn         *time.Time      `json:"firmado_en" db:"firmado_en"`
	FirmaHash         *string         `json:"firma_hash" db:"firma_hash"`
	CreatedAt         time.Time       `json:"created_at" db:"created_at"`
}

type CreateEvaluationInput struct {
	PacienteID  int64          `json:"paciente_id"`
	EncuentroID *int64         `json:"encuentro_id"`
	SucursalID  *int64         `json:"sucursal_id"`
	GuiaTipo    string         `json:"guia_tipo"`
	GuiaVersion string         `json:"guia_version"`
	Payload     map[string]any `json:"payload"`
}

func ListEvaluations(ctx context.Context, tenantID int64, guiaTipo string, limit int) ([]SpecializedEvaluation, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if guiaTipo != "" {
		return db.Select[SpecializedEvaluation](ctx,
			`select id, tenant_id, encuentro_id, paciente_id, profesional_id, sucursal_id, guia_tipo, guia_version, clues, payload, validado, errores_validacion::text, estado, firmado_en, firma_hash, created_at
			 from salud.evaluaciones_especializadas
			 where tenant_id = ? and guia_tipo = ?
			 order by id desc limit ?`,
			tenantID, guiaTipo, limit,
		)
	}
	return db.Select[SpecializedEvaluation](ctx,
		`select id, tenant_id, encuentro_id, paciente_id, profesional_id, sucursal_id, guia_tipo, guia_version, clues, payload, validado, errores_validacion::text, estado, firmado_en, firma_hash, created_at
		 from salud.evaluaciones_especializadas
		 where tenant_id = ?
		 order by id desc limit ?`,
		tenantID, limit,
	)
}

func CreateEvaluation(ctx context.Context, tenantID, actorID int64, in CreateEvaluationInput) (SpecializedEvaluation, error) {
	validation := ValidateGIIS(ctx, in.GuiaTipo, in.Payload)

	var sucursalID *int64
	var clues *string
	type sucRow struct {
		ID    int64   `db:"id"`
		CLUES *string `db:"clues"`
	}
	if in.SucursalID != nil && *in.SucursalID > 0 {
		if s, err := db.SelectOne[sucRow](ctx, `select id, clues from public.sucursales where tenant_id = ? and id = ? limit 1`, tenantID, *in.SucursalID); err == nil {
			sucursalID = &s.ID
			clues = s.CLUES
		}
	}
	if sucursalID == nil {
		if s, err := db.SelectOne[sucRow](ctx, `select id, clues from public.sucursales where tenant_id = ? order by id asc limit 1`, tenantID); err == nil {
			sucursalID = &s.ID
			clues = s.CLUES
		}
	}

	version := in.GuiaVersion
	if version == "" {
		version = "2026.1"
	}
	payloadRaw, err := json.Marshal(in.Payload)
	if err != nil {
		return SpecializedEvaluation{}, err
	}

	var errsJSON any
	estado := "validado"
	if !validation.Valid {
		estado = "borrador"
		rawErrs, _ := json.Marshal(validation.Errors)
		errsJSON = string(rawErrs)
	}

	now := time.Now().UTC()
	return db.SelectOne[SpecializedEvaluation](ctx,
		`insert into salud.evaluaciones_especializadas
			(tenant_id, encuentro_id, paciente_id, profesional_id, sucursal_id, guia_tipo, guia_version, clues, payload, validado, errores_validacion, estado, created_at, updated_at)
		 values (?, ?, ?, ?, ?, ?, ?, ?, ?::jsonb, ?, ?::jsonb, ?, ?, ?)
		 returning id, tenant_id, encuentro_id, paciente_id, profesional_id, sucursal_id, guia_tipo, guia_version, clues, payload, validado, errores_validacion::text, estado, firmado_en, firma_hash, created_at`,
		tenantID, in.EncuentroID, in.PacienteID, actorID, sucursalID, in.GuiaTipo, version, clues, string(payloadRaw), validation.Valid, errsJSON, estado, now, now,
	)
}

func SignEvaluation(ctx context.Context, tenantID, actorID, evalID int64) (SpecializedEvaluation, error) {
	ev, err := db.SelectOne[SpecializedEvaluation](ctx,
		`select id, tenant_id, encuentro_id, paciente_id, profesional_id, sucursal_id, guia_tipo, guia_version, clues, payload, validado, errores_validacion::text, estado, firmado_en, firma_hash, created_at
		 from salud.evaluaciones_especializadas
		 where tenant_id = ? and id = ?`,
		tenantID, evalID,
	)
	if err != nil {
		return SpecializedEvaluation{}, err
	}
	if ev.Estado == "firmado" || ev.FirmadoEn != nil {
		return SpecializedEvaluation{}, ErrEvaluationAlreadySigned
	}
	if !ev.Validado {
		return SpecializedEvaluation{}, ErrEvaluationNotValidated
	}

	now := time.Now().UTC()
	canonical, err := json.Marshal(map[string]any{
		"tenant_id":      ev.TenantID,
		"evaluacion_id":  ev.ID,
		"paciente_id":    ev.PacienteID,
		"profesional_id": ev.ProfesionalID,
		"firmante_id":    actorID,
		"guia_tipo":      ev.GuiaTipo,
		"clues":          ev.CLUES,
		"payload":        ev.Payload,
		"firmado_en":     now.Format(time.RFC3339),
	})
	if err != nil {
		return SpecializedEvaluation{}, err
	}
	sum := sha256.Sum256(canonical)
	sig := hex.EncodeToString(sum[:])

	return db.SelectOne[SpecializedEvaluation](ctx,
		`update salud.evaluaciones_especializadas
		 set estado = 'firmado', firmado_en = ?, firma_hash = ?, updated_at = ?
		 where tenant_id = ? and id = ?
		 returning id, tenant_id, encuentro_id, paciente_id, profesional_id, sucursal_id, guia_tipo, guia_version, clues, payload, validado, errores_validacion::text, estado, firmado_en, firma_hash, created_at`,
		now, sig, now, tenantID, evalID,
	)
}
