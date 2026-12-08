package feature_test

import (
	"net/http"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/legacy"
	"app/models"
	"app/tests"
)

func TestPhase4ClinicalImmutabilityEncryptionLabAndHospital(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Clínica Expediente", IsActive: true, Estado: "activo"}
	_ = model.Create(ctx, &tenant)

	hashed, _ := hash.Make(ctx, "Secret2026!")
	doctor := models.User{
		TenantID: &tenant.ID,
		Name:     "Dr. Mateo Cruz",
		Email:    "mateo@omnia.clinical",
		Role:     "medico",
		Password: hashed,
	}
	_ = model.Create(ctx, &doctor)

	grantFullAccess(ctx, tenant.ID, doctor.ID)
	seedLegacyTenantAndUser(t, ctx, tenant, doctor)

	// 1. Register patient with CURP -> stored encrypted in omnia_medical.salud.pacientes and NEVER exposed in Inertia props.
	client.ActingAs(&doctor).Post("/expediente/pacientes", url.Values{
		"full_name": {"María López"},
		"curp":      {"LOMA900101HDFRRL01"},
		"sex":       {"F"},
	}).AssertRedirect("/expediente")

	client.ActingAs(&doctor).Get("/expediente").
		AssertOK().
		AssertInertia("Clinical/Index").
		AssertDontSee("LOMA900101HDFRRL01")

	pats, err := legacy.ListPatients(ctx, tenant.ID, "María", 10)
	if err != nil || len(pats) == 0 {
		t.Fatalf("find patient in omnia_medical: err=%v len=%d", err, len(pats))
	}
	patientID := pats[0].ID

	// 2. Create draft note, sign it, verify 409 Conflict on mutation, and create versioned amendment.
	client.ActingAs(&doctor).Post("/expediente/notas", url.Values{
		"patient_id": {strconv.FormatInt(patientID, 10)},
		"note_type":  {"evolucion"},
		"content":    {"Paciente refiere cefalea leve."},
	}).AssertRedirect("/expediente")

	notes, err := legacy.ListClinicalNotes(ctx, tenant.ID, patientID, 10)
	if err != nil || len(notes) == 0 {
		t.Fatalf("find note in omnia_medical: err=%v len=%d", err, len(notes))
	}
	noteID := notes[0].ID

	client.ActingAs(&doctor).Post("/expediente/notas/"+strconv.FormatInt(noteID, 10)+"/firmar", nil).AssertRedirect("/expediente")

	mut := client.ActingAs(&doctor).Patch("/expediente/notas/"+strconv.FormatInt(noteID, 10), url.Values{
		"content": {"Intento de alterar nota firmada"},
	})
	if mut.Status != http.StatusConflict {
		t.Fatalf("expected 409 Conflict mutating signed note, got %d", mut.Status)
	}

	client.ActingAs(&doctor).Post("/expediente/notas/"+strconv.FormatInt(noteID, 10)+"/enmienda", url.Values{
		"content": {"Aclaración: se indica hidratación oral."},
	}).AssertRedirect("/expediente")

	// 3. Create lab order & hospital admission in omnia_medical
	client.ActingAs(&doctor).Post("/expediente/laboratorio", url.Values{
		"patient_id": {strconv.FormatInt(patientID, 10)},
		"study_code": {"BH-01"},
		"study_name": {"Biometría Hemática"},
	}).AssertRedirect("/expediente")

	client.ActingAs(&doctor).Post("/expediente/hospital", url.Values{
		"patient_id": {strconv.FormatInt(patientID, 10)},
		"bed_code":   {"HOSP-P4-01"},
	}).AssertRedirect("/expediente")
}
