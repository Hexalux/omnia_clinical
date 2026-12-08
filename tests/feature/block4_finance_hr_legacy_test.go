package feature_test

import (
	"encoding/json"
	"strings"
	"testing"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/legacy"
	"app/models"
	"app/tests"
)

func TestBlock4FinanceHonorariosCotizadorNominaAgainstLegacyOmniaMedical(t *testing.T) {
	// Unit verification of exact cent-rounded honorarios calculator
	calc := legacy.CalcularHonorarioNeto(1000.00, 3.5, 0, 16.0, 60.0, false)
	if calc.ComisionBase != 35.00 || calc.IVAComision != 5.60 || calc.ComisionTotal != 40.60 || calc.NetoClinica != 959.40 || calc.MontoHonorario != 575.64 {
		t.Fatalf("unexpected honorarios calc: %+v", calc)
	}

	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Clínica Bloque 4", IsActive: true, Estado: "activo"}
	_ = model.Create(ctx, &tenant)
	hashed, _ := hash.Make(ctx, "Secret2026!")
	user := models.User{TenantID: &tenant.ID, Name: "Admin B4", Email: "b4@omnia.clinical", Role: "admin", Password: hashed}
	_ = model.Create(ctx, &user)
	grantFullAccess(ctx, tenant.ID, user.ID)

	tokRes := client.PostJSON("/api/v1/auth/tokens", map[string]any{
		"email": "b4@omnia.clinical", "password": "Secret2026!", "device_name": "b4", "scopes": []string{"finanzas:read"},
	}).AssertCreated()
	var tok struct {
		AccessToken string `json:"access_token"`
	}
	_ = json.Unmarshal([]byte(tokRes.Body), &tok)
	authed := client.WithToken(tok.AccessToken)

	endpoints := []string{
		"/api/v1/finanzas/honorarios/liquidaciones",
		"/api/v1/finanzas/honorarios/comisiones",
		"/api/v1/finanzas/cotizaciones",
		"/api/v1/finanzas/rrhh/empleados",
		"/api/v1/finanzas/nomina/periodos",
		"/api/v1/finanzas/nomina/corridas",
	}

	for _, ep := range endpoints {
		res := authed.GetJSON(ep).AssertOK()
		if ep == "/api/v1/finanzas/rrhh/empleados" {
			lower := strings.ToLower(res.Body)
			for _, forbidden := range []string{`"curp"`, `"rfc"`, `"nss"`, `"pin_asistencia_hash"`} {
				if strings.Contains(lower, forbidden) {
					t.Fatalf("PII field %s leaked in %s", forbidden, ep)
				}
			}
		}
	}

	res := authed.PostJSON("/api/v1/finanzas/honorarios/calcular", map[string]any{
		"monto_bruto":          2500.00,
		"porcentaje_comision":  2.9,
		"cuota_fija":           3.0,
		"porcentaje_iva":       16.0,
		"porcentaje_honorario": 70.0,
		"incluye_iva":          false,
	}).AssertOK()
	var out legacy.HonorarioCalculo
	if err := json.Unmarshal([]byte(res.Body), &out); err != nil {
		t.Fatalf("decode calc: %v", err)
	}
	if out.ComisionBase != 75.50 || out.IVAComision != 12.08 || out.NetoClinica != 2412.42 || out.MontoHonorario != 1688.69 {
		t.Fatalf("unexpected API calc: %+v", out)
	}
}
