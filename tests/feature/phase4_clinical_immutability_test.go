package feature_test

import (
	"net/http"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestPhase4ClinicalImmutabilityEncryptionLabAndHospital(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Hospital Omnia", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatalf("create tenant: %v", err)
	}

	hashed, _ := hash.Make(ctx, "Secret2026!")
	doctor := models.User{
		TenantID: &tenant.ID,
		Name:     "Dr. Mateo Cruz",
		Email:    "mateo@omnia.clinical",
		Role:     "medico",
		Password: hashed,
	}
	if err := model.Create(ctx, &doctor); err != nil {
		t.Fatalf("create doctor: %v", err)
	}

	_ = model.Create(ctx, &models.TenantModule{TenantID: tenant.ID, ModuleKey: "expediente", Enabled: true})
	_ = model.Create(ctx, &models.UserPermission{UserID: doctor.ID, Permission: "expediente.read"})
	_ = model.Create(ctx, &models.UserPermission{UserID: doctor.ID, Permission: "expediente.write"})
	_ = model.Create(ctx, &models.UserPermission{UserID: doctor.ID, Permission: "expediente.sign"})

	// 1. Register patient with CURP -> stored encrypted and NEVER exposed in Inertia props.
	client.ActingAs(&doctor).Post("/expediente/pacientes", url.Values{
		"full_name": {"María López"},
		"curp":      {"LOMA900101HDFRRL01"},
		"allergies": {"Penicilina"},
	}).AssertRedirect("/expediente")

	client.ActingAs(&doctor).Get("/expediente").
		AssertOK().
		AssertInertia("Clinical/Index").
		AssertDontSee("LOMA900101HDFRRL01")

	patient, err := model.Query[models.Patient]().WhereEq("tenant_id", tenant.ID).First(ctx)
	if err != nil {
		t.Fatalf("find patient: %v", err)
	}
	if patient.CURPEncrypted == nil || *patient.CURPEncrypted == "LOMA900101HDFRRL01" {
		t.Fatalf("expected CURP to be encrypted at rest")
	}

	// 2. Create draft note -> edit draft allowed -> sign note -> edit signed note MUST FAIL with 409.
	client.ActingAs(&doctor).Post("/expediente/notas", url.Values{
		"patient_id": {strconv.FormatInt(patient.ID, 10)},
		"note_type":  {"evolucion"},
		"content":    {"Paciente estable, signos vitales normales."},
	}).AssertRedirect("/expediente")

	note, err := model.Query[models.ClinicalNote]().WhereEq("tenant_id", tenant.ID).First(ctx)
	if err != nil {
		t.Fatalf("find note: %v", err)
	}

	client.ActingAs(&doctor).Patch("/expediente/notas/"+strconv.FormatInt(note.ID, 10), url.Values{
		"content": {"Paciente estable, TA 120/80."},
	}).AssertRedirect("/expediente")

	client.ActingAs(&doctor).Post("/expediente/notas/"+strconv.FormatInt(note.ID, 10)+"/firmar", nil).
		AssertRedirect("/expediente")

	// Attempt to mutate signed note -> strictly blocked (409 Conflict).
	client.ActingAs(&doctor).Patch("/expediente/notas/"+strconv.FormatInt(note.ID, 10), url.Values{
		"content": {"Intento de alteración ilegal"},
	}).AssertStatus(http.StatusConflict)

	// 3. Create versioned amendment (v2 referencing original signed note).
	client.ActingAs(&doctor).Post("/expediente/notas/"+strconv.FormatInt(note.ID, 10)+"/enmienda", url.Values{
		"content": {"Aclaración: se ajusta dosis de analgésico."},
	}).AssertRedirect("/expediente")

	notes, err := model.Query[models.ClinicalNote]().WhereEq("tenant_id", tenant.ID).OrderBy("id").Get(ctx)
	if err != nil || len(notes) != 2 {
		t.Fatalf("expected 2 clinical notes (original + v2 amendment), got %d (err=%v)", len(notes), err)
	}
	if notes[1].Version != 2 || notes[1].AmendmentOfID == nil || *notes[1].AmendmentOfID != notes[0].ID {
		t.Fatalf("expected v2 amendment referencing note %d, got %+v", notes[0].ID, notes[1])
	}

	// 4. Lab order & Hospital admission
	client.ActingAs(&doctor).Post("/expediente/laboratorio", url.Values{
		"patient_id": {strconv.FormatInt(patient.ID, 10)},
		"study_code": {"BH-01"},
		"study_name": {"Biometría Hemática Completa"},
	}).AssertRedirect("/expediente")

	client.ActingAs(&doctor).Post("/expediente/hospital", url.Values{
		"patient_id": {strconv.FormatInt(patient.ID, 10)},
		"bed_code":   {"HAB-204"},
		"diagnosis":  {"Observación postoperatoria"},
	}).AssertRedirect("/expediente")
}
