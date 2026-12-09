package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/legacy"
	"app/models"
	"app/tests"
)

func TestPhase4789POSHonorariosChecadorCotizadorCompras(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	uniq := time.Now().UnixNano() % 1000000

	tenant := models.Tenant{Name: "Clínica Cierre Fase 4", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatal(err)
	}
	user := client.Create(factories.User)
	_ = model.Update(ctx, &user, db.Values{"tenant_id": tenant.ID, "role": "admin"})
	user, _ = model.Find[models.User](ctx, user.ID)
	grantFullAccess(ctx, tenant.ID, user.ID)
	seedLegacyTenantAndUser(t, ctx, tenant, user)

	// 4.7 POS ticket + cancel (double cancel 409) & Honorarios (aprobar -> pagar -> print)
	type idRow struct {
		ID int64 `db:"id"`
	}
	suc, err := db.SelectOne[idRow](legacy.Conn(ctx),
		`insert into public.sucursales (tenant_id, nombre, is_active, created_at, updated_at)
		 values (?, 'Matriz POS', true, now(), now()) returning id`,
		tenant.ID,
	)
	if err != nil {
		t.Fatalf("seed sucursal: %v", err)
	}
	alm, _ := legacy.CreateFarmaciaAlmacen(ctx, tenant.ID, "Caja POS", fmt.Sprintf("POS-%d", uniq), "farmacia", true)
	turno, err := legacy.OpenPosShift(ctx, tenant.ID, user.ID, legacy.OpenPosShiftInput{SucursalID: suc.ID, AlmacenID: alm.ID, Caja: "Caja 1", FondoInicial: 500})
	if err != nil {
		t.Fatalf("OpenPosShift: %v", err)
	}
	venta, err := legacy.CreatePosVenta(ctx, tenant.ID, user.ID, legacy.CreatePosVentaInput{
		TurnoID:   turno.ID,
		AlmacenID: alm.ID,
		Subtotal:  200,
		IVA:       32,
		Total:     232,
		Metodo:    "efectivo",
	})
	if err != nil {
		t.Fatalf("CreatePosVenta: %v", err)
	}

	client.ActingAs(&user).Get(fmt.Sprintf("/pos/ventas/%d/ticket", venta.ID)).AssertOK().AssertSee("232.00")
	client.ActingAs(&user).Post(fmt.Sprintf("/pos/ventas/%d/cancelar", venta.ID), url.Values{"motivo": {"Error cobro"}}).AssertRedirect("/farmacia")
	client.ActingAs(&user).Post(fmt.Sprintf("/pos/ventas/%d/cancelar", venta.ID), url.Values{"motivo": {"Doble"}}).AssertStatus(http.StatusConflict)

	liq, err := legacy.CreateLiquidacionHonorario(ctx, tenant.ID, user.ID, legacy.CreateLiquidacionInput{
		ProfesionalID:       user.ID,
		PeriodoInicio:       "2026-12-01",
		PeriodoFin:          "2026-12-15",
		TotalCobrado:        5000,
		PorcentajeHonorario: 70,
	})
	if err != nil {
		t.Fatalf("CreateLiquidacionHonorario: %v", err)
	}
	// Cannot pay before approving (409)
	client.ActingAs(&user).Post(fmt.Sprintf("/honorarios/liquidaciones/%d/pagar", liq.ID), nil).AssertStatus(http.StatusConflict)
	client.ActingAs(&user).Post(fmt.Sprintf("/honorarios/liquidaciones/%d/aprobar", liq.ID), nil).AssertRedirect("/finanzas")
	client.ActingAs(&user).Post(fmt.Sprintf("/honorarios/liquidaciones/%d/pagar", liq.ID), nil).AssertRedirect("/finanzas")
	client.ActingAs(&user).Get(fmt.Sprintf("/honorarios/liquidaciones/%d/estado-cuenta", liq.ID)).AssertOK().AssertSee("pagada")

	// 4.8 Checador: punch entrada -> salida -> correct -> STPS CSV export
	depto, _ := legacy.CreateDepartamento(ctx, tenant.ID, "Operación", "", false)
	puesto, _ := legacy.CreatePuesto(ctx, tenant.ID, "Recepción", 1)
	emp, _ := legacy.CreateEmpleadoSafe(ctx, tenant.ID, depto.ID, puesto.ID, "presencial")

	client.ActingAs(&user).Get("/checador").AssertStatus(http.StatusOK)
	client.ActingAs(&user).Post("/checador/marcaje", url.Values{
		"empleado_id": {fmt.Sprintf("%d", emp.ID)},
		"tipo":        {"entrada"},
		"fuente":      {"kiosco"},
	}).AssertRedirect("/checador")
	client.ActingAs(&user).Post("/checador/marcaje", url.Values{
		"empleado_id": {fmt.Sprintf("%d", emp.ID)},
		"tipo":        {"salida"},
		"fuente":      {"kiosco"},
	}).AssertRedirect("/checador")

	asists, _ := legacy.ListAsistencias(ctx, tenant.ID, 10)
	if len(asists) == 0 {
		t.Fatalf("expected asistencia created")
	}
	client.ActingAs(&user).Post(fmt.Sprintf("/checador/asistencias/%d/corregir", asists[0].ID), url.Values{
		"minutos_extra": {"45"},
		"estado":        {"asistencia"},
		"nota":          {"Guardia autorizada"},
	}).AssertRedirect("/checador")

	csvResp := client.ActingAs(&user).Get("/checador/exportar-stps").AssertOK()
	if !strings.Contains(csvResp.Header.Get("Content-Type"), "text/csv") {
		t.Errorf("expected text/csv, got %q", csvResp.Header.Get("Content-Type"))
	}
	csvResp.AssertSee("empleado_id,fecha,entrada,salida,minutos_extra")

	// 4.9 Cotizador (aceptar -> convertir -> PDF) & Compras (autorizar + validar IVA)
	cot, err := legacy.CreateCotizacion(ctx, tenant.ID, user.ID, legacy.CreateCotizacionInput{
		ProspectoNombre: "Prospecto Cirugía",
		Subtotal:        10000,
		IVA:             1600,
		Total:           11600,
		VigenciaDias:    15,
	})
	if err != nil {
		t.Fatalf("CreateCotizacion: %v", err)
	}
	client.ActingAs(&user).Post(fmt.Sprintf("/cotizador/%d/convertir", cot.ID), nil).AssertStatus(http.StatusConflict)
	client.ActingAs(&user).Post(fmt.Sprintf("/cotizador/%d/aceptar", cot.ID), nil).AssertRedirect("/finanzas")
	client.ActingAs(&user).Post(fmt.Sprintf("/cotizador/%d/convertir", cot.ID), nil).AssertRedirect("/finanzas")
	client.ActingAs(&user).Get(fmt.Sprintf("/cotizador/%d/pdf", cot.ID)).AssertOK().AssertSee("Prospecto Cirugía")

	if !legacy.ValidateCompraIVA(1000, 160) || !legacy.ValidateCompraIVA(1000, 0) || legacy.ValidateCompraIVA(1000, 250) {
		t.Fatalf("ValidateCompraIVA failed Mexican SAT rules")
	}
	prov, _ := legacy.CreateComprasProveedor(ctx, tenant.ID, legacy.CreateProveedorInput{RazonSocial: "Distribuidora Médica SA"})
	oc, err := legacy.CreateCompraOrden(ctx, tenant.ID, user.ID, legacy.CreateCompraOrdenInput{
		ProveedorID: prov.ID,
		AlmacenID:   alm.ID,
		Subtotal:    1000,
		IVA:         160,
		Total:       1160,
	})
	if err != nil {
		t.Fatalf("CreateCompraOrden: %v", err)
	}
	client.ActingAs(&user).Post(fmt.Sprintf("/compras/ordenes/%d/autorizar", oc.ID), nil).AssertRedirect("/compras")
}
