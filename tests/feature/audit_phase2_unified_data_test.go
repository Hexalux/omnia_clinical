package feature_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/legacy"
	"app/models"
	"app/security"
	"app/tests"
)

func TestAuditPhase2C1UnifiedWebAndAPIOnOmniaMedical(t *testing.T) {
	security.ResetRateLimiters()
	t.Cleanup(security.ResetRateLimiters)

	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Clínica Unificada C1", IsActive: true, Estado: "activo"}
	_ = model.Create(ctx, &tenant)
	hashed, _ := hash.Make(ctx, "Secret2026!")
	user := models.User{TenantID: &tenant.ID, Name: "Dra. Unificada", Email: "c1_unified@omnia.clinical", Role: "admin", Password: hashed}
	_ = model.Create(ctx, &user)

	grantFullAccess(ctx, tenant.ID, user.ID)
	seedLegacyTenantAndUser(t, ctx, tenant, user)

	webClient := client.ActingAs(&user)

	tokRes := client.PostJSON("/api/v1/auth/tokens", map[string]any{
		"email": "c1_unified@omnia.clinical", "password": "Secret2026!", "device_name": "c1-api", "scopes": allAPIScopes,
	}).AssertCreated()
	var tok struct {
		AccessToken string `json:"access_token"`
	}
	_ = json.Unmarshal([]byte(tokRes.Body), &tok)
	apiClient := client.WithToken(tok.AccessToken)

	// 1. Patient created via Web /expediente/pacientes MUST appear in API /api/v1/clinico/pacientes (no split-brain!)
	webClient.Post("/expediente/pacientes", url.Values{
		"full_name": {"Valeria Mendoza C1"},
		"curp":      {"MEVA920410MDFRRL01"},
	}).AssertRedirect("/expediente")

	patAPI := apiClient.GetJSON("/api/v1/clinico/pacientes?q=Valeria").AssertOK()
	if !strings.Contains(patAPI.Body, "Valeria") || strings.Contains(patAPI.Body, "MEVA920410MDFRRL01") {
		t.Fatalf("expected patient in omnia_medical API without plain CURP, got: %s", patAPI.Body)
	}
	var patList struct {
		Items []legacy.PatientSummary `json:"items"`
	}
	_ = json.Unmarshal([]byte(patAPI.Body), &patList)
	if len(patList.Items) == 0 {
		t.Fatalf("patient created on web was NOT found in omnia_medical API")
	}
	patID := patList.Items[0].ID

	// 2. Note created & signed on Web MUST be immutable (409 on edit) and visible in API
	webClient.Post("/expediente/notas", url.Values{
		"patient_id": {fmt.Sprintf("%d", patID)},
		"note_type":  {"evolucion"},
		"content":    {"Nota unificada en omnia_medical"},
	}).AssertRedirect("/expediente")

	notesAPI := apiClient.GetJSON(fmt.Sprintf("/api/v1/clinico/notas?paciente_id=%d", patID)).AssertOK()
	var noteList struct {
		Items []legacy.ClinicalNoteRecord `json:"items"`
	}
	_ = json.Unmarshal([]byte(notesAPI.Body), &noteList)
	if len(noteList.Items) == 0 {
		t.Fatalf("note created on web was NOT found in omnia_medical API")
	}
	noteID := noteList.Items[0].ID

	webClient.Post(fmt.Sprintf("/expediente/notas/%d/firmar", noteID), nil).AssertRedirect("/expediente")
	editSigned := webClient.Patch(fmt.Sprintf("/expediente/notas/%d", noteID), url.Values{"content": {"Intento mutar"}})
	if editSigned.Status != http.StatusConflict {
		t.Fatalf("expected 409 Conflict editing signed note, got %d", editSigned.Status)
	}

	// 3. Appointment created on Web /agenda MUST appear in API /api/v1/clinico/agenda/citas
	webClient.Post("/agenda", url.Values{
		"patient_name": {"Valeria Mendoza C1"},
		"starts_at":    {"2026-12-15T10:00"},
		"duration_min": {"30"},
		"reason":       {"Seguimiento C1"},
	}).AssertRedirect("/agenda")
	agAPI := apiClient.GetJSON("/api/v1/clinico/agenda/citas").AssertOK()
	if !strings.Contains(agAPI.Body, "Seguimiento C1") {
		t.Fatalf("appointment created on web was NOT found in omnia_medical API: %s", agAPI.Body)
	}

	// 4. Medication created on Web /farmacia/productos MUST appear in API /api/v1/abasto/medicamentos
	webClient.Post("/farmacia/productos", url.Values{
		"sku":              {"AMOX-500"},
		"name":             {"Amoxicilina 500mg C1"},
		"unit_price_cents": {"12500"},
	}).AssertRedirect("/farmacia")
	medAPI := apiClient.GetJSON("/api/v1/abasto/medicamentos?q=Amoxicilina").AssertOK()
	if !strings.Contains(medAPI.Body, "Amoxicilina 500mg C1") {
		t.Fatalf("medication created on web was NOT found in omnia_medical API: %s", medAPI.Body)
	}

	// 5. CSD + CFDI created on Web /facturacion MUST appear in API /api/v1/facturacion/*
	webClient.Post("/facturacion/perfil", url.Values{
		"rfc":         {"OAM261208ABC"},
		"legal_name":  {"Clinica Unificada SA de CV"},
		"tax_regime":  {"601"},
		"postal_code": {"44100"},
	}).AssertRedirect("/facturacion")
	webClient.Post("/facturacion/cfdi", url.Values{
		"receptor_rfc":    {"XAXX010101000"},
		"receptor_name":   {"PUBLICO EN GENERAL"},
		"receptor_zip":    {"44100"},
		"receptor_regime": {"616"},
		"uso_cfdi":        {"S01"},
		"description":     {"Consulta médica C1"},
		"subtotal_cents":  {"100000"},
		"tax_cents":       {"16000"},
	}).AssertRedirect("/facturacion")
	cfdiAPI := apiClient.GetJSON("/api/v1/facturacion/comprobantes").AssertOK()
	if !strings.Contains(cfdiAPI.Body, "XAXX010101000") {
		t.Fatalf("CFDI created on web was NOT found in omnia_medical API: %s", cfdiAPI.Body)
	}

	// 6. Paginated web indexes render cleanly with ?page=1&per_page=10
	webClient.Get("/expediente?page=1&per_page=10").AssertOK()
	webClient.Get("/agenda?page=1&per_page=10").AssertOK()
	webClient.Get("/farmacia?page=1&per_page=10").AssertOK()
	webClient.Get("/facturacion?page=1&per_page=10").AssertOK()
	webClient.Get("/catalogos?page=1&per_page=10").AssertOK()
}
