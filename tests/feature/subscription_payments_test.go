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

func strRef(s string) *string { return &s }

func TestSubscriptionStatusAndExtendPaidThrough(t *testing.T) {
	// Unmanaged (no paidThrough) -> never blocked
	st := legacy.ComputeSubscriptionStatus(nil, 10, "2026-12-19")
	if st.Access != "unmanaged" {
		t.Fatalf("expected unmanaged, got %s", st.Access)
	}

	// Active (> 5 days left)
	st = legacy.ComputeSubscriptionStatus(strRef("2026-12-30"), 10, "2026-12-19")
	if st.Access != "active" || st.DaysLeft == nil || *st.DaysLeft != 11 {
		t.Fatalf("expected active with 11 days left, got %+v", st)
	}

	// Due soon (<= 5 days left)
	st = legacy.ComputeSubscriptionStatus(strRef("2026-12-23"), 10, "2026-12-19")
	if st.Access != "due_soon" || st.DaysLeft == nil || *st.DaysLeft != 4 {
		t.Fatalf("expected due_soon with 4 days left, got %+v", st)
	}

	// Grace (past paidThrough, within graceDays=10)
	st = legacy.ComputeSubscriptionStatus(strRef("2026-12-15"), 10, "2026-12-19")
	if st.Access != "grace" || st.DaysLeft == nil || *st.DaysLeft != 6 {
		t.Fatalf("expected grace with 6 days left, got %+v", st)
	}

	// Read-only (past graceDays=10)
	st = legacy.ComputeSubscriptionStatus(strRef("2026-12-01"), 10, "2026-12-19")
	if st.Access != "read_only" || st.DaysLeft == nil || *st.DaysLeft != 0 {
		t.Fatalf("expected read_only, got %+v", st)
	}

	// Extend from grace continues from paidThrough (covers overdue period)
	after := legacy.ExtendPaidThrough(strRef("2026-12-15"), 10, 1, "2026-12-19")
	if after != "2027-01-15" {
		t.Fatalf("expected extend from grace -> 2027-01-15, got %s", after)
	}

	// Extend from read_only starts from today (does not charge overdue dead period)
	after = legacy.ExtendPaidThrough(strRef("2026-10-01"), 10, 1, "2026-12-19")
	if after != "2027-01-18" {
		t.Fatalf("expected extend from read_only -> 2027-01-18, got %s", after)
	}

	// Calendar month clamping: Jan 31 + 1 month = Feb 28 (non-leap year 2027)
	after = legacy.ExtendPaidThrough(strRef("2027-01-31"), 10, 1, "2027-01-10")
	if after != "2027-02-28" {
		t.Fatalf("expected clamped month-end 2027-02-28, got %s", after)
	}
}

func TestSubscriptionPaymentRecordingAndReadOnlyEnforcement(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Clínica Vencida Test", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatalf("create tenant: %v", err)
	}
	hashed, _ := hash.Make(ctx, "Secret2026!")
	superAdmin := models.User{TenantID: &tenant.ID, Name: "Super Admin Pay", Email: "sa.pay@omnia.mx", Role: "superadmin", Password: hashed}
	if err := model.Create(ctx, &superAdmin); err != nil {
		t.Fatalf("create superadmin: %v", err)
	}
	clinicUser := models.User{TenantID: &tenant.ID, Name: "Admin Clínica", Email: "admin.vencida@omnia.mx", Role: "tenant_admin", Password: hashed}
	if err := model.Create(ctx, &clinicUser); err != nil {
		t.Fatalf("create clinic user: %v", err)
	}

	// Find any existing legacy superadmin user ID in omnia_medical to satisfy FK creada_por
	type idRow struct {
		ID int64 `db:"id"`
	}
	legCtx := legacy.Conn(ctx)
	legTenant, err := legacy.CreateAdminTenant(ctx, legacy.CreateAdminTenantInput{
		Name:  fmt.Sprintf("Clínica Vencida Legacy %d", time.Now().UnixNano()),
		Email: fmt.Sprintf("vencida.%d@clinica.mx", time.Now().UnixNano()),
	})
	if err != nil {
		t.Fatalf("create legacy tenant: %v", err)
	}
	legUser, err := db.SelectOne[idRow](legCtx, `select id from public.users order by id asc limit 1`)
	if err != nil {
		t.Fatalf("select legacy user: %v", err)
	}
	if _, err := db.Exec(legCtx,
		`insert into public.planes (slug, nombre, precio, limite_usuarios, deployment_mode, is_active, created_at, updated_at)
		 values ('test-pay-plan', 'Plan Pago Test', 1690.00, 5, 'saas', true, now(), now())
		 on conflict (slug) do nothing`,
	); err != nil {
		t.Fatalf("seed plan: %v", err)
	}
	planRow, err := db.SelectOne[idRow](legCtx, `select id from public.planes where slug = 'test-pay-plan' limit 1`)
	if err != nil {
		t.Fatalf("select plan: %v", err)
	}

	// Expired past 10-day grace -> read_only
	sub, err := legacy.CreateAdminSuscripcion(ctx, legUser.ID, legacy.CreateAdminSuscripcionInput{
		TenantID:      legTenant.ID,
		PlanID:        planRow.ID,
		Ciclo:         "mensual",
		FechaInicio:   "2026-09-01",
		FechaFin:      "2026-10-01",
		PrecioPactado: 1690.00,
		Moneda:        "MXN",
	})
	if err != nil {
		t.Fatalf("create expired subscription: %v", err)
	}

	if !legacy.IsTenantSubscriptionReadOnly(ctx, legTenant.ID) {
		t.Fatalf("expected expired subscription past grace to be read_only")
	}

	// Super-admin records payment via JSON -> extends fecha_fin and restores write access
	authedAdmin := client.ActingAs(&superAdmin)
	payRes := authedAdmin.PostJSON(fmt.Sprintf("/admin/suscripciones/%d/pagos", sub.ID), map[string]any{
		"months":     1,
		"monto_mxn":  1690.00,
		"has_amount": true,
		"metodo":     "transferencia",
		"referencia": "SPEI-20261219-001",
		"notas":      "Pago de reactivación",
	})
	payRes.AssertRedirect("/admin")

	// Payment history endpoint returns recorded payment
	authedAdmin.GetJSON(fmt.Sprintf("/admin/suscripciones/%d/pagos", sub.ID)).AssertOK()

	if legacy.IsTenantSubscriptionReadOnly(ctx, legTenant.ID) {
		t.Fatalf("expected tenant to exit read_only after payment")
	}
}
