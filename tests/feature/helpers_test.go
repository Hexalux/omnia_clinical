package feature_test

import (
	"context"

	"go.laravel.com/model"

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
