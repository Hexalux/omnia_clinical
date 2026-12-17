package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/tests"
)

func TestElectronicPrescriptionQRVerificationAndPrivacy(t *testing.T) {
	t.Setenv("GOTENBERG_URL", "")
	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Clínica Recetas QR", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatalf("create tenant: %v", err)
	}
	hashed, _ := hash.Make(ctx, "Secret2026!")
	doc := models.User{TenantID: &tenant.ID, Name: "Dr. Carlos Vega", Email: "dr.vega@clinica.mx", Role: "medico", Password: hashed}
	if err := model.Create(ctx, &doc); err != nil {
		t.Fatalf("create doctor: %v", err)
	}

	rx, err := actions.CreateElectronicPrescription(ctx, actions.CreatePrescriptionInput{
		TenantID:          tenant.ID,
		PacienteID:        77,
		DoctorUserID:      doc.ID,
		ClinicName:        tenant.Name,
		PatientName:       "María Fernanda López",
		PatientPhone:      "9615551234",
		DoctorName:        doc.Name,
		DoctorCedula:      "99887766",
		DoctorInstitution: "UNAM",
		DiagnosticoCIE10:  "J00 - Rinofaringitis aguda",
		Items: []actions.PrescriptionItem{
			{Nombre: "Paracetamol 500 mg", Dosis: "1 tableta", Frecuencia: "cada 8 horas", Duracion: "5 días"},
		},
		ValidDays: 15,
	})
	if err != nil {
		t.Fatalf("CreateElectronicPrescription failed: %v", err)
	}
	if !strings.HasPrefix(rx.Folio, "RX-") || rx.SignatureHash == "" || rx.VerificationCode == "" {
		t.Fatalf("unexpected prescription fields: %+v", rx)
	}

	// Valid public QR verification masks patient full name (LFPDPPP)
	v := actions.VerifyPublicPrescription(ctx, rx.Folio, rx.VerificationCode)
	if !v.Valid || v.Status != "vigente" || v.DoctorCedula != "99887766" || v.ItemCount != 1 {
		t.Fatalf("expected valid public verification, got %+v", v)
	}
	if strings.Contains(v.PatientInitials, "María") || v.PatientInitials != "M*** F*** L***" {
		t.Fatalf("expected masked initials 'M*** F*** L***', got %q", v.PatientInitials)
	}

	// Invalid verification code MUST fail
	bad := actions.VerifyPublicPrescription(ctx, rx.Folio, "wrong-code")
	if bad.Valid || bad.Status != "invalida" {
		t.Fatalf("expected invalid verification on wrong code, got %+v", bad)
	}

	// Render PDF/HTML includes QR data URL
	rendered, _, err := actions.RenderPrescriptionPDF(ctx, rx)
	if err != nil || !strings.Contains(string(rendered), "data:image/png;base64,") {
		t.Fatalf("expected embedded QR in rendered prescription, err=%v", err)
	}
}
