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

func TestSecondaryWritesHospitalComprasNominaAndAdminOnLegacyOmniaMedical(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Clínica Secondary E2E", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatalf("create test tenant: %v", err)
	}
	hashed, _ := hash.Make(ctx, "Secret2026!")
	super := models.User{TenantID: &tenant.ID, Name: "Super Sec", Email: "sec_writes@omnia.clinical", Role: "superadmin", Password: hashed}
	if err := model.Create(ctx, &super); err != nil {
		t.Fatalf("create test user: %v", err)
	}
	grantFullAccess(ctx, tenant.ID, super.ID)

	leg := legacy.Conn(ctx)
	uniq := time.Now().UnixNano() % 1000000
	_, _ = db.Exec(leg, `insert into public.tenants (id, name, email, is_active, estado, created_at, updated_at) values (?, ?, ?, true, 'activo', now(), now()) on conflict (id) do nothing`,
		tenant.ID, tenant.Name, fmt.Sprintf("secw_%d_%d@omnia.clinical", tenant.ID, uniq))
	_, _ = db.Exec(leg, `insert into public.users (id, tenant_id, name, email, password, created_at, updated_at) values (?, ?, ?, ?, ?, now(), now()) on conflict (id) do nothing`,
		super.ID, tenant.ID, super.Name, fmt.Sprintf("secw_u_%d_%d@omnia.clinical", super.ID, uniq), hashed)

	type idRow struct {
		ID int64 `db:"id"`
	}
	suc, err := db.SelectOne[idRow](leg, `insert into public.sucursales (tenant_id, nombre, is_active, created_at, updated_at) values (?, 'Suc Sec', true, now(), now()) returning id`, tenant.ID)
	if err != nil {
		t.Fatalf("seed sucursal: %v", err)
	}
	alm, err := db.SelectOne[idRow](leg, `insert into salud.farmacia_almacenes (tenant_id, sucursal_id, nombre, codigo, activo, created_at, updated_at) values (?, ?, 'Alm Sec', ?, true, now(), now()) returning id`,
		tenant.ID, suc.ID, fmt.Sprintf("ASEC-%d-%d", tenant.ID, uniq))
	if err != nil {
		t.Fatalf("seed almacen: %v", err)
	}
	pat, err := db.SelectOne[idRow](leg, `insert into salud.pacientes (tenant_id, nombres, apellidos, fecha_nacimiento, sexo, created_at, updated_at) values (?, 'Luis', 'Hospital', '1985-08-20'::date, 'M', now(), now()) returning id`, tenant.ID)
	if err != nil {
		t.Fatalf("seed patient: %v", err)
	}
	mod, err := db.SelectOne[idRow](leg, `insert into public.modulos (nombre, slug, is_active, created_at, updated_at) values (?, ?, true, now(), now()) returning id`,
		fmt.Sprintf("Modulo E2E %d", uniq), fmt.Sprintf("mod-e2e-%d", uniq))
	if err != nil {
		t.Fatalf("seed modulo: %v", err)
	}

	var planID int64
	t.Cleanup(func() {
		_, _ = db.Exec(leg, `delete from public.licencias where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from public.suscripciones where tenant_id = ?`, tenant.ID)
		if planID > 0 {
			_, _ = db.Exec(leg, `delete from public.planes where id = ?`, planID)
		}
		_, _ = db.Exec(leg, `delete from public.modulos where id = ?`, mod.ID)
		_, _ = db.Exec(leg, `delete from public.nomina_corridas where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from public.nomina_periodos where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.compras_ordenes where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.compras_proveedores where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from public.hospital_admisiones where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from public.hospital_camas where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.pacientes where id = ?`, pat.ID)
		_, _ = db.Exec(leg, `delete from salud.farmacia_almacenes where id = ?`, alm.ID)
		_, _ = db.Exec(leg, `delete from public.sucursales where id = ?`, suc.ID)
		_, _ = db.Exec(leg, `delete from public.users where id = ?`, super.ID)
		_, _ = db.Exec(leg, `delete from public.tenants where id = ?`, tenant.ID)
	})

	tokRes := client.PostJSON("/api/v1/auth/tokens", map[string]any{
		"email": "sec_writes@omnia.clinical", "password": "Secret2026!", "device_name": "sec-writes", "scopes": allAPIScopes,
	}).AssertCreated()
	var tok struct {
		AccessToken string `json:"access_token"`
	}
	_ = json.Unmarshal([]byte(tokRes.Body), &tok)
	authed := client.WithToken(tok.AccessToken)

	// 1. Hospital: create bed -> admit patient (bed occupied) -> double admit 409 -> discharge (bed free)
	bedRes := authed.PostJSON("/api/v1/clinico/hospital/camas", map[string]any{
		"area":   "UCI",
		"codigo": fmt.Sprintf("UCI-%d", uniq),
	}).AssertCreated()
	var bed legacy.HospitalBed
	_ = json.Unmarshal([]byte(bedRes.Body), &bed)

	admRes := authed.PostJSON("/api/v1/clinico/hospital/admisiones", map[string]any{
		"paciente_id": pat.ID,
		"cama_id":     bed.ID,
	}).AssertCreated()
	var adm legacy.HospitalAdmission
	_ = json.Unmarshal([]byte(admRes.Body), &adm)

	conflictAdm := authed.PostJSON("/api/v1/clinico/hospital/admisiones", map[string]any{
		"paciente_id": pat.ID,
		"cama_id":     bed.ID,
	})
	if conflictAdm.Status != http.StatusConflict {
		t.Fatalf("expected 409 Conflict for occupied bed, got %d", conflictAdm.Status)
	}

	disRes := authed.PostJSON(fmt.Sprintf("/api/v1/clinico/hospital/admisiones/%d/alta", adm.ID), map[string]any{
		"resumen_alta": "Paciente egresa por mejoría clínica.",
	}).AssertOK()
	if !strings.Contains(disRes.Body, `"alta"`) {
		t.Fatalf("expected alta state, got: %s", disRes.Body)
	}

	// 2. Compras: proveedor -> orden -> recibir -> double recibir 409
	provRes := authed.PostJSON("/api/v1/abasto/compras/proveedores", map[string]any{
		"razon_social": "Distribuidora Médica E2E SA de CV",
		"rfc":          "DME261205123",
	}).AssertCreated()
	var prov legacy.CompraProveedor
	_ = json.Unmarshal([]byte(provRes.Body), &prov)

	ordRes := authed.PostJSON("/api/v1/abasto/compras/ordenes", map[string]any{
		"proveedor_id": prov.ID,
		"almacen_id":   alm.ID,
		"subtotal":     5000.00,
		"iva":          800.00,
		"total":        5800.00,
	}).AssertCreated()
	var ord legacy.CompraOrden
	_ = json.Unmarshal([]byte(ordRes.Body), &ord)

	recRes := authed.PostJSON(fmt.Sprintf("/api/v1/abasto/compras/ordenes/%d/recibir", ord.ID), map[string]any{}).AssertOK()
	if !strings.Contains(recRes.Body, `"recibida"`) {
		t.Fatalf("expected recibida state, got: %s", recRes.Body)
	}
	reRec := authed.PostJSON(fmt.Sprintf("/api/v1/abasto/compras/ordenes/%d/recibir", ord.ID), map[string]any{})
	if reRec.Status != http.StatusConflict {
		t.Fatalf("expected 409 Conflict on double receive, got %d", reRec.Status)
	}

	// 3. Nómina: periodo -> corrida -> aprobar -> double aprobar 409
	perRes := authed.PostJSON("/api/v1/finanzas/nomina/periodos", map[string]any{
		"inicio":     "2026-12-01",
		"fin":        "2026-12-15",
		"fecha_pago": "2026-12-15",
	}).AssertCreated()
	var per legacy.NominaPeriodo
	_ = json.Unmarshal([]byte(perRes.Body), &per)

	corRes := authed.PostJSON("/api/v1/finanzas/nomina/corridas", map[string]any{
		"periodo_id": per.ID,
	}).AssertCreated()
	var cor legacy.NominaCorrida
	_ = json.Unmarshal([]byte(corRes.Body), &cor)

	appRes := authed.PostJSON(fmt.Sprintf("/api/v1/finanzas/nomina/corridas/%d/aprobar", cor.ID), map[string]any{}).AssertOK()
	if !strings.Contains(appRes.Body, `"aprobada"`) {
		t.Fatalf("expected aprobada state, got: %s", appRes.Body)
	}
	reApp := authed.PostJSON(fmt.Sprintf("/api/v1/finanzas/nomina/corridas/%d/aprobar", cor.ID), map[string]any{})
	if reApp.Status != http.StatusConflict {
		t.Fatalf("expected 409 Conflict on double approve, got %d", reApp.Status)
	}

	// 4. Super-Admin: plan -> suscripción -> licencia
	planRes := authed.PostJSON("/api/v1/admin/planes", map[string]any{
		"nombre":          "Plan Clínica Pro E2E",
		"slug":            fmt.Sprintf("pro-e2e-%d", uniq),
		"precio":          2990.00,
		"limite_usuarios": 25,
	}).AssertCreated()
	var pl legacy.AdminPlan
	_ = json.Unmarshal([]byte(planRes.Body), &pl)
	planID = pl.ID

	_, _ = db.Exec(leg, `delete from public.suscripciones where tenant_id = ?`, tenant.ID)
	authed.PostJSON("/api/v1/admin/suscripciones", map[string]any{
		"tenant_id":             tenant.ID,
		"plan_id":               pl.ID,
		"ciclo":                 "mensual",
		"fecha_inicio":          "2026-12-01",
		"fecha_fin":             "2026-12-31",
		"precio_pactado":        2990.00,
		"renovacion_automatica": true,
	}).AssertCreated()

	authed.PostJSON("/api/v1/admin/licencias", map[string]any{
		"tenant_id":    tenant.ID,
		"modulo_id":    mod.ID,
		"fecha_inicio": "2026-12-01",
		"fecha_fin":    "2027-12-01",
	}).AssertCreated()
}
