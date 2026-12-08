package feature_test

import (
	"testing"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestFrontendInertiaPagesRenderForClinicAndSuperAdmin(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Clínica Frontend", IsActive: true, Estado: "activo"}
	_ = model.Create(ctx, &tenant)
	hashed, _ := hash.Make(ctx, "Secret2026!")

	// 1. User WITHOUT module licenses MUST receive 403 Forbidden on protected modules
	unlicensed := models.User{TenantID: &tenant.ID, Name: "Sin Licencia", Email: "unlic@omnia.clinical", Role: "doctor", Password: hashed}
	_ = model.Create(ctx, &unlicensed)
	unlicClient := client.ActingAs(&unlicensed)
	unlicClient.Get("/certificacion").AssertForbidden()
	unlicClient.Get("/hospital").AssertForbidden()
	unlicClient.Get("/finanzas").AssertForbidden()
	unlicClient.Get("/compras").AssertForbidden()
	unlicClient.Get("/admin").AssertForbidden()

	// 2. Grant module licenses & permissions -> regular doctor gets 200 OK on clinic modules, still 403 on /admin
	for _, modKey := range []string{"expediente", "farmacia", "facturacion"} {
		m := models.TenantModule{TenantID: tenant.ID, ModuleKey: modKey, Enabled: true}
		_ = model.Create(ctx, &m)
	}
	for _, perm := range []string{"expediente.read", "farmacia.read", "finanzas.read", "facturacion.read"} {
		p := models.UserPermission{UserID: unlicensed.ID, Permission: perm}
		_ = model.Create(ctx, &p)
	}
	unlicClient.Get("/certificacion").AssertOK()
	unlicClient.Get("/hospital").AssertOK()
	unlicClient.Get("/finanzas").AssertOK()
	unlicClient.Get("/compras").AssertOK()
	unlicClient.Get("/admin").AssertForbidden()

	// 3. Super-Admin can access /admin (200 OK)
	super := models.User{TenantID: &tenant.ID, Name: "Super UI", Email: "ui_super@omnia.clinical", Role: "superadmin", Password: hashed}
	_ = model.Create(ctx, &super)
	client.ActingAs(&super).Get("/admin").AssertOK()
}
