package feature_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/legacy"
	"app/models"
	"app/tests"
)

func TestTransactionalWritesAcrossAllDomainsOnLegacyOmniaMedical(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Clínica Writes E2E", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatalf("create test tenant: %v", err)
	}
	hashed, _ := hash.Make(ctx, "Secret2026!")
	super := models.User{TenantID: &tenant.ID, Name: "Dr. Super E2E", Email: "writes_e2e@omnia.clinical", Role: "superadmin", Password: hashed}
	if err := model.Create(ctx, &super); err != nil {
		t.Fatalf("create test user: %v", err)
	}
	grantFullAccess(ctx, tenant.ID, super.ID)

	// Provision matching tenant, user, sucursal, and almacen in omnia_medical for FK integrity,
	// and clean everything up after the test so omnia_medical stays spotless.
	leg := legacy.Conn(ctx)
	_, err := db.Exec(leg,
		`insert into public.tenants (id, name, email, is_active, estado, created_at, updated_at)
		 values (?, ?, ?, true, 'activo', now(), now()) on conflict (id) do nothing`,
		tenant.ID, tenant.Name, fmt.Sprintf("tenant_%d@omnia.clinical", tenant.ID),
	)
	_, _ = db.Exec(leg, `select setval(pg_get_serial_sequence('public.tenants','id'), coalesce((select max(id) from public.tenants), 1))`)
	if err != nil {
		t.Fatalf("seed legacy tenant: %v", err)
	}
	_, err = db.Exec(leg,
		`insert into public.users (id, tenant_id, name, email, password, created_at, updated_at)
		 values (?, ?, ?, ?, ?, now(), now()) on conflict (id) do nothing`,
		super.ID, tenant.ID, super.Name, fmt.Sprintf("writes_e2e_%d@omnia.clinical", super.ID), hashed,
	)
	if err != nil {
		t.Fatalf("seed legacy user: %v", err)
	}
	type idRow struct {
		ID int64 `db:"id"`
	}
	suc, err := db.SelectOne[idRow](leg,
		`insert into public.sucursales (tenant_id, nombre, is_active, created_at, updated_at)
		 values (?, 'Sucursal E2E', true, now(), now()) returning id`,
		tenant.ID,
	)
	if err != nil {
		t.Fatalf("seed legacy sucursal: %v", err)
	}
	alm, err := db.SelectOne[idRow](leg,
		`insert into salud.farmacia_almacenes (tenant_id, sucursal_id, nombre, codigo, activo, created_at, updated_at)
		 values (?, ?, 'Farmacia E2E', ?, true, now(), now()) returning id`,
		tenant.ID, suc.ID, fmt.Sprintf("ALM-%d-%d", tenant.ID, time.Now().UnixNano()%100000),
	)
	if err != nil {
		t.Fatalf("seed legacy almacen: %v", err)
	}

	var createdAdminTenantID int64
	t.Cleanup(func() {
		_, _ = db.Exec(leg, `delete from salud.liquidaciones_honorarios where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.cotizaciones where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.pos_ventas where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.cobros where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.pos_turnos where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.medicamentos where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.lab_ordenes where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from public.urgencias_episodios where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.agenda_citas where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.enmiendas_clinicas where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.notas_clinicas where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.encuentros_clinicos where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.pacientes where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.farmacia_almacenes where id = ?`, alm.ID)
		_, _ = db.Exec(leg, `delete from public.sucursales where id = ?`, suc.ID)
		_, _ = db.Exec(leg, `delete from public.users where id = ?`, super.ID)
		_, _ = db.Exec(leg, `delete from public.tenants where id = ?`, tenant.ID)
		if createdAdminTenantID > 0 {
			_, _ = db.Exec(leg, `delete from public.tenants where id = ?`, createdAdminTenantID)
		}
	})

	tokRes := client.PostJSON("/api/v1/auth/tokens", map[string]any{
		"email": "writes_e2e@omnia.clinical", "password": "Secret2026!", "device_name": "writes-e2e", "scopes": allAPIScopes,
	}).AssertCreated()
	var tok struct {
		AccessToken string `json:"access_token"`
	}
	_ = json.Unmarshal([]byte(tokRes.Body), &tok)
	authed := client.WithToken(tok.AccessToken)

	// === DOMAIN 1: CLINICAL & AGENDA ===
	patRes := authed.PostJSON("/api/v1/clinico/pacientes", map[string]any{
		"nombres":                  "Elena",
		"apellidos":                "Vargas Solís",
		"fecha_nacimiento":         "1990-05-14",
		"sexo":                     "F",
		"curp":                     "VASE900514MJC01",
		"entidad_residencia_clave": "14",
		"derechohabiencia_clave":   "01",
		"codigo_postal":            "44100",
	}).AssertCreated()
	if strings.Contains(patRes.Body, "VASE900514MJC01") {
		t.Fatalf("CURP must never be echoed in plain text")
	}
	var pat legacy.PatientSummary
	_ = json.Unmarshal([]byte(patRes.Body), &pat)

	noteRes := authed.PostJSON("/api/v1/clinico/notas", map[string]any{
		"paciente_id": pat.ID,
		"tipo_nota":   "evolucion",
		"contenido":   "Paciente acude a control general, signos vitales estables.",
	}).AssertCreated()
	var note legacy.ClinicalNoteRecord
	_ = json.Unmarshal([]byte(noteRes.Body), &note)

	// Sign note (200 OK) then attempt re-sign (409 Conflict)
	signRes := authed.PostJSON(fmt.Sprintf("/api/v1/clinico/notas/%d/firmar", note.ID), map[string]any{}).AssertOK()
	if !strings.Contains(signRes.Body, `"firmada"`) || !strings.Contains(signRes.Body, `"firma_hash"`) {
		t.Fatalf("expected signed note with firma_hash, got: %s", signRes.Body)
	}
	resignRes := authed.PostJSON(fmt.Sprintf("/api/v1/clinico/notas/%d/firmar", note.ID), map[string]any{})
	if resignRes.Status != http.StatusConflict {
		t.Fatalf("expected 409 Conflict on double sign, got %d: %s", resignRes.Status, resignRes.Body)
	}

	// Amend signed note (201 Created)
	authed.PostJSON(fmt.Sprintf("/api/v1/clinico/notas/%d/enmiendas", note.ID), map[string]any{
		"motivo":    "Aclaración de dosis",
		"contenido": "Se agrega indicación de hidratación oral.",
	}).AssertCreated()

	// Agenda cita + Urgencias + Lab order
	start := time.Now().UTC().Add(2 * time.Hour).Truncate(time.Second)
	authed.PostJSON("/api/v1/clinico/agenda/citas", map[string]any{
		"paciente_id":    pat.ID,
		"profesional_id": super.ID,
		"inicia_en":      start.Format(time.RFC3339),
		"termina_en":     start.Add(30 * time.Minute).Format(time.RFC3339),
		"motivo":         "Control mensual",
	}).AssertCreated()

	authed.PostJSON("/api/v1/clinico/urgencias", map[string]any{
		"paciente_id": pat.ID,
		"prioridad":   "verde",
		"motivo":      "Cefalea leve",
	}).AssertCreated()

	authed.PostJSON("/api/v1/clinico/laboratorio/ordenes", map[string]any{
		"paciente_id":           pat.ID,
		"prioridad":             "normal",
		"indicaciones_clinicas": "Biometría hemática completa",
	}).AssertCreated()

	// === DOMAIN 2: PHARMACY & POS ===
	authed.PostJSON("/api/v1/abasto/medicamentos", map[string]any{
		"nombre_comercial": "Ibuprofeno 400mg E2E",
		"principio_activo": "Ibuprofeno",
		"precio_venta":     85.50,
		"stock_inicial":    50,
	}).AssertCreated()

	shiftRes := authed.PostJSON("/api/v1/abasto/pos/turnos", map[string]any{
		"sucursal_id":   suc.ID,
		"almacen_id":    alm.ID,
		"caja":          "CAJA-E2E",
		"fondo_inicial": 500.00,
	}).AssertCreated()
	var shift legacy.PosTurno
	_ = json.Unmarshal([]byte(shiftRes.Body), &shift)

	authed.PostJSON("/api/v1/abasto/pos/ventas", map[string]any{
		"turno_id":   shift.ID,
		"almacen_id": alm.ID,
		"subtotal":   200.00,
		"iva":        32.00,
		"total":      232.00,
		"metodo":     "efectivo",
	}).AssertCreated()

	closeRes := authed.PostJSON(fmt.Sprintf("/api/v1/abasto/pos/turnos/%d/cerrar", shift.ID), map[string]any{
		"efectivo_contado": 732.00,
	}).AssertOK()
	var closed legacy.PosTurno
	_ = json.Unmarshal([]byte(closeRes.Body), &closed)
	if closed.EfectivoEsperado == nil || *closed.EfectivoEsperado != 732.00 {
		t.Fatalf("expected efectivo_esperado=732.00 (500 fondo + 232 venta), got %+v", closed)
	}
	reclose := authed.PostJSON(fmt.Sprintf("/api/v1/abasto/pos/turnos/%d/cerrar", shift.ID), map[string]any{"efectivo_contado": 732.00})
	if reclose.Status != http.StatusConflict {
		t.Fatalf("expected 409 Conflict on double close, got %d", reclose.Status)
	}

	// === DOMAIN 3: FINANCE & SUPER-ADMIN ===
	authed.PostJSON("/api/v1/finanzas/cotizaciones", map[string]any{
		"paciente_id": pat.ID,
		"subtotal":    1000.00,
		"descuento":   100.00,
		"iva":         144.00,
		"total":       1044.00,
		"notas":       "Paquete preventivo",
	}).AssertCreated()

	liqRes := authed.PostJSON("/api/v1/finanzas/honorarios/liquidaciones", map[string]any{
		"profesional_id":       super.ID,
		"periodo_inicio":       "2026-12-01",
		"periodo_fin":          "2026-12-15",
		"total_cobrado":        10000.00,
		"porcentaje_comision":  3.0,
		"porcentaje_iva":       16.0,
		"porcentaje_honorario": 65.0,
		"numero_cobros":        10,
	}).AssertCreated()
	var liq legacy.LiquidacionHonorario
	_ = json.Unmarshal([]byte(liqRes.Body), &liq)
	if liq.TotalComisionBancaria != 348.00 || liq.TotalNeto != 9652.00 || liq.TotalHonorarios != 6273.80 {
		t.Fatalf("unexpected liquidacion calculation: %+v", liq)
	}

	adminTRes := authed.PostJSON("/api/v1/admin/tenants", map[string]any{
		"name":  "Clínica Nueva E2E",
		"rfc":   fmt.Sprintf("CNE%06dABC", time.Now().UnixNano()%1000000),
		"email": fmt.Sprintf("contacto_%d@nueva-e2e.mx", time.Now().UnixNano()%1000000),
	}).AssertCreated()
	var createdT legacy.AdminTenant
	_ = json.Unmarshal([]byte(adminTRes.Body), &createdT)
	createdAdminTenantID = createdT.ID

	patchRes := authed.PatchJSON(fmt.Sprintf("/api/v1/admin/tenants/%d/estado", createdT.ID), map[string]any{
		"is_active": false,
		"estado":    "suspendido",
		"motivo":    "Prueba E2E",
	}).AssertOK()
	if !strings.Contains(patchRes.Body, `"suspendido"`) {
		t.Fatalf("expected suspendido status, got: %s", patchRes.Body)
	}
}
