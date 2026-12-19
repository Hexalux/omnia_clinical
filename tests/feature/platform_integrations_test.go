package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/integrations"
	"app/models"
	"app/tests"
)

func TestPlatformIntegrationsEncryptionMaskingAndAuth(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	hashed, _ := hash.Make(ctx, "Secret2026!")
	superAdmin := models.User{Name: "Super Admin Int", Email: "sa.int@omnia.mx", Role: "superadmin", Password: hashed}
	if err := model.Create(ctx, &superAdmin); err != nil {
		t.Fatalf("create superadmin: %v", err)
	}
	tenant := models.Tenant{Name: "Clínica Normal", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatalf("create tenant: %v", err)
	}
	normalUser := models.User{TenantID: &tenant.ID, Name: "Admin Normal", Email: "normal.int@omnia.mx", Role: "tenant_admin", Password: hashed}
	if err := model.Create(ctx, &normalUser); err != nil {
		t.Fatalf("create normal user: %v", err)
	}

	// Non-superadmin must be forbidden (403)
	client.ActingAs(&normalUser).PostJSON("/admin/integraciones", map[string]any{
		"META_APP_ID": "999999",
	}).AssertForbidden()

	// Super-admin saves non-secret and secret values via JSON
	authed := client.ActingAs(&superAdmin)
	res := authed.PostJSON("/admin/integraciones", map[string]any{
		"META_APP_ID":               "1234567890",
		"META_APP_SECRET":           "super-secret-meta-value",
		"MERCADO_PAGO_ENVIRONMENT":  "production",
		"MERCADO_PAGO_ACCESS_TOKEN": "APP_USR-platform-secret",
		"PLATFORM_GEMINI_API_KEY":   "AIza-gemini-secret",
		"IGNORED_UNKNOWN_KEY":       "should-not-save",
	})
	if res.Status != 302 && res.Status != 303 {
		t.Fatalf("expected redirect saving integrations, got %d body=%s", res.Status, res.Body)
	}

	// Verify secret is NOT stored in plaintext in DB
	type encRow struct {
		ValueText *string `db:"value_text"`
		ValueEnc  *string `db:"value_enc"`
	}
	row, err := db.SelectOne[encRow](ctx,
		`select value_text, value_enc from public.platform_integration_settings where setting_key = 'META_APP_SECRET'`,
	)
	if err != nil {
		t.Fatalf("select META_APP_SECRET row: %v", err)
	}
	if row.ValueText != nil || row.ValueEnc == nil || strings.Contains(*row.ValueEnc, "super-secret-meta-value") {
		t.Fatalf("expected META_APP_SECRET to be encrypted in value_enc, got %+v", row)
	}

	// Masked view exposes '********' and copyable webhook URLs
	view := integrations.LoadPlatformIntegrationsView(ctx, "https://omniaclinical.hexalux.mx")
	if view.Values["META_APP_SECRET"] != integrations.PlatformSecretMask || !view.Configured["META_APP_SECRET"] {
		t.Fatalf("expected masked META_APP_SECRET, got %q", view.Values["META_APP_SECRET"])
	}
	if view.WhatsAppWebhookURL != "https://omniaclinical.hexalux.mx/api/webhooks/whatsapp" {
		t.Fatalf("unexpected WhatsApp webhook URL: %s", view.WhatsAppWebhookURL)
	}
	if view.MercadoPagoWebhookURL != "https://omniaclinical.hexalux.mx/api/webhooks/mercadopago" {
		t.Fatalf("unexpected Mercado Pago webhook URL: %s", view.MercadoPagoWebhookURL)
	}

	// Re-saving with '********' preserves the existing encrypted secret
	_, err = integrations.SavePlatformSettings(ctx, map[string]string{
		"META_APP_SECRET": integrations.PlatformSecretMask,
		"META_APP_ID":     "2222222222",
	}, superAdmin.ID)
	if err != nil {
		t.Fatalf("re-save with mask failed: %v", err)
	}
	if got := integrations.GetPlatformSetting(ctx, "META_APP_SECRET"); got != "super-secret-meta-value" {
		t.Fatalf("expected secret preserved when masked, got %q", got)
	}
	if got := integrations.GetPlatformSetting(ctx, "META_APP_ID"); got != "2222222222" {
		t.Fatalf("expected META_APP_ID updated to 2222222222, got %q", got)
	}
}
