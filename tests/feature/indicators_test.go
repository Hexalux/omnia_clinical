package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/tests"
)

func TestClinicAndSaaSIndicatorsCalculation(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Clínica KPIs", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatalf("create tenant: %v", err)
	}

	now := time.Now().UTC()
	from := now.AddDate(0, 0, -30)
	to := now

	clinicKPI := actions.GetClinicIndicators(ctx, tenant.ID, from, to)
	if clinicKPI.From != from.Format("2006-01-02") || clinicKPI.To != to.Format("2006-01-02") {
		t.Fatalf("unexpected clinic KPI range: %+v", clinicKPI)
	}
	if clinicKPI.PorDoctor == nil || clinicKPI.PorConsultorio == nil || clinicKPI.Almacenes == nil || clinicKPI.Proveedores == nil {
		t.Fatalf("expected non-nil slice fields in ClinicIndicators")
	}

	saasKPI := actions.GetPlatformSaaSIndicators(ctx, from, to)
	if saasKPI.TenantsActivos < 1 {
		t.Fatalf("expected at least 1 active tenant in SaaS indicators, got %d", saasKPI.TenantsActivos)
	}
}
