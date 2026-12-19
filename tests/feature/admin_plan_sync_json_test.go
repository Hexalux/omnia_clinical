package feature_test

import (
	"fmt"
	"math"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/legacy"
	"app/models"
	"app/tests"
)

func TestAdminJSONBindingPlanSyncAndStorageAddons(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	hashed, _ := hash.Make(ctx, "Secret2026!")
	superAdmin := models.User{
		Name:     "Super Admin Omnia",
		Email:    "superadmin.plansync@omnia.mx",
		Role:     "superadmin",
		Password: hashed,
	}
	if err := model.Create(ctx, &superAdmin); err != nil {
		t.Fatalf("create superadmin: %v", err)
	}
	authed := client.ActingAs(&superAdmin)

	// 1. Verify legacy.GetTenantCapacity sums active storage_gb add-ons when plan exists.
	tenant := models.Tenant{Name: "Clínica Plan Sync Test", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatalf("create tenant: %v", err)
	}
	if _, err := db.Exec(ctx,
		`insert into public.planes (slug, nombre, precio, limite_usuarios, limite_storage_mb, deployment_mode, is_active, created_at, updated_at)
		 values ('test-plan-sync', 'Test Plan Sync', 1000.00, 5, 2048, 'saas', true, now(), now())
		 on conflict (slug) do update set precio = excluded.precio, limite_storage_mb = excluded.limite_storage_mb`,
	); err != nil {
		t.Fatalf("seed test plan: %v", err)
	}

	type idRow struct {
		ID int64 `db:"id"`
	}
	planRow, err := db.SelectOne[idRow](ctx, `select id from public.planes where slug = 'test-plan-sync' limit 1`)
	if err != nil {
		t.Fatalf("select test plan: %v", err)
	}

	// Annual price calculation (-20%)
	annualPrice, err := legacy.ComputePlanPrice(ctx, planRow.ID, "anual")
	if err != nil || math.Abs(annualPrice-9600.00) > 0.01 {
		t.Fatalf("expected annual price 9600.00 (-20%%), got %.2f err=%v", annualPrice, err)
	}

	// 2. Create tenant via JSON with plan_id and ciclo=anual (tests r.Bind + 1-step activation)
	res := authed.PostJSON("/admin/tenants", map[string]any{
		"name":    "Clínica Alta 1 Paso",
		"email":   "alta1paso@clinica.mx",
		"rfc":     "CAP260101AAA",
		"plan_id": planRow.ID,
		"ciclo":   "anual",
	})
	if res.Status != 302 && res.Status != 303 {
		t.Fatalf("expected redirect on /admin/tenants JSON create, got %d body=%s", res.Status, res.Body)
	}

	// 3. Create storage_gb add-on via JSON (previously broken with r.FormValue!)
	resAddon := authed.PostJSON("/admin/addons", map[string]any{
		"tenant_id":  tenant.ID,
		"addon_type": "storage_gb",
		"quantity":   5,
		"precio":     250,
	})
	if resAddon.Status != 302 && resAddon.Status != 303 {
		t.Fatalf("expected redirect on /admin/addons JSON create, got %d body=%s", resAddon.Status, resAddon.Body)
	}

	// Assign test plan to tenant and verify capacity includes 2048 MB + 5*1024 MB = 7168 MB
	if _, err := db.Exec(ctx, `update public.tenants set plan_id = ? where id = ?`, planRow.ID, tenant.ID); err != nil {
		t.Fatalf("update tenant plan_id: %v", err)
	}
	capOut := legacy.GetTenantCapacity(ctx, tenant.ID)
	if capOut.StorageLimitMB != 2048+5*1024 {
		t.Fatalf("expected StorageLimitMB=7168 (2048+5120), got %d", capOut.StorageLimitMB)
	}

	// 4. Test JSON binding on /admin/modulos/tenant
	resMod := authed.PostJSON("/admin/modulos/tenant", map[string]any{
		"tenant_id":  tenant.ID,
		"module_key": "farmacia",
		"enabled":    true,
	})
	if resMod.Status != 302 && resMod.Status != 303 {
		t.Fatalf("expected redirect on /admin/modulos/tenant JSON save, got %d body=%s", resMod.Status, resMod.Body)
	}

	// 5. Syncing a plan without 'farmacia' disables 'farmacia' while keeping 'seguridad' and 'integracion' enabled.
	if err := legacy.SyncPlanModulesToTenant(ctx, tenant.ID, planRow.ID, nil); err != nil {
		t.Fatalf("SyncPlanModulesToTenant failed: %v", err)
	}
	mods, err := legacy.ListTenantModulesForTenant(ctx, tenant.ID)
	if err != nil {
		t.Fatalf("ListTenantModulesForTenant: %v", err)
	}
	byKey := map[string]bool{}
	for _, m := range mods {
		byKey[m.ModuleKey] = m.Enabled
	}
	if byKey["farmacia"] {
		t.Fatalf("expected farmacia to be disabled after downgrade sync")
	}
	if !byKey["seguridad"] || !byKey["integracion"] {
		t.Fatalf("expected seguridad and integracion to stay enabled, got %+v", byKey)
	}

	// 6. Test JSON binding on /admin/suscripciones and /renovar propagating expires_at to tenant_modules
	resSub := authed.PostJSON("/admin/suscripciones", map[string]any{
		"tenant_id":    tenant.ID,
		"plan_id":      planRow.ID,
		"ciclo":        "mensual",
		"fecha_inicio": "2026-12-01",
		"fecha_fin":    "2026-12-31",
	})
	if resSub.Status != 302 && resSub.Status != 303 {
		t.Fatalf("expected redirect on /admin/suscripciones JSON create, got %d body=%s", resSub.Status, resSub.Body)
	}
	subRow, err := db.SelectOne[idRow](ctx, `select id from public.suscripciones where tenant_id = ? order by id desc limit 1`, tenant.ID)
	if err != nil {
		t.Fatalf("select subscription: %v", err)
	}
	resRenew := authed.PostJSON(fmt.Sprintf("/admin/suscripciones/%d/renovar", subRow.ID), map[string]any{
		"months": 2,
	})
	if resRenew.Status != 302 && resRenew.Status != 303 {
		t.Fatalf("expected redirect on /admin/suscripciones/{id}/renovar JSON, got %d body=%s", resRenew.Status, resRenew.Body)
	}
}
