package actions

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/db"

	"app/legacy"
)

const MaxSyncBatchSize = 50

var syncUUIDPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

var allowedSyncEntities = map[string]bool{
	"nota_clinica":   true,
	"signos_vitales": true,
	"venta_pos":      true,
	"cita_estado":    true,
}

var allowedSyncActions = map[string]bool{
	"create": true,
	"update": true,
}

var allowedSyncCitaEstados = map[string]bool{
	"programada":   true,
	"confirmada":   true,
	"llego":        true,
	"en_consulta":  true,
	"fin_consulta": true,
	"completada":   true,
	"reprogramada": true,
	"no_asistio":   true,
	"cancelada":    true,
}

type SyncMutation struct {
	ClientMutationID string          `json:"client_mutation_id"`
	DeviceID         string          `json:"device_id"`
	SedeID           *int64          `json:"sede_id,omitempty"`
	EntityType       string          `json:"entity_type"`
	Action           string          `json:"action"`
	Payload          json.RawMessage `json:"payload"`
	CreatedAtClient  string          `json:"created_at_client"`
}

type SyncPushResult struct {
	ClientMutationID string `json:"client_mutation_id"`
	Status           string `json:"status"` // applied | duplicate | rejected
	ServerID         *int64 `json:"server_id,omitempty"`
	Error            string `json:"error,omitempty"`
}

type SyncDeltaItem struct {
	ID               int64           `json:"id" db:"id"`
	ClientMutationID string          `json:"client_mutation_id" db:"client_mutation_id"`
	DeviceID         string          `json:"device_id" db:"device_id"`
	EntityType       string          `json:"entity_type" db:"entity_type"`
	Action           string          `json:"action" db:"action"`
	PayloadJSON      json.RawMessage `json:"payload" db:"payload_json"`
	CreatedAtClient  time.Time       `json:"created_at_client" db:"created_at_client"`
	ReceivedAt       time.Time       `json:"received_at" db:"received_at"`
	Status           string          `json:"status" db:"status"`
}

type SyncStatusSummary struct {
	Applied   int `json:"applied" db:"applied"`
	Duplicate int `json:"duplicate" db:"duplicate"`
	Conflict  int `json:"conflict" db:"conflict"`
	Rejected  int `json:"rejected" db:"rejected"`
	LastID    int64 `json:"last_id" db:"last_id"`
}

func ValidateSyncMutation(m SyncMutation) error {
	id := strings.TrimSpace(m.ClientMutationID)
	if !syncUUIDPattern.MatchString(id) {
		return errors.New("client_mutation_id debe ser un UUID valido")
	}
	dev := strings.TrimSpace(m.DeviceID)
	if dev == "" || len(dev) > 120 {
		return errors.New("device_id requerido (max 120 caracteres)")
	}
	entity := strings.ToLower(strings.TrimSpace(m.EntityType))
	if !allowedSyncEntities[entity] {
		return errors.New("entity_type no permitido para sincronizacion offline")
	}
	act := strings.ToLower(strings.TrimSpace(m.Action))
	if !allowedSyncActions[act] {
		return errors.New("action debe ser create o update")
	}
	if len(m.Payload) == 0 || !json.Valid(m.Payload) {
		return errors.New("payload JSON invalido")
	}
	return nil
}

func parseClientTime(raw string) time.Time {
	s := strings.TrimSpace(raw)
	if s == "" {
		return time.Now().UTC()
	}
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t.UTC()
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t.UTC()
	}
	return time.Now().UTC()
}

// ApplySyncBatch ingests a batch of offline mutations idempotently under tenant RLS.
// Validation or domain failures mark only the offending mutation as rejected (dead-letter).
func ApplySyncBatch(ctx context.Context, tenantID, userID int64, mutations []SyncMutation) ([]SyncPushResult, error) {
	if len(mutations) > MaxSyncBatchSize {
		return nil, errors.New("el lote excede el maximo permitido de 50 mutaciones")
	}
	results := make([]SyncPushResult, 0, len(mutations))
	for _, m := range mutations {
		res := SyncPushResult{ClientMutationID: strings.TrimSpace(m.ClientMutationID)}
		if err := ValidateSyncMutation(m); err != nil {
			res.Status = "rejected"
			res.Error = err.Error()
			results = append(results, res)
			continue
		}

		entity := strings.ToLower(strings.TrimSpace(m.EntityType))
		act := strings.ToLower(strings.TrimSpace(m.Action))
		dev := strings.TrimSpace(m.DeviceID)
		mutID := strings.TrimSpace(m.ClientMutationID)
		clientTS := parseClientTime(m.CreatedAtClient)

		var insertedID int64
		var isDup bool
		txErr := legacy.WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
			type idRow struct {
				ID int64 `db:"id"`
			}
			rows, qerr := db.Select[idRow](txCtx,
				`insert into public.sync_outbox_log
				 (tenant_id, sede_id, device_id, user_id, client_mutation_id, entity_type, action, payload_json, created_at_client, status)
				 values (?, ?, ?, ?, ?::uuid, ?, ?, ?::jsonb, ?, 'applied')
				 on conflict (tenant_id, client_mutation_id) do nothing
				 returning id`,
				tenantID, m.SedeID, dev, userID, mutID, entity, act, string(m.Payload), clientTS,
			)
			if qerr != nil {
				return qerr
			}
			if len(rows) == 0 {
				isDup = true
				return nil
			}
			insertedID = rows[0].ID

			if entity == "cita_estado" {
				var p struct {
					CitaID     int64  `json:"cita_id"`
					Estado     string `json:"estado"`
					PagoEstado string `json:"pago_estado"`
				}
				if uerr := json.Unmarshal(m.Payload, &p); uerr != nil || p.CitaID <= 0 {
					return errors.New("cita_estado requiere cita_id valido")
				}
				st := strings.ToLower(strings.TrimSpace(p.Estado))
				if st != "" {
					if !allowedSyncCitaEstados[st] {
						return errors.New("estado de cita no valido")
					}
					if _, uerr := db.Exec(txCtx,
						`update salud.agenda_citas
						 set estado = ?,
						     llego_en = case when ? = 'llego' then coalesce(llego_en, ?) else llego_en end,
						     en_consulta_en = case when ? = 'en_consulta' then coalesce(en_consulta_en, ?) else en_consulta_en end,
						     fin_consulta_en = case when ? in ('fin_consulta','completada') then coalesce(fin_consulta_en, ?) else fin_consulta_en end,
						     updated_at = now()
						 where tenant_id = ? and id = ?`,
						st, st, clientTS, st, clientTS, st, clientTS, tenantID, p.CitaID,
					); uerr != nil {
						return uerr
					}
				}
				ps := strings.ToLower(strings.TrimSpace(p.PagoEstado))
				if ps == "pendiente" || ps == "pagado" || ps == "incluido_paquete" {
					if _, uerr := db.Exec(txCtx,
						`update salud.agenda_citas
						 set pago_estado = ?,
						     estado = case when ? in ('pagado','incluido_paquete') and estado in ('fin_consulta','en_consulta','llego','confirmada','programada') then 'completada' else estado end,
						     updated_at = now()
						 where tenant_id = ? and id = ?`,
						ps, ps, tenantID, p.CitaID,
					); uerr != nil {
						return uerr
					}
				}
			}
			return nil
		})
		if txErr != nil {
			res.Status = "rejected"
			res.Error = txErr.Error()
			results = append(results, res)
			continue
		}
		if isDup {
			res.Status = "duplicate"
			results = append(results, res)
			continue
		}
		idCopy := insertedID
		res.Status = "applied"
		res.ServerID = &idCopy
		results = append(results, res)
	}
	return results, nil
}

func ListSyncDeltas(ctx context.Context, tenantID, sinceID int64, limit int) ([]SyncDeltaItem, error) {
	if limit <= 0 {
		limit = 100
	}
	if limit > 200 {
		limit = 200
	}
	return legacy.SelectInTenant[SyncDeltaItem](ctx, tenantID,
		`select id, client_mutation_id::text as client_mutation_id, device_id, entity_type, action, payload_json, created_at_client, received_at, status
		 from public.sync_outbox_log
		 where tenant_id = ? and id > ?
		 order by id asc
		 limit ?`,
		tenantID, sinceID, limit,
	)
}

func GetSyncStatus(ctx context.Context, tenantID int64) (SyncStatusSummary, error) {
	var out SyncStatusSummary
	err := legacy.WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[SyncStatusSummary](txCtx,
			`select
				coalesce(sum(case when status = 'applied' then 1 else 0 end), 0)::int as applied,
				coalesce(sum(case when status = 'duplicate' then 1 else 0 end), 0)::int as duplicate,
				coalesce(sum(case when status = 'conflict' then 1 else 0 end), 0)::int as conflict,
				coalesce(sum(case when status = 'rejected' then 1 else 0 end), 0)::int as rejected,
				coalesce(max(id), 0)::bigint as last_id
			 from public.sync_outbox_log
			 where tenant_id = ?`,
			tenantID,
		)
		return qerr
	})
	return out, err
}
