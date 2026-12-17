package feature_test

import (
	"errors"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/actions"
	"app/legacy"
	"app/models"
	"app/tests"
)

func TestConsentRoutesRequireExpedientePermissions(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	suffix := strconv.FormatInt(time.Now().UnixNano(), 36)

	tenant := models.Tenant{Name: "Clínica Permisos Cartas " + suffix, IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatalf("create tenant: %v", err)
	}
	hashed, _ := hash.Make(ctx, "Secret2026!")
	sinPermisos := models.User{TenantID: &tenant.ID, Name: "Sin Permisos", Email: "sin.permisos." + suffix + "@omnia.mx", Role: "recepcionista", Password: hashed}
	if err := model.Create(ctx, &sinPermisos); err != nil {
		t.Fatalf("create user: %v", err)
	}

	authed := client.ActingAs(&sinPermisos)
	authed.Get("/consentimientos").AssertForbidden()
	authed.Get("/consentimientos/1/imprimir").AssertForbidden()
	if res := authed.PostJSON("/consentimientos", map[string]any{"paciente_id": 1}); res.Status != 403 {
		t.Fatalf("store without expediente.write: want 403, got %d", res.Status)
	}
	if res := authed.PostJSON("/consentimientos/1/revocar", map[string]any{"motivo": "x"}); res.Status != 403 {
		t.Fatalf("revoke without expediente.write: want 403, got %d", res.Status)
	}
}

func TestAdmissionScheduleRejectsPatientFromAnotherClinic(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	suffix := strconv.FormatInt(time.Now().UnixNano(), 36)

	owner, err := legacy.CreateAdminTenant(ctx, legacy.CreateAdminTenantInput{Name: "Clínica Dueña " + suffix, Email: "duena-" + suffix + "@clinica.mx"})
	if err != nil {
		t.Fatalf("create owner tenant: %v", err)
	}
	other, err := legacy.CreateAdminTenant(ctx, legacy.CreateAdminTenantInput{Name: "Clínica Ajena " + suffix, Email: "ajena-" + suffix + "@clinica.mx"})
	if err != nil {
		t.Fatalf("create other tenant: %v", err)
	}
	pat, err := legacy.CreatePatient(ctx, owner.ID, legacy.CreatePatientInput{
		Nombres: "Paciente", Apellidos: "Ajeno", Sexo: "M", FechaNacimiento: "1985-03-02",
	})
	if err != nil {
		t.Fatalf("create patient: %v", err)
	}

	_, err = actions.CreateAdmissionSchedule(ctx, actions.CreateAdmissionScheduleInput{
		TenantID:           other.ID,
		PacienteID:         pat.ID,
		DiagnosticoIngreso: "Observación",
	})
	if !errors.Is(err, legacy.ErrPatientNotInTenant) {
		t.Fatalf("scheduling a patient from another clinic: want ErrPatientNotInTenant, got %v", err)
	}

	// The same request from the patient's own clinic succeeds.
	if _, err := actions.CreateAdmissionSchedule(ctx, actions.CreateAdmissionScheduleInput{
		TenantID:           owner.ID,
		PacienteID:         pat.ID,
		DiagnosticoIngreso: "Observación",
	}); err != nil {
		t.Fatalf("scheduling a patient in their own clinic: %v", err)
	}
}

func TestAdmitHospitalPatientRejectsPatientFromAnotherClinic(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	suffix := strconv.FormatInt(time.Now().UnixNano(), 36)

	owner, err := legacy.CreateAdminTenant(ctx, legacy.CreateAdminTenantInput{Name: "Clínica Paciente " + suffix, Email: "paciente-" + suffix + "@clinica.mx"})
	if err != nil {
		t.Fatalf("create owner tenant: %v", err)
	}
	other, err := legacy.CreateAdminTenant(ctx, legacy.CreateAdminTenantInput{Name: "Clínica Cama " + suffix, Email: "cama-" + suffix + "@clinica.mx"})
	if err != nil {
		t.Fatalf("create other tenant: %v", err)
	}
	pat, err := legacy.CreatePatient(ctx, owner.ID, legacy.CreatePatientInput{
		Nombres: "Paciente", Apellidos: "Ajeno", Sexo: "F", FechaNacimiento: "1990-01-02",
	})
	if err != nil {
		t.Fatalf("create patient: %v", err)
	}
	bed, err := legacy.CreateHospitalBed(ctx, other.ID, legacy.CreateHospitalBedInput{Area: "Piso 1", Codigo: "X-" + suffix})
	if err != nil {
		t.Fatalf("create bed: %v", err)
	}
	if _, err := legacy.AdmitHospitalPatient(ctx, other.ID, legacy.CreateHospitalAdmissionInput{PacienteID: pat.ID, CamaID: bed.ID}); !errors.Is(err, legacy.ErrPatientNotInTenant) {
		t.Fatalf("expected ErrPatientNotInTenant, got %v", err)
	}
}
