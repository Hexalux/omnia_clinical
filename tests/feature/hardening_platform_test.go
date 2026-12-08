package feature_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/jobs"
	"app/legacy"
	"app/models"
	"app/tenancy"
	"app/tests"
)

func TestHardeningStrictRLSAppRoleCatalogCacheObservabilityAndJobs(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	// 1. Healthz + X-Request-Id
	hRes := client.GetJSON("/api/healthz").AssertOK()
	if hRes.Header.Get("X-Request-Id") == "" {
		t.Fatalf("expected X-Request-Id header on /api/healthz")
	}

	// 2. Readyz confirms omnia_app RLS role is active
	rRes := client.GetJSON("/api/readyz").AssertOK()
	if !strings.Contains(rRes.Body, `"omnia_app"`) {
		t.Fatalf("expected readyz to report omnia_app RLS role, got: %s", rRes.Body)
	}

	// 3. Direct strict RLS transaction verification on omnia_medical
	if err := legacy.WithTenantTx(ctx, 0, func(context.Context) error { return nil }); err != tenancy.ErrInvalidTenant {
		t.Fatalf("expected ErrInvalidTenant for tenantID=0, got %v", err)
	}
	err := legacy.WithTenantTx(ctx, 42, func(txCtx context.Context) error {
		type checkRow struct {
			Role   string `db:"role"`
			Tenant string `db:"tenant"`
			Bypass string `db:"bypass"`
		}
		row, err := db.SelectOne[checkRow](txCtx,
			`select current_user::text as role, current_setting('app.current_tenant_id', true) as tenant, current_setting('app.tenant_bypass', true) as bypass`,
		)
		if err != nil {
			return err
		}
		if row.Role != "omnia_app" || row.Tenant != "42" || row.Bypass != "off" {
			t.Fatalf("unexpected RLS session state: %+v", row)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("WithTenantTx failed: %v", err)
	}

	// 4. Catalog LRU cache HIT/MISS verification
	tenant := models.Tenant{Name: "Clínica Hardening", IsActive: true, Estado: "activo"}
	_ = model.Create(ctx, &tenant)
	hashed, _ := hash.Make(ctx, "Secret2026!")
	user := models.User{TenantID: &tenant.ID, Name: "Admin H", Email: "h@omnia.clinical", Role: "admin", Password: hashed}
	_ = model.Create(ctx, &user)

	tokRes := client.PostJSON("/api/v1/auth/tokens", map[string]any{
		"email": "h@omnia.clinical", "password": "Secret2026!", "device_name": "hardening", "scopes": []string{"catalogos:read"},
	}).AssertCreated()
	var tok struct {
		AccessToken string `json:"access_token"`
	}
	_ = json.Unmarshal([]byte(tokRes.Body), &tok)
	authed := client.WithToken(tok.AccessToken)

	first := authed.GetJSON("/api/v1/catalogos/dgis/entidades?q=JALISCO").AssertOK()
	if first.Header.Get("X-Cache") != "MISS" {
		t.Fatalf("expected first catalog call to be X-Cache: MISS, got %q", first.Header.Get("X-Cache"))
	}
	second := authed.GetJSON("/api/v1/catalogos/dgis/entidades?q=JALISCO").AssertOK()
	if second.Header.Get("X-Cache") != "HIT" {
		t.Fatalf("expected second catalog call to be X-Cache: HIT, got %q", second.Header.Get("X-Cache"))
	}

	// 5. Prometheus metrics endpoint
	mRes := client.Get("/api/metrics").AssertOK()
	for _, metric := range []string{
		"omnia_http_requests_total",
		"omnia_catalog_cache_hits_total",
		"omnia_go_goroutines",
		"omnia_go_heap_alloc_bytes",
	} {
		if !strings.Contains(mRes.Body, metric) {
			t.Fatalf("missing Prometheus metric %s", metric)
		}
	}

	// 6. Direct job execution checks
	if err := (jobs.DispatchClinicMessage{TenantID: tenant.ID, Channel: "whatsapp", Recipient: "+523300000000", Body: "Recordatorio", DryRun: true}).Handle(ctx); err != nil {
		t.Fatalf("DispatchClinicMessage dry-run failed: %v", err)
	}
	if err := (jobs.RunPlatformBackup{Trigger: "test", Execute: false}).Handle(ctx); err != nil {
		t.Fatalf("RunPlatformBackup dry-run failed: %v", err)
	}
}
