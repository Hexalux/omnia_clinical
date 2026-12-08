package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/legacy"
	"app/models"
	"app/tests"
)

func TestPhase41ExpedienteAdvancedAndClinicalNotePolicy(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Clínica Expediente 4.1", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatal(err)
	}

	author := client.Create(factories.User)
	_ = model.Update(ctx, &author, db.Values{"tenant_id": tenant.ID, "role": "medico"})
	author, _ = model.Find[models.User](ctx, author.ID)
	grantFullAccess(ctx, tenant.ID, author.ID)

	otherDoctor := client.Create(factories.User)
	_ = model.Update(ctx, &otherDoctor, db.Values{"tenant_id": tenant.ID, "role": "admin"})
	otherDoctor, _ = model.Find[models.User](ctx, otherDoctor.ID)
	grantFullAccess(ctx, tenant.ID, otherDoctor.ID)

	seedLegacyTenantAndUser(t, ctx, tenant, author)
	seedLegacyTenantAndUser(t, ctx, tenant, otherDoctor)

	// 1. Create patient + note as author
	pat, err := legacy.CreatePatient(ctx, tenant.ID, legacy.CreatePatientInput{
		Nombres:         "Valeria",
		Apellidos:       "Mendoza Cruz",
		FechaNacimiento: "1992-05-10",
		Sexo:            "F",
	})
	if err != nil {
		t.Fatalf("CreatePatient failed: %v", err)
	}
	note, err := legacy.CreateClinicalNote(ctx, tenant.ID, author.ID, legacy.CreateNoteInput{
		PacienteID: pat.ID,
		TipoNota:   "evolucion",
		Contenido:  "Paciente estable sin datos de alarma.",
	})
	if err != nil {
		t.Fatalf("CreateClinicalNote failed: %v", err)
	}

	// 2. ClinicalNotePolicy: another user (even role=admin with expediente.sign) CANNOT update or sign author's note
	client.ActingAs(&otherDoctor).Patch(fmt.Sprintf("/expediente/notas/%d", note.ID), url.Values{
		"content": {"Intento de edición ajena"},
	}).AssertForbidden()

	client.ActingAs(&otherDoctor).Post(fmt.Sprintf("/expediente/notas/%d/firmar", note.ID), nil).AssertForbidden()

	// 3. Author CAN update and sign their own note, then otherDoctor STILL cannot amend it
	client.ActingAs(&author).Patch(fmt.Sprintf("/expediente/notas/%d", note.ID), url.Values{
		"content": {"Evolución actualizada por el autor."},
	}).AssertRedirect("/expediente")

	// 4. Patient detail, Antecedentes, Demografía NOM-024, Encuentros, Consentimientos, Signos Vitales
	patientURL := fmt.Sprintf("/expediente/pacientes/%d", pat.ID)
	client.ActingAs(&author).Get(patientURL).AssertStatus(http.StatusOK)

	client.ActingAs(&author).Put(patientURL+"/antecedentes", url.Values{
		"ahf":      {"Madre con DM2"},
		"app":      {"Apendicectomía 2015"},
		"alergias": {"Penicilina"},
	}).AssertRedirect(patientURL)

	ant, err := legacy.GetAntecedentes(ctx, tenant.ID, pat.ID)
	if err != nil || ant == nil || ant.Alergias == nil || *ant.Alergias != "Penicilina" {
		t.Fatalf("expected antecedentes persisted, got %+v err=%v", ant, err)
	}

	client.ActingAs(&author).Put(patientURL+"/demografia-nom024", url.Values{
		"primer_apellido":          {"Mendoza"},
		"segundo_apellido":         {"Cruz"},
		"entidad_residencia_clave": {"09"},
		"codigo_postal":            {"06600"},
		"derechohabiencia_clave":   {"01"},
	}).AssertRedirect(patientURL)

	det, err := legacy.GetPatientDetail(ctx, tenant.ID, pat.ID)
	if err != nil || det.CodigoPostal == nil || *det.CodigoPostal != "06600" {
		t.Fatalf("expected demografia NOM-024 persisted, got %+v err=%v", det, err)
	}

	client.ActingAs(&author).Post(patientURL+"/encuentros", url.Values{
		"tipo": {"consulta"},
	}).AssertRedirect(patientURL)

	client.ActingAs(&author).Post(patientURL+"/consentimientos", url.Values{
		"tipo":      {"consentimiento_informado"},
		"contenido": {"Autorizo procedimiento diagnóstico."},
		"firmar":    {"1"},
	}).AssertRedirect(patientURL)

	client.ActingAs(&author).Post(patientURL+"/signos-vitales", url.Values{
		"peso":                    {"64.5"},
		"talla":                   {"1.65"},
		"temperatura":             {"36.6"},
		"tension_arterial":        {"118/76"},
		"frecuencia_cardiaca":     {"72"},
		"frecuencia_respiratoria": {"16"},
	}).AssertRedirect(patientURL)

	signos, err := legacy.ListPatientSignosVitales(ctx, tenant.ID, pat.ID, 10)
	if err != nil || len(signos) != 1 {
		t.Fatalf("expected 1 signos_vitales row, got %d err=%v", len(signos), err)
	}

	// 5. CIE-10 search & printable clinical documents
	client.ActingAs(&author).GetJSON("/expediente/cie10?q=J00").AssertOK()
	client.ActingAs(&author).Get(fmt.Sprintf("/expediente/notas/%d/imprimir", note.ID)).AssertOK().AssertSee("Valeria Mendoza Cruz")
	client.ActingAs(&author).Get(patientURL + "/imprimir").AssertOK().AssertSee("Valeria Mendoza Cruz")

	// 6. Firma Avanzada: enroll certificate, sign note advanced, disable certificate, legal review
	client.ActingAs(&author).Get("/expediente/firma-avanzada").AssertStatus(http.StatusOK)

	client.ActingAs(&author).Post("/expediente/firma-avanzada/certificados", url.Values{
		"certificate": {"-----BEGIN CERTIFICATE-----\nTEST-CERT-NOM024\n-----END CERTIFICATE-----"},
		"private_key": {"-----BEGIN PRIVATE KEY-----\nTEST-SECRET-KEY\n-----END PRIVATE KEY-----"},
	}).AssertRedirect("/expediente/firma-avanzada")

	certs, err := legacy.ListCertificadosSafe(ctx, tenant.ID, author.ID)
	if err != nil || len(certs) != 1 {
		t.Fatalf("expected 1 certificate enrolled, got %d err=%v", len(certs), err)
	}

	client.ActingAs(&author).Post(fmt.Sprintf("/expediente/firma-avanzada/notas/%d", note.ID), url.Values{
		"certificado_id": {fmt.Sprintf("%d", certs[0].ID)},
	}).AssertRedirect("/expediente/firma-avanzada")

	firmas, err := legacy.ListFirmasAvanzadas(ctx, tenant.ID, 10)
	if err != nil || len(firmas) != 1 {
		t.Fatalf("expected 1 firma avanzada, got %d err=%v", len(firmas), err)
	}

	// Now that note is signed, otherDoctor still cannot amend it (403)
	client.ActingAs(&otherDoctor).Post(fmt.Sprintf("/expediente/notas/%d/enmienda", note.ID), url.Values{
		"content": {"Enmienda no autorizada"},
	}).AssertForbidden()

	// Disable certificate & record legal review
	client.ActingAs(&author).Post(fmt.Sprintf("/expediente/firma-avanzada/certificados/%d/deshabilitar", certs[0].ID), nil).
		AssertRedirect("/expediente/firma-avanzada")

	client.ActingAs(&author).Post("/expediente/firma-avanzada/revision-juridica", url.Values{
		"scope":      {"NOM-024-SSA3-2012"},
		"decision":   {"aprobada"},
		"evidence":   {"Dictamen jurídico favorable."},
		"valid_days": {"365"},
	}).AssertRedirect("/expediente/firma-avanzada")
}
