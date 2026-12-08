package feature_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
	"app/security"
	"app/tests"
)

func TestPhase2ApiTokensAttendanceWebhooksAndPrintAgents(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Clínica Edge", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatalf("create tenant: %v", err)
	}

	hashed, err := hash.Make(ctx, "Secret2026!")
	if err != nil {
		t.Fatalf("hash: %v", err)
	}

	user := models.User{
		TenantID: &tenant.ID,
		Name:     "Operador Checador",
		Email:    "edge@omnia.clinical",
		Role:     "operador",
		Password: hashed,
	}
	if err := model.Create(ctx, &user); err != nil {
		t.Fatalf("create user: %v", err)
	}

	if err := model.Create(ctx, &models.TenantModule{TenantID: tenant.ID, ModuleKey: "integracion", Enabled: true}); err != nil {
		t.Fatalf("create license: %v", err)
	}
	_ = model.Create(ctx, &models.UserPermission{UserID: user.ID, Permission: "asistencia.write"})

	// 1. Issue Bearer token via /api/v1/auth/tokens
	res := client.PostJSON("/api/v1/auth/tokens", map[string]any{
		"email":       "edge@omnia.clinical",
		"password":    "Secret2026!",
		"device_name": "uareu-recepcion-01",
		"scopes":      []string{"api:read", "asistencia:write"},
	}).AssertCreated()

	var tokResp struct {
		TokenType   string   `json:"token_type"`
		AccessToken string   `json:"access_token"`
		Scopes      []string `json:"scopes"`
	}
	if err := json.Unmarshal([]byte(res.Body), &tokResp); err != nil || tokResp.AccessToken == "" {
		t.Fatalf("invalid token response: %s (%v)", res.Body, err)
	}

	authed := client.WithToken(tokResp.AccessToken)

	// 2. GET /api/v1/meta with Bearer token
	authed.GetJSON("/api/v1/meta").AssertOK()

	// 3. Reloj Checador: single punch + idempotent retry + batch + heartbeat
	punchPayload := map[string]any{
		"empleado_id":  77,
		"canal":        "uareu4500",
		"tipo_evento":  "entrada",
		"operacion_id": "op-001",
		"ocurrido_en":  time.Now().UTC().Format(time.RFC3339),
	}
	p1 := authed.PostJSON("/api/v1/asistencia/marcajes", punchPayload).AssertCreated()
	p2 := authed.PostJSON("/api/v1/asistencia/marcajes", punchPayload).AssertCreated()
	var r1, r2 struct {
		MarcajeID int64  `json:"marcaje_id"`
		Hash      string `json:"hash"`
	}
	_ = json.Unmarshal([]byte(p1.Body), &r1)
	_ = json.Unmarshal([]byte(p2.Body), &r2)
	if r1.MarcajeID == 0 || r1.MarcajeID != r2.MarcajeID || r1.Hash != r2.Hash {
		t.Fatalf("expected idempotent punch response, got %+v vs %+v", r1, r2)
	}

	authed.PostJSON("/api/v1/asistencia/sincronizar-lote", map[string]any{
		"marcajes": []map[string]any{
			{
				"empleado_id":  77,
				"canal":        "android",
				"tipo_evento":  "salida",
				"operacion_id": "op-002",
				"ocurrido_en":  time.Now().UTC().Format(time.RFC3339),
			},
		},
	}).AssertOK()

	authed.PostJSON("/api/v1/asistencia/dispositivos/latido", map[string]any{
		"dispositivo_uuid": "dev-uareu-1",
		"nombre":           "Checador Recepción",
		"canal":            "uareu4500",
	}).AssertOK()

	// 4. WhatsApp Webhook verify (GET) & HMAC-signed POST
	waCreds, err := crypt.EncryptString(ctx, `{"verify_token":"verify-123","app_secret":"wa-secret-xyz"}`)
	if err != nil {
		t.Fatalf("encrypt wa creds: %v", err)
	}
	waConn := models.ClinicConnection{
		UUID:                 "11111111-1111-1111-1111-111111111111",
		TenantID:             tenant.ID,
		Provider:             "whatsapp",
		CredentialsEncrypted: waCreds,
		IsActive:             true,
	}
	if err := model.Create(ctx, &waConn); err != nil {
		t.Fatalf("create wa connection: %v", err)
	}

	client.Get("/api/clinic-webhooks/whatsapp/11111111-1111-1111-1111-111111111111?hub_mode=subscribe&hub_verify_token=verify-123&hub_challenge=CHALLENGE_OK").
		AssertOK().AssertSee("CHALLENGE_OK")

	waPayload := map[string]any{"entry": []map[string]string{{"id": "msg-1"}}}
	waBytes, _ := json.Marshal(waPayload)
	mac := hmac.New(sha256.New, []byte("wa-secret-xyz"))
	mac.Write(waBytes)
	waSig := "sha256=" + hex.EncodeToString(mac.Sum(nil))

	client.WithHeader("X-Hub-Signature-256", waSig).
		PostJSON("/api/clinic-webhooks/whatsapp/11111111-1111-1111-1111-111111111111", waPayload).
		AssertOK()

	// Bad signature rejected with 401.
	client.WithHeader("X-Hub-Signature-256", "sha256=invalid").
		PostJSON("/api/clinic-webhooks/whatsapp/11111111-1111-1111-1111-111111111111", waPayload).
		AssertStatus(http.StatusUnauthorized)

	// 5. Print Agent: heartbeat -> claim -> transition
	agentPlain, agentHash, err := security.GenerateBearerToken()
	if err != nil {
		t.Fatalf("agent token: %v", err)
	}
	agent := models.PrintAgent{
		UUID:      "22222222-2222-2222-2222-222222222222",
		TenantID:  tenant.ID,
		Name:      "Agente Impresión Farmacia",
		TokenHash: agentHash,
	}
	if err := model.Create(ctx, &agent); err != nil {
		t.Fatalf("create print agent: %v", err)
	}
	job := models.PrintJob{
		UUID:        "33333333-3333-3333-3333-333333333333",
		TenantID:    tenant.ID,
		State:       "pending",
		PayloadJSON: `{"document":"receta_001"}`,
	}
	if err := model.Create(ctx, &job); err != nil {
		t.Fatalf("create print job: %v", err)
	}

	agentClient := client.WithToken(agentPlain)
	agentClient.PostJSON("/api/print-agents/22222222-2222-2222-2222-222222222222/heartbeat", map[string]any{
		"printers": []string{"printer-1"},
	}).AssertOK()

	claimRes := agentClient.PostJSON("/api/print-agents/22222222-2222-2222-2222-222222222222/claim", map[string]any{}).AssertOK()
	var claimBody struct {
		Job struct {
			UUID  string `json:"uuid"`
			Lease string `json:"lease"`
		} `json:"job"`
	}
	if err := json.Unmarshal([]byte(claimRes.Body), &claimBody); err != nil || claimBody.Job.Lease == "" {
		t.Fatalf("expected claimed job with lease, got: %s", claimRes.Body)
	}

	agentClient.PostJSON("/api/print-agents/22222222-2222-2222-2222-222222222222/transition", map[string]any{
		"job_id": claimBody.Job.UUID,
		"lease":  claimBody.Job.Lease,
		"action": "completed",
	}).AssertOK()

	// 6. Revoke API token -> subsequent call returns 401
	authed.Delete("/api/v1/auth/tokens/current").AssertOK()
	authed.GetJSON("/api/v1/meta").AssertStatus(http.StatusUnauthorized)
}
