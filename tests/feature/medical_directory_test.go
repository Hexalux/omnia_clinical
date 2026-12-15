package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/tests"
)

func TestMedicalDirectoryPlanEligibilityConsentAndRevocation(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	// Find consultorio-esencial and hospital-completo plan IDs
	type pRow struct {
		ID int64 `db:"id"`
	}
	esencial, err := db.SelectOne[pRow](ctx, `select id from public.planes where slug = 'consultorio-esencial' limit 1`)
	if err != nil {
		t.Fatalf("expected consultorio-esencial plan to exist: %v", err)
	}
	hospital, err := db.SelectOne[pRow](ctx, `select id from public.planes where slug = 'hospital-completo' limit 1`)
	if err != nil {
		t.Fatalf("expected hospital-completo plan to exist: %v", err)
	}

	tEligible := models.Tenant{Name: "Consultorio Elegible", IsActive: true, Estado: "activo"}
	_ = model.Create(ctx, &tEligible)
	_, _ = db.Exec(ctx, `update public.tenants set plan_id = ? where id = ?`, esencial.ID, tEligible.ID)

	tHospital := models.Tenant{Name: "Hospital No Elegible", IsActive: true, Estado: "activo"}
	_ = model.Create(ctx, &tHospital)
	_, _ = db.Exec(ctx, `update public.tenants set plan_id = ? where id = ?`, hospital.ID, tHospital.ID)

	hashed, _ := hash.Make(ctx, "Secret2026!")
	doc1 := models.User{TenantID: &tEligible.ID, Name: "Dra. Laura Díaz", Email: "laura.dir@clinica.mx", Role: "tenant_admin", Password: hashed}
	doc2 := models.User{TenantID: &tHospital.ID, Name: "Dr. Hospital", Email: "hosp.dir@clinica.mx", Role: "tenant_admin", Password: hashed}
	_ = model.Create(ctx, &doc1)
	_ = model.Create(ctx, &doc2)

	// 1. Hospital plan MUST be rejected (only first 2 plans are eligible)
	if _, err := actions.PublishDoctorDirectoryProfile(ctx, actions.PublishDirectoryInput{
		TenantID:           tHospital.ID,
		UserID:             doc2.ID,
		DisplayName:        doc2.Name,
		Specialty:          "Cirugía",
		AcceptLegalConsent: true,
	}); err == nil {
		t.Fatalf("expected hospital-completo tenant to be ineligible for Medical Directory")
	}

	// 2. Without legal consent MUST be rejected
	if _, err := actions.PublishDoctorDirectoryProfile(ctx, actions.PublishDirectoryInput{
		TenantID:           tEligible.ID,
		UserID:             doc1.ID,
		DisplayName:        doc1.Name,
		Specialty:          "Ginecología y Obstetricia",
		AcceptLegalConsent: false,
	}); err == nil {
		t.Fatalf("expected publishing without legal consent to fail")
	}

	// 3. With legal consent on eligible plan succeeds and appears publicly
	prof, err := actions.PublishDoctorDirectoryProfile(ctx, actions.PublishDirectoryInput{
		TenantID:           tEligible.ID,
		UserID:             doc1.ID,
		DisplayName:        doc1.Name,
		Specialty:          "Ginecología y Obstetricia",
		Cedula:             "11223344",
		City:               "Tuxtla Gutiérrez",
		AcceptLegalConsent: true,
		IPAddress:          "127.0.0.1",
	})
	if err != nil || !prof.IsPublished || prof.PublicCode == "" {
		t.Fatalf("expected published directory profile, got prof=%+v err=%v", prof, err)
	}
	if _, err := actions.FindPublicDirectoryProfileByCode(ctx, prof.PublicCode); err != nil {
		t.Fatalf("expected public lookup by code %q to succeed: %v", prof.PublicCode, err)
	}

	// 4. Revoking consent removes profile immediately from public directory
	if err := actions.RevokeDoctorDirectoryConsent(ctx, tEligible.ID, doc1.ID); err != nil {
		t.Fatalf("RevokeDoctorDirectoryConsent failed: %v", err)
	}
	if _, err := actions.FindPublicDirectoryProfileByCode(ctx, prof.PublicCode); err == nil {
		t.Fatalf("expected revoked profile to no longer be publicly visible")
	}
}
