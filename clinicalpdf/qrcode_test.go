package clinicalpdf

import (
	"html/template"
	"strings"
	"testing"
)

func TestGenerateQRDataURLAndRenderDocumentHTML(t *testing.T) {
	url := "https://omnia.clinical/verificar-receta/RX-20261214-ABC123?v=deadbeef"
	qr, err := GenerateQRDataURL(url, 160)
	if err != nil {
		t.Fatalf("GenerateQRDataURL failed: %v", err)
	}
	if !strings.HasPrefix(qr, "data:image/png;base64,") {
		t.Fatalf("expected PNG data URL, got prefix %q", qr[:min(len(qr), 30)])
	}

	html, err := RenderDocumentHTML(ClinicalDocument{
		Tipo:            "Receta Médica Electrónica",
		ClinicaNombre:   "Clínica Norte",
		Folio:           "RX-20261214-ABC123",
		Paciente:        "Ana López",
		Medico:          "Dr. Juan Pérez",
		Cedula:          "12345678",
		Contenido:       "Indicaciones generales",
		Indicaciones:    []string{"Paracetamol 500mg cada 8h"},
		VerificationURL: url,
		QRCodeDataURL:   template.URL(qr),
	})
	if err != nil {
		t.Fatalf("RenderDocumentHTML failed: %v", err)
	}
	if !strings.Contains(html, "data:image/png;base64,") || !strings.Contains(html, url) {
		t.Fatalf("expected QR image and verification URL in rendered HTML")
	}
}
