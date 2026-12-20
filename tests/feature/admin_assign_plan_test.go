package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/database/migrations"
	"app/legacy"
	"app/models"
	"app/tests"
)

func TestAdminAssignTenantPlanUpsertTrial60AndCortesia(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	if err := migrations.SeedTrial60AndCortesiaPlans(legacy.Conn(ctx)); err != nil {
		t.Fatalf("seed trial/cortesia plans: %v", err)
	}

	type planRow struct {
		ID     int64   `db:"id"`
		Slug   string  `db:"slug"`
		Precio float64 `db:"precio"`
	}
	trial, err := db.SelectOne[planRow](legacy.Conn(ctx),
		`select id, slug, coalesce(precio,0)::float8 as precio from public.planes where slug = 'prueba-gratuita-60' limit 1`,
	)
	if err != nil || trial.Precio != 0 {
		t.Fatalf("expected seeded prueba-gratuita-60 at $0, got %+v err=%v", trial, err)
	}
	cortesia, err := db.SelectOne[planRow](legacy.Conn(ctx),
		`select id, slug, coalesce(precio,0)::float8 as precio from public.planes where slug = 'cortesia' limit 1`,
	)
	if err != nil || cortesia.Precio != 0 {
		t.Fatalf("expected seeded cortesia at $0, got %+v err=%v", cortesia, err)
	}

	tenant := models.Tenant{Name: "Clínica Assign Plan Test", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatalf("create tenant: %v", err)
	}
	hashed, _ := hash.Make(ctx, "Secret2026!")

	superEmail := fmt.Sprintf("super.assign.%d@omnia.mx", time.Now().UnixNano())
	super := models.User{TenantID: &tenant.ID, Name: "Super Admin", Email: superEmail, Role: "superadmin", Password: hashed}
	if err := model.Create(ctx, &super); err != nil {
		t.Fatalf("create superadmin: %v", err)
	}

	medicoEmail := fmt.Sprintf("medico.assign.%d@omnia.mx", time.Now().UnixNano())
	medico := models.User{TenantID: &tenant.ID, Name: "Médico", Email: medicoEmail, Role: "medico", Password: hashed}
	if err := model.Create(ctx, &medico); err != nil {
		t.Fatalf("create medico: %v", err)
	}

	// Non-superadmin cannot assign plans.
	forbidden := client.ActingAs(&medico).PostJSON(fmt.Sprintf("/admin/tenants/%d/plan", tenant.ID), map[string]any{
		"plan_id": trial.ID,
		"ciclo":   "mensual",
	})
	if forbidden.Status != 403 {
		t.Fatalf("expected 403 for non-superadmin, got %d", forbidden.Status)
	}

	// Assign 60-day free trial.
	authed := client.ActingAs(&super)
	res := authed.PostJSON(fmt.Sprintf("/admin/tenants/%d/plan", tenant.ID), map[string]any{
		"plan_id":     trial.ID,
		"ciclo":       "mensual",
		"dias_gracia": 10,
		"notas":       "Prueba gratuita 60 días",
	})
	res.AssertRedirect("/admin")

	type countRow struct {
		C int `db:"c"`
	}
	c1, err := db.SelectOne[countRow](legacy.Conn(ctx), `select count(*)::int as c from public.suscripciones where tenant_id = ?`, tenant.ID)
	if err != nil || c1.C != 1 {
		t.Fatalf("expected 1 subscription after first assign, got %+v err=%v", c1, err)
	}

	// Second assign (to Cortesía) updates existing subscription instead of duplicating rows.
	res2 := authed.PostJSON(fmt.Sprintf("/admin/tenants/%d/plan", tenant.ID), map[string]any{
		"plan_id":     cortesia.ID,
		"ciclo":       "anual",
		"dias_gracia": 15,
	})
	res2.AssertRedirect("/admin")

	c2, err := db.SelectOne[countRow](legacy.Conn(ctx), `select count(*)::int as c from public.suscripciones where tenant_id = ?`, tenant.ID)
	if err != nil || c2.C != 1 {
		t.Fatalf("expected upsert to keep 1 subscription row, got %+v err=%v", c2, err)
	}

	// Verify runtime modules are synced and enabled.
	mods, err := db.Select[struct {
		ModuleKey string `db:"module_key"`
		Enabled   bool   `db:"enabled"`
	}](legacy.Conn(ctx), `select module_key, enabled from public.tenant_modules where tenant_id = ? and enabled = true`, tenant.ID)
	if err != nil || len(mods) < 6 {
		t.Fatalf("expected all 6 runtime modules enabled for cortesia, got %d err=%v", len(mods), err)
	}
}
