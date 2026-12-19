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

func TestMercadoPagoSignatureTerminalsAndWebhook(t *testing.T) {
	secret := "mp-webhook-secret-2026"
	dataID := "1234567890"
	reqID := "req-abc-123"
	ts := "1700000000"
	manifest := "id:" + dataID + ";request-id:" + reqID + ";ts:" + ts + ";"
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(manifest))
	validHeader := "ts=" + ts + ",v1=" + hex.EncodeToString(mac.Sum(nil))

	if !actions.VerifyMercadoPagoSignature(dataID, reqID, validHeader, secret) {
		t.Fatalf("expected valid Mercado Pago HMAC signature to verify")
	}
	if actions.VerifyMercadoPagoSignature(dataID, reqID, "ts="+ts+",v1="+hex.EncodeToString(make([]byte, 32)), secret) {
		t.Fatalf("expected tampered Mercado Pago HMAC signature to fail")
	}
	if actions.VerifyMercadoPagoSignature("", reqID, validHeader, secret) {
		t.Fatalf("expected empty dataID to fail signature verification")
	}

	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Clínica MP Test", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatalf("create tenant: %v", err)
	}
	hashed, _ := hash.Make(ctx, "Secret2026!")
	admin := models.User{TenantID: &tenant.ID, Name: "Admin MP", Email: "admin.mp@omnia.mx", Role: "tenant_admin", Password: hashed}
	if err := model.Create(ctx, &admin); err != nil {
		t.Fatalf("create admin: %v", err)
	}
	_ = model.Create(ctx, &models.TenantModule{TenantID: tenant.ID, ModuleKey: "integracion", Enabled: true})

	// Configure platform webhook signing secret
	_, _ = integrations.SavePlatformSettings(ctx, map[string]string{
		"MERCADO_PAGO_WEBHOOK_SIGNING_SECRET": secret,
	}, admin.ID)

	// Store Point terminal via JSON
	authed := client.ActingAs(&admin)
	res := authed.PostJSON("/configuracion/mercadopago/terminales", map[string]any{
		"device_id":      "SBX0000001",
		"label":          "Caja Principal",
		"operating_mode": "PDV",
	})
	if res.Status != 302 && res.Status != 303 {
		t.Fatalf("expected redirect creating terminal, got %d body=%s", res.Status, res.Body)
	}
	terms, err := actions.ListTenantTerminals(ctx, tenant.ID)
	if err != nil || len(terms) != 1 || terms[0].DeviceID != "SBX0000001" {
		t.Fatalf("expected terminal SBX0000001, got %+v err=%v", terms, err)
	}

	// Webhook rejects invalid signature (401)
	body, _ := json.Marshal(map[string]any{"type": "payment", "data": map[string]string{"id": dataID}})
	client.WithHeader("X-Request-Id", reqID).WithHeader("X-Signature", "ts=1,v1=deadbeef").PostJSON("/api/webhooks/mercadopago", json.RawMessage(body)).AssertUnauthorized()

	// Webhook accepts valid HMAC signature (200)
	client.WithHeader("X-Request-Id", reqID).WithHeader("X-Signature", validHeader).PostJSON("/api/webhooks/mercadopago", json.RawMessage(body)).AssertOK()
}
