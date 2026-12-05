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

	// 1. Regular clinic user can access /certificacion, /hospital, /finanzas, /compras, but NOT /admin (403)
	doctor := models.User{TenantID: &tenant.ID, Name: "Dr. UI", Email: "ui_doc@omnia.clinical", Role: "doctor", Password: hashed}
	_ = model.Create(ctx, &doctor)
	docClient := client.ActingAs(&doctor)

	docClient.Get("/certificacion").AssertOK()
	docClient.Get("/hospital").AssertOK()
	docClient.Get("/finanzas").AssertOK()
	docClient.Get("/compras").AssertOK()
	docClient.Get("/admin").AssertForbidden()

	// 2. Super-Admin can access /admin (200 OK)
	super := models.User{TenantID: &tenant.ID, Name: "Super UI", Email: "ui_super@omnia.clinical", Role: "superadmin", Password: hashed}
	_ = model.Create(ctx, &super)
	client.ActingAs(&super).Get("/admin").AssertOK()
}
