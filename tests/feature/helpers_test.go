package feature_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/legacy"
	"app/models"
)

var allModuleKeys = []string{"seguridad", "integracion", "agenda", "expediente", "farmacia", "facturacion"}

var allPermissionKeys = []string{
	"seguridad.manage",
	"agenda.read", "agenda.write",
	"expediente.read", "expediente.write", "expediente.sign",
	"hospital.write", "hospital.discharge",
	"farmacia.read", "farmacia.write", "compras.receive",
	"facturacion.read", "facturacion.create", "facturacion.stamp", "facturacion.cancel",
	"finanzas.read", "finanzas.write", "nomina.approve",
	"asistencia.write", "integracion.send",
}

var allAPIScopes = []string{
	"api:read",
	"catalogos:read",
	"asistencia:write",
	"clinico:read", "clinico:write", "clinico:sign",
	"certificacion:read", "certificacion:write",
	"abasto:read", "abasto:write", "compras:receive",
	"finanzas:read", "finanzas:write", "nomina:approve",
	"facturacion:read", "facturacion:stamp", "facturacion:cancel",
	"seguridad:manage",
}

func grantFullAccess(ctx context.Context, tenantID, userID int64) {
	for _, mod := range allModuleKeys {
		m := models.TenantModule{TenantID: tenantID, ModuleKey: mod, Enabled: true}
		_ = model.Create(ctx, &m)
	}
	for _, perm := range allPermissionKeys {
		p := models.UserPermission{UserID: userID, Permission: perm}
		_ = model.Create(ctx, &p)
	}
}

func seedLegacyTenantAndUser(t *testing.T, ctx context.Context, tenant models.Tenant, user models.User) {
	t.Helper()
	leg := legacy.Conn(ctx)
	uniq := time.Now().UnixNano() % 1000000
	_, err := db.Exec(leg,
		`insert into public.tenants (id, name, email, is_active, estado, created_at, updated_at)
		 values (?, ?, ?, true, 'activo', now(), now()) on conflict (id) do nothing`,
		tenant.ID, tenant.Name, fmt.Sprintf("leg_t_%d_%d@omnia.clinical", tenant.ID, uniq),
	)
	if err != nil {
		t.Fatalf("seedLegacyTenantAndUser tenant: %v", err)
	}
	_, _ = db.Exec(leg, `select setval(pg_get_serial_sequence('public.tenants','id'), coalesce((select max(id) from public.tenants), 1))`)
	_, err = db.Exec(leg,
		`insert into public.users (id, tenant_id, name, email, password, created_at, updated_at)
		 values (?, ?, ?, ?, ?, now(), now()) on conflict (id) do nothing`,
		user.ID, tenant.ID, user.Name, fmt.Sprintf("leg_u_%d_%d@omnia.clinical", user.ID, uniq), user.Password,
	)
	if err != nil {
		t.Fatalf("seedLegacyTenantAndUser user: %v", err)
	}
	_, _ = db.Exec(leg, `select setval(pg_get_serial_sequence('public.users','id'), coalesce((select max(id) from public.users), 1))`)

	t.Cleanup(func() {
		_, _ = db.Exec(leg, `delete from public.rrhh_asistencias where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.liquidaciones_honorarios where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.cotizaciones where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.compras_ordenes where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.compras_proveedores where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.pos_ventas where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.pos_turnos where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from public.sucursales where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.cobros where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from public.nomina_documentos where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from public.nomina_corridas where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from public.nomina_periodos where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from public.rrhh_incapacidades where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from public.rrhh_permisos where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from public.rrhh_cuentas_bancarias where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from public.rrhh_contratos where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from public.rrhh_empleados where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from public.rrhh_puestos where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from public.rrhh_departamentos where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from public.facturacion_comprobantes where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from public.facturacion_csd where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from public.articulos_generales where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.receta_cierres where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.receta_entregas where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.receta_solicitudes where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.farmacia_solicitud_partidas where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.farmacia_solicitudes where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.farmacia_movimientos where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.lotes_medicamentos where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.farmacia_almacenes where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.medicamentos where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.agenda_citas where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.lab_muestras where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.lab_orden_partidas where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.lab_convenios where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.lab_proveedores where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.lab_estudios where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.lab_ordenes where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from public.cuenta_pagos where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from public.cuenta_movimientos where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from public.cuentas_paciente where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from public.hospital_traslados where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.hospital_cuidados where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.interconsultas where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from public.quirofano_casos where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from public.urgencias_episodios where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from public.hospital_admisiones where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from public.hospital_camas where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.firmas_avanzadas where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.certificados_profesionales where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.revisiones_juridicas where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.consentimientos where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.signos_vitales where paciente_id in (select id from salud.pacientes where tenant_id = ?)`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.consultas where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.medicos where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.antecedentes where paciente_id in (select id from salud.pacientes where tenant_id = ?)`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.enmiendas_clinicas where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.notas_clinicas where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.encuentros_clinicos where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from salud.pacientes where tenant_id = ?`, tenant.ID)
		_, _ = db.Exec(leg, `delete from public.users where id = ?`, user.ID)
		_, _ = db.Exec(leg, `delete from public.tenants where id = ?`, tenant.ID)
	})
}
