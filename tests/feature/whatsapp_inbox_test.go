package feature_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"testing"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/actions"
	"app/integrations"
	"app/models"
	"app/tests"
)

func signMetaBody(secret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func TestWhatsAppEmbeddedSignupWebhookRoutingAndInbox(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	tenantA := models.Tenant{Name: "Clínica WA A", IsActive: true, Estado: "activo"}
	tenantB := models.Tenant{Name: "Clínica WA B", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenantA); err != nil {
		t.Fatalf("create tenantA: %v", err)
	}
	if err := model.Create(ctx, &tenantB); err != nil {
		t.Fatalf("create tenantB: %v", err)
	}
	hashed, _ := hash.Make(ctx, "Secret2026!")
	adminA := models.User{TenantID: &tenantA.ID, Name: "Admin WA", Email: "admin.wa@omnia.mx", Role: "tenant_admin", Password: hashed}
	if err := model.Create(ctx, &adminA); err != nil {
		t.Fatalf("create adminA: %v", err)
	}
	// Enable 'integracion' module for tenantA
	_ = model.Create(ctx, &models.TenantModule{TenantID: tenantA.ID, ModuleKey: "integracion", Enabled: true})

	// 1. Save global Meta settings in DB (Super-Admin encrypted store)
	if _, err := integrations.SavePlatformSettings(ctx, map[string]string{
		"META_APP_ID":       "987654321",
		"META_CONFIG_ID":    "123456789",
		"META_VERIFY_TOKEN": "omnia-verify-2026",
		"META_APP_SECRET":   "omnia-app-secret-2026",
	}, adminA.ID); err != nil {
		t.Fatalf("save platform settings: %v", err)
	}

	// 2. Global webhook verify reads META_VERIFY_TOKEN from DB
	vRes := client.Get("/api/webhooks/whatsapp?hub.mode=subscribe&hub.verify_token=omnia-verify-2026&hub.challenge=ch-ok")
	if vRes.Status != 200 || vRes.Body != "ch-ok" {
		t.Fatalf("expected challenge 'ch-ok', got status=%d body=%q", vRes.Status, vRes.Body)
	}
	client.Get("/api/webhooks/whatsapp?hub.mode=subscribe&hub.verify_token=wrong&hub.challenge=ch-bad").AssertForbidden()

	// 3. Tenant connects WhatsApp Business via Embedded Signup v4+ fields
	authed := client.ActingAs(&adminA)
	saveRes := authed.PostJSON("/configuracion/whatsapp", map[string]any{
		"waba_id":              "555000111",
		"phone_number_id":      "777888999",
		"display_phone_number": "5215512345678",
		"display_name":         "Clínica WA A",
		"connection_mode":      "coexistence",
		"automation_mode":      "asistido",
	})
	if saveRes.Status != 302 && saveRes.Status != 303 {
		t.Fatalf("expected redirect saving WhatsApp connection, got %d body=%s", saveRes.Status, saveRes.Body)
	}

	// 4. Reject invalid 4-digit PIN
	if err := actions.RegisterWhatsAppNumberWithPIN(ctx, tenantA.ID, "1234"); err == nil {
		t.Fatalf("expected invalid 4-digit PIN to fail")
	}

	// 5. Inbound Meta webhook routed strictly by phone_number_id to tenantA
	payload, _ := json.Marshal(map[string]any{
		"object": "whatsapp_business_account",
		"entry": []map[string]any{
			{
				"id": "555000111",
				"changes": []map[string]any{
					{
						"field": "messages",
						"value": map[string]any{
							"metadata": map[string]string{"phone_number_id": "777888999"},
							"contacts": []map[string]any{
								{"wa_id": "5219991112233", "profile": map[string]string{"name": "Laura Pérez"}},
							},
							"messages": []map[string]any{
								{"id": "wamid.test.001", "from": "5219991112233", "type": "text", "text": map[string]string{"body": "Hola, quiero agendar cita"}},
							},
						},
					},
				},
			},
		},
	})

	// Bad signature rejected (401)
	client.WithHeader("X-Hub-Signature-256", "sha256=bad").PostJSON("/api/webhooks/whatsapp", json.RawMessage(payload)).AssertUnauthorized()

	// Valid HMAC signature accepted and stored under tenantA only
	client.WithHeader("X-Hub-Signature-256", signMetaBody("omnia-app-secret-2026", payload)).PostJSON("/api/webhooks/whatsapp", json.RawMessage(payload)).AssertOK()

	convsA, err := actions.ListWhatsAppConversations(ctx, tenantA.ID, 20)
	if err != nil || len(convsA) != 1 || convsA[0].ContactPhone != "5219991112233" {
		t.Fatalf("expected 1 conversation for tenantA, got %+v err=%v", convsA, err)
	}
	convsB, err := actions.ListWhatsAppConversations(ctx, tenantB.ID, 20)
	if err != nil || len(convsB) != 0 {
		t.Fatalf("expected strict tenant isolation (0 conversations for tenantB), got %+v err=%v", convsB, err)
	}
}
