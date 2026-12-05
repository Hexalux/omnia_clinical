package attendance

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/tenancy"
)

var allowedChannels = []string{"uareu4500", "kiosco_pin", "web", "android"}
var allowedEvents = []string{
	"entrada", "inicio_comida_libre", "fin_comida_libre", "comida_guardia",
	"comida_interrumpida", "inicio_extra", "fin_extra", "salida",
}

type PunchInput struct {
	EmpleadoID         int64          `json:"empleado_id"`
	Canal              string         `json:"canal"`
	TipoEvento         string         `json:"tipo_evento"`
	OperacionID        string         `json:"operacion_id"`
	OcurridoEn         string         `json:"ocurrido_en"`
	DispositivoUUID    *string        `json:"dispositivo_uuid"`
	EvidenciaMetadatos map[string]any `json:"evidencia_metadatos"`
}

func (f *PunchInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.EmpleadoID, rule.Required, rule.Min(1)),
		rule.Field(&f.Canal, rule.Required),
		rule.Field(&f.TipoEvento, rule.Required),
		rule.Field(&f.OperacionID, rule.Required, rule.Max(36)),
		rule.Field(&f.OcurridoEn, rule.Required),
	)
}

type BatchInput struct {
	Marcajes []PunchInput `json:"marcajes"`
}

func (f *BatchInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Marcajes, rule.Required, rule.Min(1), rule.Max(200)),
	)
}

type HeartbeatInput struct {
	DispositivoUUID string  `json:"dispositivo_uuid"`
	Nombre          string  `json:"nombre"`
	Canal           string  `json:"canal"`
	FirmwareVersion *string `json:"firmware_version"`
}

func (f *HeartbeatInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.DispositivoUUID, rule.Required, rule.Max(36)),
		rule.Field(&f.Nombre, rule.Required, rule.Max(120)),
		rule.Field(&f.Canal, rule.Required),
	)
}

func recordPunch(r *web.Request, tenantID int64, in PunchInput) (models.AttendancePunch, error) {
	if !slices.Contains(allowedChannels, in.Canal) {
		return models.AttendancePunch{}, fmt.Errorf("canal no soportado: %s", in.Canal)
	}
	if !slices.Contains(allowedEvents, in.TipoEvento) {
		return models.AttendancePunch{}, fmt.Errorf("tipo_evento no soportado: %s", in.TipoEvento)
	}

	occurredAt, err := time.Parse(time.RFC3339, in.OcurridoEn)
	if err != nil {
		return models.AttendancePunch{}, fmt.Errorf("ocurrido_en debe ser RFC3339 válido")
	}

	// Idempotent lookup by (tenant_id, operation_id) for offline terminals.
	existing, err := model.Query[models.AttendancePunch]().
		WhereEq("tenant_id", tenantID).
		WhereEq("operation_id", in.OperacionID).
		First(r)
	if err == nil {
		return existing, nil
	}
	if !db.IsNotFound(err) {
		return models.AttendancePunch{}, err
	}

	var metaPtr *string
	if len(in.EvidenciaMetadatos) > 0 {
		if raw, err := json.Marshal(in.EvidenciaMetadatos); err == nil {
			s := string(raw)
			metaPtr = &s
		}
	}

	hashInput := fmt.Sprintf("%d|%d|%s|%s|%s|%s", tenantID, in.EmpleadoID, in.Canal, in.TipoEvento, in.OperacionID, occurredAt.UTC().Format(time.RFC3339Nano))
	sum := sha256.Sum256([]byte(hashInput))

	punch := models.AttendancePunch{
		TenantID:     tenantID,
		EmployeeID:   in.EmpleadoID,
		Channel:      in.Canal,
		EventType:    in.TipoEvento,
		OperationID:  in.OperacionID,
		OccurredAt:   occurredAt.UTC(),
		DeviceUUID:   in.DispositivoUUID,
		PunchHash:    hex.EncodeToString(sum[:]),
		MetadataJSON: metaPtr,
	}
	if err := model.Create(r, &punch); err != nil {
		return models.AttendancePunch{}, err
	}

	return punch, nil
}

func StorePunch(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.JSON(map[string]string{"error": "Tenant no identificado en la petición."}).WithStatus(http.StatusUnauthorized)
	}

	form, err := r.Validate[PunchInput]()
	if err != nil {
		return web.Fail(err)
	}

	punch, err := recordPunch(r, tenant.ID, form)
	if err != nil {
		return web.JSON(map[string]any{"success": false, "error": err.Error()}).WithStatus(http.StatusUnprocessableEntity)
	}

	return web.JSON(map[string]any{
		"success":      true,
		"marcaje_id":   punch.ID,
		"operacion_id": punch.OperationID,
		"ocurrido_en":  punch.OccurredAt.Format(time.RFC3339),
		"hash":         punch.PunchHash,
	}).WithStatus(http.StatusCreated)
}

func SyncBatch(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.JSON(map[string]string{"error": "Tenant no identificado."}).WithStatus(http.StatusUnauthorized)
	}

	form, err := r.Validate[BatchInput]()
	if err != nil {
		return web.Fail(err)
	}

	results := make([]map[string]any, 0, len(form.Marcajes))
	processed := 0
	failed := 0

	for _, item := range form.Marcajes {
		punch, err := recordPunch(r, tenant.ID, item)
		if err != nil {
			failed++
			results = append(results, map[string]any{
				"operacion_id": item.OperacionID,
				"success":      false,
				"error":        err.Error(),
			})
			continue
		}
		processed++
		results = append(results, map[string]any{
			"operacion_id": punch.OperationID,
			"success":      true,
			"marcaje_id":   punch.ID,
			"hash":         punch.PunchHash,
		})
	}

	return web.JSON(map[string]any{
		"total_recibidos": len(form.Marcajes),
		"procesados":      processed,
		"errores":         failed,
		"detalle":         results,
	})
}

func Heartbeat(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.JSON(map[string]string{"error": "Tenant no identificado."}).WithStatus(http.StatusUnauthorized)
	}

	form, err := r.Validate[HeartbeatInput]()
	if err != nil {
		return web.Fail(err)
	}
	if !slices.Contains(allowedChannels, form.Canal) {
		return web.JSON(map[string]string{"error": "Canal inválido."}).WithStatus(http.StatusUnprocessableEntity)
	}

	now := time.Now().UTC()
	dev, err := model.Query[models.AttendanceDevice]().
		WhereEq("tenant_id", tenant.ID).
		WhereEq("uuid", form.DispositivoUUID).
		First(r)
	if err != nil {
		if !db.IsNotFound(err) {
			return web.Fail(err)
		}
		dev = models.AttendanceDevice{
			TenantID:        tenant.ID,
			UUID:            form.DispositivoUUID,
			Name:            form.Nombre,
			Channel:         form.Canal,
			FirmwareVersion: form.FirmwareVersion,
			LastSeenAt:      &now,
		}
		if err := model.Create(r, &dev); err != nil {
			return web.Fail(err)
		}
	} else {
		if err := model.Update(r, &dev, db.Values{
			"name":             form.Nombre,
			"firmware_version": form.FirmwareVersion,
			"last_seen_at":     now,
		}); err != nil {
			return web.Fail(err)
		}
	}

	return web.JSON(map[string]any{
		"accepted":     true,
		"last_seen_at": now.Format(time.RFC3339),
	})
}
