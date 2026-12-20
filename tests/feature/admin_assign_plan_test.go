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

func TestAdminAssignTenantPlanBillingCyclesTrial60AndCortesia(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	if err := migrations.SeedTrial60AndCortesiaPlans(legacy.Conn(ctx)); err != nil {
		t.Fatalf("seed trial/cortesia plans: %v", err)
	}
	if err := migrations.DeactivateStandaloneTrialAndCortesiaPlans(legacy.Conn(ctx)); err != nil {
		t.Fatalf("deactivate standalone trial/cortesia plans: %v", err)
	}

	planes, err := legacy.ListAdminPlanes(ctx)
	if err != nil {
		t.Fatalf("list admin planes: %v", err)
	}
	var integral, onPrem legacy.AdminPlan
	for _, p := range planes {
		if (p.Slug == "prueba-gratuita-60" || p.Slug == "cortesia") && p.IsActive {
			t.Fatalf("expected standalone plan %s to be inactive", p.Slug)
		}
		if p.Slug == "consultorio-integral" {
			integral = p
		}
		if p.Slug == "corporativo-on-premise" {
			onPrem = p
		}
	}
	if integral.ID == 0 || onPrem.ID == 0 {
		t.Fatalf("expected consultorio-integral and corporativo-on-premise plans to exist")
	}
	if len(integral.ModuloSlugs) == 0 {
		t.Fatalf("expected ListAdminPlanes to populate ModuloSlugs for UI preview")
	}

	tenant := models.Tenant{Name: "Clínica Cycle Plan Test", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatalf("create tenant: %v", err)
	}
	hashed, _ := hash.Make(ctx, "Secret2026!")

	superEmail := fmt.Sprintf("super.cycle.%d@omnia.mx", time.Now().UnixNano())
	super := models.User{TenantID: &tenant.ID, Name: "Super Admin", Email: superEmail, Role: "superadmin", Password: hashed}
	if err := model.Create(ctx, &super); err != nil {
		t.Fatalf("create superadmin: %v", err)
	}

	medicoEmail := fmt.Sprintf("medico.cycle.%d@omnia.mx", time.Now().UnixNano())
	medico := models.User{TenantID: &tenant.ID, Name: "Médico", Email: medicoEmail, Role: "medico", Password: hashed}
	if err := model.Create(ctx, &medico); err != nil {
		t.Fatalf("create medico: %v", err)
	}

	// Non-superadmin cannot assign plans.
	forbidden := client.ActingAs(&medico).PostJSON(fmt.Sprintf("/admin/tenants/%d/plan", tenant.ID), map[string]any{
		"plan_id": integral.ID,
		"ciclo":   "prueba_60",
	})
	if forbidden.Status != 403 {
		t.Fatalf("expected 403 for non-superadmin, got %d", forbidden.Status)
	}

	authed := client.ActingAs(&super)

	// 1. Assign 60-day free trial cycle on Consultorio Integral.
	authed.PostJSON(fmt.Sprintf("/admin/tenants/%d/plan", tenant.ID), map[string]any{
		"plan_id":     integral.ID,
		"ciclo":       "prueba_60",
		"dias_gracia": 10,
	}).AssertRedirect("/admin")

	type subRow struct {
		ID            int64   `db:"id"`
		PlanID        int64   `db:"plan_id"`
		Ciclo         string  `db:"ciclo"`
		EstadoPago    string  `db:"estado_pago"`
		PrecioPactado float64 `db:"precio_pactado"`
		FechaFin      string  `db:"fecha_fin"`
	}
	sub, err := db.SelectOne[subRow](legacy.Conn(ctx),
		`select id, plan_id, ciclo, coalesce(estado_pago,'') as estado_pago, coalesce(precio_pactado,0)::float8 as precio_pactado, fecha_fin::text as fecha_fin
		 from public.suscripciones where tenant_id = ? order by id desc limit 1`,
		tenant.ID,
	)
	expectedFin := time.Now().UTC().AddDate(0, 0, 60).Format("2006-01-02")
	if err != nil || sub.PlanID != integral.ID || sub.Ciclo != "prueba_60" || sub.EstadoPago != "prueba" || sub.PrecioPactado != 0 || sub.FechaFin != expectedFin {
		t.Fatalf("unexpected prueba_60 subscription: %+v expectedFin=%s err=%v", sub, expectedFin, err)
	}

	// 2. Reject prueba_60 on Corporativo On-Premise.
	authed.PostJSON(fmt.Sprintf("/admin/tenants/%d/plan", tenant.ID), map[string]any{
		"plan_id": onPrem.ID,
		"ciclo":   "prueba_60",
	}).AssertRedirect("/admin")
	afterReject, _ := db.SelectOne[subRow](legacy.Conn(ctx),
		`select id, plan_id, ciclo, coalesce(estado_pago,'') as estado_pago, coalesce(precio_pactado,0)::float8 as precio_pactado, fecha_fin::text as fecha_fin
		 from public.suscripciones where tenant_id = ? order by id desc limit 1`,
		tenant.ID,
	)
	if afterReject.PlanID != integral.ID {
		t.Fatalf("expected prueba_60 on on-premise to be rejected, got plan_id=%d", afterReject.PlanID)
	}

	// 3. Switch to cortesia cycle: stays $0 on the same real plan (upsert, 1 row).
	authed.PostJSON(fmt.Sprintf("/admin/tenants/%d/plan", tenant.ID), map[string]any{
		"plan_id": integral.ID,
		"ciclo":   "cortesia",
	}).AssertRedirect("/admin")
	cortSub, _ := db.SelectOne[subRow](legacy.Conn(ctx),
		`select id, plan_id, ciclo, coalesce(estado_pago,'') as estado_pago, coalesce(precio_pactado,0)::float8 as precio_pactado, fecha_fin::text as fecha_fin
		 from public.suscripciones where tenant_id = ? order by id desc limit 1`,
		tenant.ID,
	)
	if cortSub.Ciclo != "cortesia" || cortSub.EstadoPago != "cortesia" || cortSub.PrecioPactado != 0 || cortSub.ID != sub.ID {
		t.Fatalf("unexpected cortesia upsert: %+v (orig ID=%d)", cortSub, sub.ID)
	}

	// 4. Switch to mensual cycle: restores normal plan price and estado_pago='pagado'.
	authed.PostJSON(fmt.Sprintf("/admin/tenants/%d/plan", tenant.ID), map[string]any{
		"plan_id": integral.ID,
		"ciclo":   "mensual",
	}).AssertRedirect("/admin")
	paidSub, _ := db.SelectOne[subRow](legacy.Conn(ctx),
		`select id, plan_id, ciclo, coalesce(estado_pago,'') as estado_pago, coalesce(precio_pactado,0)::float8 as precio_pactado, fecha_fin::text as fecha_fin
		 from public.suscripciones where tenant_id = ? order by id desc limit 1`,
		tenant.ID,
	)
	if paidSub.Ciclo != "mensual" || paidSub.EstadoPago != "pagado" || paidSub.ID != sub.ID {
		t.Fatalf("unexpected mensual upsert: %+v (orig ID=%d)", paidSub, sub.ID)
	}
}
