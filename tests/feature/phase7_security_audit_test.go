package feature_test

import (
	"net/http"
	"net/url"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestPhase7CrossTenantIsolationAuditAcrossAllModules(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	tenantA := models.Tenant{Name: "Clínica Alpha", IsActive: true, Estado: "activo"}
	tenantB := models.Tenant{Name: "Clínica Beta", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenantA); err != nil {
		t.Fatalf("create tenantA: %v", err)
	}
	if err := model.Create(ctx, &tenantB); err != nil {
		t.Fatalf("create tenantB: %v", err)
	}

	hashed, _ := hash.Make(ctx, "Secret2026!")
	userB := models.User{
		TenantID: &tenantB.ID,
		Name:     "Dr. Beta",
		Email:    "beta@omnia.clinical",
		Role:     "admin",
		Password: hashed,
	}
	if err := model.Create(ctx, &userB); err != nil {
		t.Fatalf("create userB: %v", err)
	}

	for _, mod := range []string{"agenda", "expediente", "farmacia", "facturacion"} {
		_ = model.Create(ctx, &models.TenantModule{TenantID: tenantB.ID, ModuleKey: mod, Enabled: true})
	}
	for _, perm := range []string{"agenda.read", "expediente.read", "farmacia.read", "facturacion.create"} {
		_ = model.Create(ctx, &models.UserPermission{UserID: userB.ID, Permission: perm})
	}

	// Seed sensitive data exclusively in Tenant A
	apptA := models.Appointment{
		TenantID:    tenantA.ID,
		PatientName: "Paciente Confidencial Alpha",
		StartsAt:    time.Now().UTC().Add(time.Hour),
		EndsAt:      time.Now().UTC().Add(90 * time.Minute),
		Status:      "scheduled",
	}
	_ = model.Create(ctx, &apptA)

	patientA := models.Patient{TenantID: tenantA.ID, FullName: "Paciente Expediente Alpha"}
	_ = model.Create(ctx, &patientA)

	noteA := models.ClinicalNote{
		TenantID:     tenantA.ID,
		PatientID:    patientA.ID,
		AuthorUserID: userB.ID,
		NoteType:     "evolucion",
		Content:      "Diagnóstico confidencial de Clínica Alpha",
		Version:      1,
	}
	_ = model.Create(ctx, &noteA)

	// User B must NEVER see Tenant A data in any Inertia view
	client.ActingAs(&userB).Get("/agenda").AssertOK().AssertDontSee("Paciente Confidencial Alpha")
	client.ActingAs(&userB).Get("/expediente").AssertOK().AssertDontSee("Paciente Expediente Alpha").AssertDontSee("Diagnóstico confidencial de Clínica Alpha")

	// User B attempting direct IDOR mutation against Tenant A resources gets 404 (does not reveal existence)
	client.ActingAs(&userB).Patch("/agenda/"+strconv.FormatInt(apptA.ID, 10), url.Values{
		"status": {"cancelled"},
	}).AssertStatus(http.StatusNotFound)

	client.ActingAs(&userB).Post("/expediente/notas/"+strconv.FormatInt(noteA.ID, 10)+"/firmar", nil).
		AssertStatus(http.StatusNotFound)
}
