package feature_test

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestBlock5BillingHexaFactComplementsAndClinicalPDF(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Clínica Bloque 5", IsActive: true, Estado: "activo"}
	_ = model.Create(ctx, &tenant)
	hashed, _ := hash.Make(ctx, "Secret2026!")
	user := models.User{TenantID: &tenant.ID, Name: "Admin B5", Email: "b5@omnia.clinical", Role: "admin", Password: hashed}
	_ = model.Create(ctx, &user)
	grantFullAccess(ctx, tenant.ID, user.ID)

	tokRes := client.PostJSON("/api/v1/auth/tokens", map[string]any{
		"email": "b5@omnia.clinical", "password": "Secret2026!", "device_name": "b5", "scopes": []string{"facturacion:read", "facturacion:stamp", "facturacion:cancel", "clinico:read"},
	}).AssertCreated()
	var tok struct {
		AccessToken string `json:"access_token"`
	}
	_ = json.Unmarshal([]byte(tokRes.Body), &tok)
	authed := client.WithToken(tok.AccessToken)

	// 1. Real omnia_medical billing & CSD queries (verify secrets never leak)
	authed.GetJSON("/api/v1/facturacion/comprobantes").AssertOK()
	csdRes := authed.GetJSON("/api/v1/facturacion/csd").AssertOK()
	for _, secretField := range []string{"llave_privada_pem", "password_cifrado"} {
		if strings.Contains(strings.ToLower(csdRes.Body), secretField) {
			t.Fatalf("CSD secret field %s leaked!", secretField)
		}
	}

	// 2. Simulation PAC stamping with REP 2.0 (pagos) complement
	t.Setenv("PAC_MODE", "simulation")
	stampRes := authed.PostJSON("/api/v1/facturacion/timbrar", map[string]any{
		"idempotency_key":  "idem-b5-pagos-1",
		"document_type":    "P",
		"tipo_complemento": "pagos",
		"complemento_data": map[string]any{"fecha_pago": "2026-12-05T12:00:00", "monto": 1500.00},
		"xml_sellado":      `<cfdi:Comprobante Version="4.0" TipoDeComprobante="P"/>`,
		"receiver_rfc":     "XAXX010101000",
		"receiver_name":    "PUBLICO EN GENERAL",
		"total":            0,
	}).AssertOK()
	if !strings.Contains(stampRes.Body, `"uuid_sat"`) || !strings.Contains(stampRes.Body, `"pagos"`) {
		t.Fatalf("unexpected simulation stamp response: %s", stampRes.Body)
	}

	// 3. Real HTTP HexaFact PAC adapter test (via local httptest.Server) with carta_porte
	mockPAC := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v4/cfdi/stamp" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"uuid_sat":"11111111-2222-3333-4444-555555555555","no_certificado_sat":"00001000000504465028","fecha_timbrado":"2026-12-05T18:00:00Z","sello_sat":"HEXAFACT_SEAL","xml_timbrado":"<cfdi:Comprobante/>","remote_draft_id":"hf-99"}`))
			return
		}
		if r.URL.Path == "/api/v4/cfdi/cancel" {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"status":"cancelled"}`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer mockPAC.Close()

	t.Setenv("PAC_MODE", "hexafact")
	t.Setenv("HEXAFACT_BASE_URL", mockPAC.URL)
	t.Setenv("HEXAFACT_API_TOKEN", "test-pac-token")

	hfRes := authed.PostJSON("/api/v1/facturacion/timbrar", map[string]any{
		"idempotency_key":  "idem-b5-cp-1",
		"document_type":    "T",
		"tipo_complemento": "carta_porte",
		"complemento_data": map[string]any{"ubicaciones": []string{"Origen", "Destino"}, "mercancias": []string{"Insumos"}},
		"xml_sellado":      `<cfdi:Comprobante Version="4.0" TipoDeComprobante="T"/>`,
	}).AssertOK()
	if !strings.Contains(hfRes.Body, "11111111-2222-3333-4444-555555555555") || !strings.Contains(hfRes.Body, `"hexafact"`) {
		t.Fatalf("unexpected hexafact stamp response: %s", hfRes.Body)
	}

	authed.PostJSON("/api/v1/facturacion/cancelar", map[string]any{
		"uuid_sat": "11111111-2222-3333-4444-555555555555",
		"motivo":   "02",
	}).AssertOK()

	// 4. Clinical PDF renderer: HTML fallback with XSS escaping + Gotenberg PDF mode
	t.Setenv("GOTENBERG_URL", "")
	htmlRes := authed.PostJSON("/api/v1/impresion/pdf/clinico", map[string]any{
		"tipo":         "receta",
		"folio":        "RX-2026-001",
		"paciente":     "Juan <script>alert(1)</script> Pérez",
		"medico":       "Dra. Sofía Ruiz",
		"cedula":       "12345678",
		"diagnostico":  "J06.9 Infección aguda de vías respiratorias superiores",
		"contenido":    "Tratamiento sintomático ambulatorio.",
		"indicaciones": []string{"Paracetamol 500mg c/8h por 3 días"},
	}).AssertOK()
	var pdfOut struct {
		Engine        string `json:"engine"`
		ContentType   string `json:"content_type"`
		ContentBase64 string `json:"content_base64"`
	}
	_ = json.Unmarshal([]byte(htmlRes.Body), &pdfOut)
	if pdfOut.Engine != "html-fallback" {
		t.Fatalf("expected html-fallback, got %s", pdfOut.Engine)
	}
	decoded, _ := base64.StdEncoding.DecodeString(pdfOut.ContentBase64)
	if strings.Contains(string(decoded), "<script>") {
		t.Fatalf("XSS was not escaped in clinical document HTML")
	}

	mockGotenberg := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/pdf")
		_, _ = w.Write([]byte("%PDF-1.4\n%mock-pdf\n"))
	}))
	defer mockGotenberg.Close()
	t.Setenv("GOTENBERG_URL", mockGotenberg.URL)

	pdfRes := authed.PostJSON("/api/v1/impresion/pdf/clinico", map[string]any{
		"tipo":      "resumen_clinico",
		"folio":     "RC-2026-001",
		"paciente":  "María López",
		"medico":    "Dr. Carlos Méndez",
		"contenido": "Paciente estable con evolución favorable.",
	}).AssertOK()
	if !strings.Contains(pdfRes.Body, `"gotenberg-pdf"`) || !strings.Contains(pdfRes.Body, `"application/pdf"`) {
		t.Fatalf("expected gotenberg-pdf response, got: %s", pdfRes.Body)
	}
}
