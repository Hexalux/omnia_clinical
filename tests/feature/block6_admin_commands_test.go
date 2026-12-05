package feature_test

import (
	"encoding/json"
	"testing"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/legacy"
	"app/models"
	"app/tests"
)

func TestBlock6SuperAdminRBACAndPlatformCommands(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Clínica Bloque 6", IsActive: true, Estado: "activo"}
	_ = model.Create(ctx, &tenant)
	hashed, _ := hash.Make(ctx, "Secret2026!")

	// 1. Regular clinic admin MUST receive 403 Forbidden on /api/v1/admin/*
	regular := models.User{TenantID: &tenant.ID, Name: "Admin Regular", Email: "regular6@omnia.clinical", Role: "admin", Password: hashed}
	_ = model.Create(ctx, &regular)
	regTokRes := client.PostJSON("/api/v1/auth/tokens", map[string]any{
		"email": "regular6@omnia.clinical", "password": "Secret2026!", "device_name": "b6-reg", "scopes": []string{"api:read"},
	}).AssertCreated()
	var regTok struct {
		AccessToken string `json:"access_token"`
	}
	_ = json.Unmarshal([]byte(regTokRes.Body), &regTok)
	client.WithToken(regTok.AccessToken).GetJSON("/api/v1/admin/overview").AssertForbidden()

	// 2. Super-Admin MUST receive 200 OK across all platform endpoints
	super := models.User{TenantID: &tenant.ID, Name: "Super Admin", Email: "super6@omnia.clinical", Role: "superadmin", Password: hashed}
	_ = model.Create(ctx, &super)
	supTokRes := client.PostJSON("/api/v1/auth/tokens", map[string]any{
		"email": "super6@omnia.clinical", "password": "Secret2026!", "device_name": "b6-sup", "scopes": []string{"api:read"},
	}).AssertCreated()
	var supTok struct {
		AccessToken string `json:"access_token"`
	}
	_ = json.Unmarshal([]byte(supTokRes.Body), &supTok)
	authed := client.WithToken(supTok.AccessToken)

	authed.GetJSON("/api/v1/admin/overview").AssertOK()
	authed.GetJSON("/api/v1/admin/tenants").AssertOK()
	authed.GetJSON("/api/v1/admin/planes").AssertOK()
	authed.GetJSON("/api/v1/admin/suscripciones").AssertOK()
	authed.GetJSON("/api/v1/admin/licencias").AssertOK()
	authed.GetJSON("/api/v1/admin/backups").AssertOK()

	// 3. Direct check of platform overview used by omnia:reconcile-licenses and omnia:backup-status
	ov, err := legacy.GetPlatformOverview(ctx)
	if err != nil {
		t.Fatalf("GetPlatformOverview failed: %v", err)
	}
	if ov.TenantsTotal < 0 || ov.PlanesActivos < 0 {
		t.Fatalf("unexpected overview counts: %+v", ov)
	}
}
