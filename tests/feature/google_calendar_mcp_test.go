package feature_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
	"app/security"
	"app/tests"
)

func TestGoogleCalendarWebhookAndMCPAgendaFlow(t *testing.T) {
	t.Setenv("GOOGLE_WEBHOOK_TOKEN", "omnia-webhook-secret-2026")

	client := tests.New(t)
	ctx := client.Context()

	// 1. Webhook rejects missing/invalid token and accepts valid sync ping.
	client.PostJSON("/api/webhooks/google-calendar", map[string]any{}).AssertStatus(http.StatusUnauthorized)

	syncClient := client.WithHeader("X-Goog-Channel-Token", "omnia-webhook-secret-2026").
		WithHeader("X-Goog-Resource-State", "sync")
	syncClient.PostJSON("/api/webhooks/google-calendar", map[string]any{}).AssertOK()

	// 2. Setup tenant + doctor + Bearer token for MCP.
	tenant := models.Tenant{Name: "Clínica MCP", IsActive: true, Estado: "activo"}
	_ = model.Create(ctx, &tenant)

	hashed, _ := hash.Make(ctx, "Secret2026!")
	user := models.User{
		TenantID: &tenant.ID,
		Name:     "Dr. Carlos Méndez",
		Email:    "carlos@omnia.clinical",
		Role:     "medico",
		Password: hashed,
	}
	_ = model.Create(ctx, &user)

	grantFullAccess(ctx, tenant.ID, user.ID)
	seedLegacyTenantAndUser(t, ctx, tenant, user)

	plainTok, hashTok, err := security.GenerateBearerToken()
	if err != nil {
		t.Fatalf("GenerateBearerToken: %v", err)
	}
	pat := models.PersonalAccessToken{
		TenantID:   tenant.ID,
		UserID:     user.ID,
		Name:       "Agente IA Agenda",
		TokenHash:  hashTok,
		ScopesJSON: `["clinico:read","clinico:write","mcp:agenda"]`,
	}
	if err := model.Create(ctx, &pat); err != nil {
		t.Fatalf("create PAT: %v", err)
	}

	mcpClient := client.WithHeader("Authorization", "Bearer "+plainTok)

	// 3. MCP discovery + initialize + tools/list
	mcpClient.GetJSON("/api/mcp").AssertOK()

	initResp := mcpClient.PostJSON("/api/mcp", map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "initialize",
	}).AssertOK()
	initResp.AssertSee("omnia-clinical-agenda-mcp")

	listTools := mcpClient.PostJSON("/api/mcp", map[string]any{
		"jsonrpc": "2.0",
		"id":      2,
		"method":  "tools/list",
	}).AssertOK()
	listTools.AssertSee("agenda_create_appointment")
	listTools.AssertSee("agenda_check_availability")

	// 4. Seed a Google Calendar busy slot and confirm MCP availability detects it.
	busyStart := time.Date(2026, 12, 20, 15, 0, 0, 0, time.UTC)
	busyEnd := busyStart.Add(60 * time.Minute)
	_, err = db.Exec(ctx,
		`insert into google_calendar_busy_slots (tenant_id, user_id, google_event_id, summary, starts_at, ends_at, all_day, created_at, updated_at)
		 values (?, ?, 'gcal-busy-1', 'Ocupado (Google)', ?, ?, false, now(), now())`,
		tenant.ID, user.ID, busyStart, busyEnd,
	)
	if err != nil {
		t.Fatalf("seed busy slot: %v", err)
	}

	availBusy := mcpClient.PostJSON("/api/mcp", map[string]any{
		"jsonrpc": "2.0",
		"id":      3,
		"method":  "tools/call",
		"params": map[string]any{
			"name": "agenda_check_availability",
			"arguments": map[string]any{
				"starts_at":    busyStart.Format(time.RFC3339),
				"duration_min": 30,
				"doctor_id":    user.ID,
			},
		},
	}).AssertOK()
	availBusy.AssertSee(`"google_cal_conflict":true`)

	// 5. Create appointment in an open slot via MCP
	openStart := time.Date(2026, 12, 20, 17, 0, 0, 0, time.UTC)
	created := mcpClient.PostJSON("/api/mcp", map[string]any{
		"jsonrpc": "2.0",
		"id":      4,
		"method":  "tools/call",
		"params": map[string]any{
			"name": "agenda_create_appointment",
			"arguments": map[string]any{
				"patient_name": "Elena Vargas",
				"starts_at":    openStart.Format(time.RFC3339),
				"duration_min": 30,
				"reason":       "Seguimiento postoperatorio",
			},
		},
	}).AssertOK()
	created.AssertSee("Elena Vargas")

	var rpcOut struct {
		Result struct {
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(created.Body), &rpcOut); err != nil || len(rpcOut.Result.Content) == 0 {
		t.Fatalf("failed to parse MCP create response: %v body=%s", err, created.Body)
	}
	var payload struct {
		Appointment struct {
			ID int64 `json:"id"`
		} `json:"appointment"`
	}
	_ = json.Unmarshal([]byte(rpcOut.Result.Content[0].Text), &payload)
	if payload.Appointment.ID == 0 {
		t.Fatalf("expected created appointment ID, got body=%s", rpcOut.Result.Content[0].Text)
	}

	// 6. Confirm appointment via MCP
	mcpClient.PostJSON("/api/mcp", map[string]any{
		"jsonrpc": "2.0",
		"id":      5,
		"method":  "tools/call",
		"params": map[string]any{
			"name": "agenda_update_appointment_status",
			"arguments": map[string]any{
				"appointment_id": payload.Appointment.ID,
				"status":         "confirmada",
			},
		},
	}).AssertOK().AssertSee("confirmada")
}
