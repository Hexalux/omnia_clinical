package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/legacy"
	"app/models"
	"app/tests"
)

func TestPhase45RRHHAndNominaCFDI(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Clínica RRHH 4.5", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatal(err)
	}
	user := client.Create(factories.User)
	_ = model.Update(ctx, &user, db.Values{"tenant_id": tenant.ID, "role": "admin"})
	user, _ = model.Find[models.User](ctx, user.ID)
	grantFullAccess(ctx, tenant.ID, user.ID)
	seedLegacyTenantAndUser(t, ctx, tenant, user)

	client.ActingAs(&user).Get("/rrhh").AssertStatus(http.StatusOK)

	// 1. Departamento + Puesto + Empleado
	client.ActingAs(&user).Post("/rrhh/departamentos", url.Values{
		"nombre":    {"Enfermería"},
		"es_medico": {"1"},
	}).AssertRedirect("/rrhh")
	client.ActingAs(&user).Post("/rrhh/puestos", url.Values{
		"nombre":           {"Jefe de Piso"},
		"nivel_jerarquico": {"2"},
	}).AssertRedirect("/rrhh")

	deptos, _ := legacy.ListDepartamentos(ctx, tenant.ID)
	puestos, _ := legacy.ListPuestos(ctx, tenant.ID)
	if len(deptos) == 0 || len(puestos) == 0 {
		t.Fatalf("expected depto & puesto created")
	}

	client.ActingAs(&user).Post("/rrhh/empleados", url.Values{
		"departamento_id":   {fmt.Sprintf("%d", deptos[0].ID)},
		"puesto_id":         {fmt.Sprintf("%d", puestos[0].ID)},
		"modalidad_trabajo": {"presencial"},
	}).AssertRedirect("/rrhh")

	emps, _ := legacy.ListEmpleadosSafe(ctx, tenant.ID, 10)
	if len(emps) == 0 {
		t.Fatalf("expected empleado created")
	}
	empID := emps[0].ID

	// 2. Contrato + Cuenta Bancaria Cifrada + Permiso + Incapacidad
	client.ActingAs(&user).Post("/rrhh/contratos", url.Values{
		"empleado_id":  {fmt.Sprintf("%d", empID)},
		"tipo":         {"indeterminado"},
		"inicio":       {"2026-01-01"},
		"salario_base": {"18500.00"},
		"jornada":      {"diurna"},
	}).AssertRedirect("/rrhh")

	client.ActingAs(&user).Post("/rrhh/cuentas-bancarias", url.Values{
		"empleado_id": {fmt.Sprintf("%d", empID)},
		"banco":       {"BBVA"},
		"titular":     {"María Enfermera"},
		"cuenta":      {"0123456789"},
		"clabe":       {"012180001234567890"},
		"principal":   {"1"},
	}).AssertRedirect("/rrhh")

	cuentas, _ := legacy.ListCuentasBancariasSafe(ctx, tenant.ID, 10)
	if len(cuentas) == 0 || !cuentas[0].HasCLABE {
		t.Fatalf("expected encrypted bank account with CLABE, got %+v", cuentas)
	}

	client.ActingAs(&user).Post("/rrhh/permisos", url.Values{
		"empleado_id": {fmt.Sprintf("%d", empID)},
		"tipo":        {"vacaciones"},
		"inicio":      {"2026-07-01"},
		"fin":         {"2026-07-05"},
		"dias":        {"5"},
		"motivo":      {"Vacaciones anuales"},
	}).AssertRedirect("/rrhh")

	perms, _ := legacy.ListPermisosRRHH(ctx, tenant.ID, 10)
	if len(perms) == 0 {
		t.Fatalf("expected permiso created")
	}
	client.ActingAs(&user).Post(fmt.Sprintf("/rrhh/permisos/%d/aprobar", perms[0].ID), nil).AssertRedirect("/rrhh")

	client.ActingAs(&user).Post("/rrhh/incapacidades", url.Values{
		"empleado_id": {fmt.Sprintf("%d", empID)},
		"tipo":        {"enfermedad_general"},
		"inicio":      {"2026-08-01"},
		"fin":         {"2026-08-03"},
		"dias":        {"3"},
		"folio":       {"IMSS-9988"},
		"motivo":      {"Diagnóstico confidencial"},
	}).AssertRedirect("/rrhh")

	// 3. Nómina: crear periodo + corrida -> cerrar antes de aprobar (409) -> aprobar -> cerrar -> timbrar CFDI -> recibo
	per, err := legacy.CreateNominaPeriodo(ctx, tenant.ID, legacy.CreateNominaPeriodoInput{
		Inicio:    "2026-12-01",
		Fin:       "2026-12-15",
		FechaPago: "2026-12-15",
	})
	if err != nil {
		t.Fatalf("CreateNominaPeriodo: %v", err)
	}
	corr, err := legacy.CreateNominaCorrida(ctx, tenant.ID, legacy.CreateNominaCorridaInput{PeriodoID: per.ID})
	if err != nil {
		t.Fatalf("CreateNominaCorrida: %v", err)
	}

	// Cannot close unapproved corrida (409)
	client.ActingAs(&user).Post(fmt.Sprintf("/finanzas/nomina/corridas/%d/cerrar", corr.ID), nil).
		AssertStatus(http.StatusConflict)

	client.ActingAs(&user).Post(fmt.Sprintf("/finanzas/nomina/corridas/%d/aprobar", corr.ID), nil).
		AssertRedirect("/finanzas")

	client.ActingAs(&user).Post(fmt.Sprintf("/finanzas/nomina/corridas/%d/cerrar", corr.ID), nil).
		AssertRedirect("/finanzas")

	client.ActingAs(&user).Post(fmt.Sprintf("/finanzas/nomina/corridas/%d/timbrar", corr.ID), url.Values{
		"empleado_id": {fmt.Sprintf("%d", empID)},
		"monto_neto":  {"9250.00"},
	}).AssertOK().AssertSee("Recibo CFDI de Nómina")
}
