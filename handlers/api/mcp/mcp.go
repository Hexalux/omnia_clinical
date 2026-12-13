package mcp

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"

	"go.laravel.com/web"

	"app/gcal"
	"app/legacy"
	"app/models"
	"app/security"
	"app/tenancy"
	"app/version"
)

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string    `json:"jsonrpc"`
	ID      any       `json:"id,omitempty"`
	Result  any       `json:"result,omitempty"`
	Error   *rpcError `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type toolCallParams struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

func Discovery(r *web.Request) *web.Response {
	return web.JSON(map[string]any{
		"name":             "omnia-clinical-agenda-mcp",
		"version":          version.Version,
		"protocolVersion":  "2025-03-26",
		"transport":        "streamable-http",
		"endpoint":         "/api/mcp",
		"authentication":   "Bearer token (Personal Access Token con RLS por clínica)",
		"tools_count":      5,
		"google_cal_ready": gcal.LoadConfig().Enabled,
	})
}

func Handle(r *web.Request) *web.Response {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return rpcErr(nil, -32700, "No se pudo leer el cuerpo JSON-RPC.")
	}
	var req rpcRequest
	if err := json.Unmarshal(body, &req); err != nil {
		return rpcErr(nil, -32700, "JSON-RPC malformado.")
	}
	if req.JSONRPC == "" {
		req.JSONRPC = "2.0"
	}

	switch req.Method {
	case "initialize":
		return rpcOK(req.ID, map[string]any{
			"protocolVersion": "2025-03-26",
			"capabilities": map[string]any{
				"tools": map[string]any{"listChanged": false},
			},
			"serverInfo": map[string]any{
				"name":    "omnia-clinical-agenda-mcp",
				"version": version.Version,
			},
		})
	case "notifications/initialized", "ping":
		return rpcOK(req.ID, map[string]any{})
	case "tools/list":
		return rpcOK(req.ID, map[string]any{"tools": toolDefinitions()})
	case "tools/call":
		var params toolCallParams
		if err := json.Unmarshal(req.Params, &params); err != nil || strings.TrimSpace(params.Name) == "" {
			return rpcErr(req.ID, -32602, "Parámetros de tools/call inválidos.")
		}
		return executeTool(r, req.ID, params)
	default:
		return rpcErr(req.ID, -32601, fmt.Sprintf("Método MCP no soportado: %s", req.Method))
	}
}

func executeTool(r *web.Request, id any, params toolCallParams) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return rpcErr(id, -32001, "Contexto de clínica no resuelto.")
	}
	user := models.CurrentUser(r)

	switch params.Name {
	case "agenda_list_appointments":
		if !hasAnyScope(r, "clinico:read", "agenda:read", "mcp:agenda") {
			return rpcErr(id, -32003, "El token no tiene permisos de lectura de agenda.")
		}
		var args struct {
			From          string `json:"from"`
			To            string `json:"to"`
			DoctorID      int64  `json:"doctor_id"`
			ConsultorioID int64  `json:"consultorio_id"`
		}
		_ = json.Unmarshal(params.Arguments, &args)
		from := time.Now().UTC().Truncate(24 * time.Hour)
		to := from.AddDate(0, 0, 14)
		if t, err := parseRFC3339OrDate(args.From); err == nil {
			from = t
		}
		if t, err := parseRFC3339OrDate(args.To); err == nil {
			to = t
		}
		citas, err := legacy.ListAgendaRange(r, tenant.ID, from, to, args.DoctorID, args.ConsultorioID)
		if err != nil {
			return toolError(id, err.Error())
		}
		busy, _ := gcal.ListBusySlots(r, tenant.ID, from, to, args.DoctorID)
		return toolJSON(id, map[string]any{
			"from":              from.Format(time.RFC3339),
			"to":                to.Format(time.RFC3339),
			"appointments":      citas,
			"google_busy_slots": busy,
		})

	case "agenda_check_availability":
		if !hasAnyScope(r, "clinico:read", "agenda:read", "mcp:agenda") {
			return rpcErr(id, -32003, "El token no tiene permisos de lectura de agenda.")
		}
		var args struct {
			StartsAt    string `json:"starts_at"`
			DurationMin int    `json:"duration_min"`
			DoctorID    int64  `json:"doctor_id"`
		}
		if err := json.Unmarshal(params.Arguments, &args); err != nil {
			return toolError(id, "Argumentos inválidos.")
		}
		startsAt, err := time.Parse(time.RFC3339, strings.TrimSpace(args.StartsAt))
		if err != nil {
			return toolError(id, "starts_at debe estar en formato RFC3339 (ej. 2026-12-15T10:00:00Z).")
		}
		if args.DurationMin < 10 || args.DurationMin > 240 {
			args.DurationMin = 30
		}
		endsAt := startsAt.UTC().Add(time.Duration(args.DurationMin) * time.Minute)
		doctorID := args.DoctorID
		if doctorID <= 0 {
			doctorID = user.ID
		}
		omniaBusy, err := legacy.HasAgendaOverlap(r, tenant.ID, doctorID, startsAt, endsAt, 0)
		if err != nil {
			return toolError(id, err.Error())
		}
		googleBusy, _ := gcal.HasExternalBusyOverlap(r, tenant.ID, doctorID, startsAt, endsAt)
		return toolJSON(id, map[string]any{
			"available":           !omniaBusy && !googleBusy,
			"omnia_conflict":      omniaBusy,
			"google_cal_conflict": googleBusy,
			"starts_at":           startsAt.UTC().Format(time.RFC3339),
			"ends_at":             endsAt.UTC().Format(time.RFC3339),
			"doctor_id":           doctorID,
		})

	case "agenda_create_appointment":
		if !hasAnyScope(r, "clinico:write", "agenda:write", "mcp:agenda") {
			return rpcErr(id, -32003, "El token no tiene permisos de escritura de agenda.")
		}
		var args struct {
			PatientName   string `json:"patient_name"`
			StartsAt      string `json:"starts_at"`
			DurationMin   int    `json:"duration_min"`
			Reason        string `json:"reason"`
			DoctorID      int64  `json:"doctor_id"`
			ConsultorioID *int64 `json:"consultorio_id"`
			Tipo          string `json:"tipo"`
		}
		if err := json.Unmarshal(params.Arguments, &args); err != nil {
			return toolError(id, "Argumentos inválidos.")
		}
		if strings.TrimSpace(args.PatientName) == "" {
			return toolError(id, "patient_name es obligatorio.")
		}
		startsAt, err := time.Parse(time.RFC3339, strings.TrimSpace(args.StartsAt))
		if err != nil {
			return toolError(id, "starts_at debe estar en formato RFC3339.")
		}
		if args.DurationMin < 10 || args.DurationMin > 240 {
			args.DurationMin = 30
		}
		endsAt := startsAt.UTC().Add(time.Duration(args.DurationMin) * time.Minute)
		doctorID := args.DoctorID
		if doctorID <= 0 {
			doctorID = user.ID
		}
		if busy, _ := legacy.HasAgendaOverlap(r, tenant.ID, doctorID, startsAt, endsAt, 0); busy {
			return toolError(id, "El horario ya tiene una cita programada en Omnia.")
		}
		if busy, _ := gcal.HasExternalBusyOverlap(r, tenant.ID, doctorID, startsAt, endsAt); busy {
			return toolError(id, "El horario está bloqueado en Google Calendar.")
		}

		cita, err := legacy.CreateAgendaCita(r, tenant.ID, user.ID, legacy.CreateCitaInput{
			ProfesionalID:   doctorID,
			ConsultorioID:   args.ConsultorioID,
			Tipo:            args.Tipo,
			IniciaEn:        startsAt.UTC().Format(time.RFC3339),
			TerminaEn:       endsAt.Format(time.RFC3339),
			Motivo:          args.Reason,
			ProspectoNombre: args.PatientName,
		})
		if err != nil {
			return toolError(id, err.Error())
		}
		if cfg := gcal.LoadConfig(); cfg.Enabled {
			_ = gcal.PushCita(r, gcal.NewClient(cfg), tenant.ID, doctorID, cita)
		}
		_ = security.RecordAudit(r, "mcp.appointment.created", "salud.agenda_citas", cita.ID, map[string]any{
			"prospecto_nombre": args.PatientName,
			"inicia_en":        cita.IniciaEn.Format(time.RFC3339),
		})
		return toolJSON(id, map[string]any{"appointment": cita})

	case "agenda_reschedule_appointment":
		if !hasAnyScope(r, "clinico:write", "agenda:write", "mcp:agenda") {
			return rpcErr(id, -32003, "El token no tiene permisos de escritura de agenda.")
		}
		var args struct {
			AppointmentID int64  `json:"appointment_id"`
			StartsAt      string `json:"starts_at"`
			DurationMin   int    `json:"duration_min"`
		}
		if err := json.Unmarshal(params.Arguments, &args); err != nil || args.AppointmentID <= 0 {
			return toolError(id, "appointment_id y starts_at son obligatorios.")
		}
		startsAt, err := time.Parse(time.RFC3339, strings.TrimSpace(args.StartsAt))
		if err != nil {
			return toolError(id, "starts_at debe estar en formato RFC3339.")
		}
		if args.DurationMin < 10 || args.DurationMin > 240 {
			args.DurationMin = 30
		}
		endsAt := startsAt.UTC().Add(time.Duration(args.DurationMin) * time.Minute)
		cita, err := legacy.RescheduleAgendaCita(r, tenant.ID, args.AppointmentID, startsAt, endsAt)
		if err != nil {
			return toolError(id, err.Error())
		}
		targetDoctor := user.ID
		if cita.ProfesionalID != nil && *cita.ProfesionalID > 0 {
			targetDoctor = *cita.ProfesionalID
		}
		if cfg := gcal.LoadConfig(); cfg.Enabled {
			_ = gcal.PushCita(r, gcal.NewClient(cfg), tenant.ID, targetDoctor, cita)
		}
		_ = security.RecordAudit(r, "mcp.appointment.rescheduled", "salud.agenda_citas", cita.ID, map[string]any{
			"inicia_en": cita.IniciaEn.Format(time.RFC3339),
		})
		return toolJSON(id, map[string]any{"appointment": cita})

	case "agenda_update_appointment_status":
		if !hasAnyScope(r, "clinico:write", "agenda:write", "mcp:agenda") {
			return rpcErr(id, -32003, "El token no tiene permisos de escritura de agenda.")
		}
		var args struct {
			AppointmentID int64  `json:"appointment_id"`
			Status        string `json:"status"`
		}
		if err := json.Unmarshal(params.Arguments, &args); err != nil || args.AppointmentID <= 0 {
			return toolError(id, "appointment_id y status son obligatorios.")
		}
		allowed := []string{"programada", "confirmada", "completada", "cancelada"}
		st := strings.ToLower(strings.TrimSpace(args.Status))
		if !slices.Contains(allowed, st) {
			return toolError(id, "status debe ser: programada, confirmada, completada o cancelada.")
		}
		cita, err := legacy.UpdateAgendaCitaStatus(r, tenant.ID, args.AppointmentID, st)
		if err != nil {
			return toolError(id, err.Error())
		}
		targetDoctor := user.ID
		if cita.ProfesionalID != nil && *cita.ProfesionalID > 0 {
			targetDoctor = *cita.ProfesionalID
		}
		if cfg := gcal.LoadConfig(); cfg.Enabled {
			_ = gcal.PushCita(r, gcal.NewClient(cfg), tenant.ID, targetDoctor, cita)
		}
		_ = security.RecordAudit(r, "mcp.appointment.status_updated", "salud.agenda_citas", cita.ID, map[string]any{
			"estado": st,
		})
		return toolJSON(id, map[string]any{"appointment": cita})

	default:
		return rpcErr(id, -32602, fmt.Sprintf("Herramienta MCP desconocida: %s", params.Name))
	}
}

func hasAnyScope(r *web.Request, allowed ...string) bool {
	tok, ok := security.TokenFromContext(r)
	if !ok {
		return false
	}
	for _, s := range tok.Scopes {
		if s == "*" || slices.Contains(allowed, s) {
			return true
		}
	}
	return false
}

func parseRFC3339OrDate(raw string) (time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, http.ErrAbortHandler
	}
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t.UTC(), nil
	}
	return time.Parse("2006-01-02", raw)
}

func rpcOK(id any, result any) *web.Response {
	return web.JSON(rpcResponse{JSONRPC: "2.0", ID: id, Result: result})
}

func rpcErr(id any, code int, msg string) *web.Response {
	return web.JSON(rpcResponse{
		JSONRPC: "2.0",
		ID:      id,
		Error:   &rpcError{Code: code, Message: msg},
	})
}

func toolJSON(id any, payload any) *web.Response {
	raw, _ := json.Marshal(payload)
	return rpcOK(id, map[string]any{
		"content": []map[string]any{{"type": "text", "text": string(raw)}},
		"isError": false,
	})
}

func toolError(id any, msg string) *web.Response {
	return rpcOK(id, map[string]any{
		"content": []map[string]any{{"type": "text", "text": msg}},
		"isError": true,
	})
}

func toolDefinitions() []map[string]any {
	return []map[string]any{
		{
			"name":        "agenda_list_appointments",
			"description": "Lista las citas clínicas de Omnia y los bloques ocupados sincronizados desde Google Calendar en un rango de fechas.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"from":           map[string]any{"type": "string", "description": "Fecha inicio ISO-8601 o YYYY-MM-DD"},
					"to":             map[string]any{"type": "string", "description": "Fecha fin ISO-8601 o YYYY-MM-DD"},
					"doctor_id":      map[string]any{"type": "integer", "description": "ID opcional del médico"},
					"consultorio_id": map[string]any{"type": "integer", "description": "ID opcional del consultorio"},
				},
			},
		},
		{
			"name":        "agenda_check_availability",
			"description": "Verifica disponibilidad real combinando la agenda de Omnia Clinical y los bloques ocupados de Google Calendar.",
			"inputSchema": map[string]any{
				"type":     "object",
				"required": []string{"starts_at"},
				"properties": map[string]any{
					"starts_at":    map[string]any{"type": "string", "description": "Fecha y hora en formato RFC3339"},
					"duration_min": map[string]any{"type": "integer", "default": 30},
					"doctor_id":    map[string]any{"type": "integer"},
				},
			},
		},
		{
			"name":        "agenda_create_appointment",
			"description": "Crea una cita clínica en Omnia Clinical (validando traslapes con Omnia y Google Calendar) y la sincroniza automáticamente a Google Calendar.",
			"inputSchema": map[string]any{
				"type":     "object",
				"required": []string{"patient_name", "starts_at"},
				"properties": map[string]any{
					"patient_name":   map[string]any{"type": "string"},
					"starts_at":      map[string]any{"type": "string", "description": "Fecha y hora RFC3339"},
					"duration_min":   map[string]any{"type": "integer", "default": 30},
					"reason":         map[string]any{"type": "string"},
					"doctor_id":      map[string]any{"type": "integer"},
					"consultorio_id": map[string]any{"type": "integer"},
					"tipo":           map[string]any{"type": "string", "default": "consulta"},
				},
			},
		},
		{
			"name":        "agenda_reschedule_appointment",
			"description": "Reprograma una cita existente y actualiza el evento correspondiente en Google Calendar.",
			"inputSchema": map[string]any{
				"type":     "object",
				"required": []string{"appointment_id", "starts_at"},
				"properties": map[string]any{
					"appointment_id": map[string]any{"type": "integer"},
					"starts_at":      map[string]any{"type": "string", "description": "Nueva fecha y hora RFC3339"},
					"duration_min":   map[string]any{"type": "integer", "default": 30},
				},
			},
		},
		{
			"name":        "agenda_update_appointment_status",
			"description": "Actualiza el estado de una cita (programada, confirmada, completada, cancelada) y sincroniza el cambio en Google Calendar.",
			"inputSchema": map[string]any{
				"type":     "object",
				"required": []string{"appointment_id", "status"},
				"properties": map[string]any{
					"appointment_id": map[string]any{"type": "integer"},
					"status":         map[string]any{"type": "string", "enum": []string{"programada", "confirmada", "completada", "cancelada"}},
				},
			},
		},
	}
}
