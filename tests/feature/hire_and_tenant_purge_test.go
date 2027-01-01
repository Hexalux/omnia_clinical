package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/legacy"
	"app/models"
	"app/tests"
)

func TestHireRequestRequiresAcceptedTerms(t *testing.T) {
	client := tests.New(t)

	res := client.PostJSON("/contratar", map[string]any{
		"name":           "Dra. Prueba",
		"clinic_name":    "Clínica Prueba",
		"email":          "prueba@clinica.mx",
		"phone":          "9611234567",
		"plan":           "Consultorio Integral",
		"billing":        "anual",
		"accepted_terms": false,
	})
	if res.Status != 302 && res.Status != 422 {
		t.Fatalf("expected validation rejection without accepted_terms, got %d", res.Status)
	}

	okRes := client.PostJSON("/contratar", map[string]any{
		"name":           "Dra. Prueba",
		"clinic_name":    "Clínica Prueba",
		"email":          "prueba.ok@clinica.mx",
		"phone":          "9611234567",
		"plan":           "Consultorio Integral",
		"billing":        "anual",
		"accepted_terms": true,
	})
	if okRes.Status != 302 && okRes.Status != 200 {
		t.Fatalf("expected success with accepted_terms=true, got %d", okRes.Status)
	}
}

func TestAdminTenantPurgeEnforcesSuperAdminAnd90Days(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	tenant, err := legacy.CreateAdminTenant(ctx, legacy.CreateAdminTenantInput{
		Name:  fmt.Sprintf("Clínica Retención %d", time.Now().UnixNano()),
		Email: fmt.Sprintf("ret.%d@clinica.mx", time.Now().UnixNano()),
	})
	if err != nil {
		t.Fatalf("create tenant: %v", err)
	}

	hashed, _ := hash.Make(ctx, "Secret2026!")
	regularUser := models.User{
		TenantID: &tenant.ID,
		Name:     "Admin Tenant",
		Email:    fmt.Sprintf("admin.%d@clinica.mx", time.Now().UnixNano()),
		Role:     "admin_tenant",
		Password: hashed,
	}
	if err := model.Create(ctx, &regularUser); err != nil {
		t.Fatalf("create regular user: %v", err)
	}

	// Non-super-admin must get 403 Forbidden.
	forbidRes := client.ActingAs(&regularUser).PostJSON(fmt.Sprintf("/admin/tenants/%d/purgar", tenant.ID), map[string]any{
		"confirm_name": tenant.Name,
	})
	if forbidRes.Status != 403 {
		t.Fatalf("expected 403 for non-super-admin purge, got %d", forbidRes.Status)
	}

	// Active tenant cannot be purged.
	if _, err := legacy.PurgeAdminTenant(ctx, tenant.ID); err == nil {
		t.Fatalf("expected error purging active tenant")
	}

	// Disable tenant -> sets 90-day retention window -> still cannot be purged immediately.
	if _, err := legacy.UpdateAdminTenantStatus(ctx, tenant.ID, legacy.UpdateTenantStatusInput{
		IsActive: false,
		Estado:   "suspendido",
	}); err != nil {
		t.Fatalf("disable tenant: %v", err)
	}
	if _, err := legacy.PurgeAdminTenant(ctx, tenant.ID); err == nil {
		t.Fatalf("expected error purging tenant before 90 days")
	}

	// Fast-forward purgar_despues_de past 90 days -> purge must succeed.
	if _, err := db.Exec(legacy.Conn(ctx), `update public.tenants set purgar_despues_de = now() - interval '1 day' where id = ?`, tenant.ID); err != nil {
		t.Fatalf("fast-forward retention: %v", err)
	}
	if _, err := legacy.PurgeAdminTenant(ctx, tenant.ID); err != nil {
		t.Fatalf("expected purge to succeed after 90 days, got: %v", err)
	}
}
