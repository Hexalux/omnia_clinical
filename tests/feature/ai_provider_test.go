package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/tests"
)

func TestAIMultiProviderSettingsAndValidation(t *testing.T) {
	if !actions.IsValidAIProviderModel("GEMINI", "gemini-3.8-flash") {
		t.Fatalf("expected gemini-3.8-flash to be valid")
	}
	if !actions.IsValidAIProviderModel("ANTHROPIC", "claude-sonnet-5-5") {
		t.Fatalf("expected claude-sonnet-5-5 to be valid")
	}
	if !actions.IsValidAIProviderModel("OPENAI", "gpt-6.1-sol") {
		t.Fatalf("expected gpt-6.1-sol to be valid")
	}
	if actions.IsValidAIProviderModel("GEMINI", "modelo-inexistente") {
		t.Fatalf("expected unknown model to be rejected")
	}

	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Clínica IA Test", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatalf("create tenant: %v", err)
	}
	hashed, _ := hash.Make(ctx, "Secret2026!")
	admin := models.User{TenantID: &tenant.ID, Name: "Admin IA", Email: "admin.ia@omnia.mx", Role: "tenant_admin", Password: hashed}
	if err := model.Create(ctx, &admin); err != nil {
		t.Fatalf("create admin: %v", err)
	}
	_ = model.Create(ctx, &models.TenantModule{TenantID: tenant.ID, ModuleKey: "integracion", Enabled: true})

	authed := client.ActingAs(&admin)
	res := authed.PostJSON("/configuracion/ia", map[string]any{
		"provider":      "ANTHROPIC",
		"model":         "claude-sonnet-5-5",
		"key_source":    "byok",
		"api_key":       "sk-ant-test-secret-12345",
		"system_prompt": "Horario lun-vie 9 a 18",
		"enabled":       true,
	})
	if res.Status != 302 && res.Status != 303 {
		t.Fatalf("expected redirect saving AI config, got %d body=%s", res.Status, res.Body)
	}

	// Verify API key is encrypted in DB (never plaintext)
	type keyRow struct {
		Enc *string `db:"api_key_enc"`
	}
	kr, err := db.SelectOne[keyRow](ctx, `select api_key_enc from public.tenant_ai_settings where tenant_id = ?`, tenant.ID)
	if err != nil || kr.Enc == nil || *kr.Enc == "sk-ant-test-secret-12345" {
		t.Fatalf("expected encrypted BYOK API key, got %+v err=%v", kr, err)
	}

	cfg, err := actions.GetTenantAISettings(ctx, tenant.ID)
	if err != nil || cfg == nil || cfg.Provider != "ANTHROPIC" || !cfg.HasAPIKey || !cfg.Enabled {
		t.Fatalf("unexpected AI settings: %+v err=%v", cfg, err)
	}
}
