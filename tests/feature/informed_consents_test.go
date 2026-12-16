package feature_test

import (
	"encoding/base64"
	"strings"
	"testing"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/tests"
)

func TestNOM004InformedConsentsLifecycle(t *testing.T) {
	// 1. Verify catalog contains all 9 mandatory NOM-004 numeral 10.1.2 templates + universal
	templates := actions.ListInformedConsentTemplates()
	if len(templates) != 10 {
		t.Fatalf("expected 10 NOM-004 informed consent templates, got %d", len(templates))
	}
	mandatoryCount := 0
	for _, tpl := range templates {
		if tpl.MandatoryNOM004 {
			mandatoryCount++
		}
	}
	if mandatoryCount != 9 {
		t.Fatalf("expected 9 mandatory NOM-004 templates, got %d", mandatoryCount)
	}

	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Hospital Omnia Test", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatalf("create tenant: %v", err)
	}
	hashed, _ := hash.Make(ctx, "Secret2026!")
	doc := models.User{TenantID: &tenant.ID, Name: "Dr. Roberto Méndez", Email: "dr.mendez@omnia.mx", Role: "medico", Password: hashed}
	if err := model.Create(ctx, &doc); err != nil {
		t.Fatalf("create doctor: %v", err)
	}

	// 2. Reject missing two witnesses (NOM-004 10.1.1.10)
	if _, err := actions.CreateInformedConsent(ctx, actions.CreateInformedConsentInput{
		TenantID:            tenant.ID,
		PacienteID:          77,
		AuthorUserID:        doc.ID,
		TemplateKey:         "cirugia_mayor",
		ClinicaNombre:       tenant.Name,
		LugarEmision:        "Tuxtla Gutiérrez, Chiapas",
		PacienteNombre:      "María Elena López",
		MedicoNombre:        doc.Name,
		ActoAutorizado:      "Colecistectomía laparoscópica",
		BeneficiosEsperados: "Resolución de litiasis vesicular sintomática",
		RiesgosEsperados:    "Sangrado, infección, lesión de vía biliar",
		Testigo1Nombre:      "Juan Pérez",
		Testigo2Nombre:      "",
	}); err == nil {
		t.Fatalf("expected CreateInformedConsent to require two witnesses")
	}

	// 3. Create valid draft consent
	draft, err := actions.CreateInformedConsent(ctx, actions.CreateInformedConsentInput{
		TenantID:            tenant.ID,
		PacienteID:          77,
		AuthorUserID:        doc.ID,
		TemplateKey:         "cirugia_mayor",
		ClinicaNombre:       tenant.Name,
		CLUES:               "CSIMS000123",
		LugarEmision:        "Tuxtla Gutiérrez, Chiapas",
		PacienteNombre:      "María Elena López",
		MedicoNombre:        doc.Name,
		MedicoCedula:        "88776655",
		ActoAutorizado:      "Colecistectomía laparoscópica",
		BeneficiosEsperados: "Resolución de litiasis vesicular sintomática",
		RiesgosEsperados:    "Sangrado, infección, lesión de vía biliar",
		Testigo1Nombre:      "Juan Pérez",
		Testigo2Nombre:      "Ana Torres",
		BaseStorageDir:      t.TempDir(),
	})
	if err != nil || draft.Estado != "borrador" || !strings.HasPrefix(draft.Folio, "CI-") {
		t.Fatalf("unexpected draft consent: rec=%+v err=%v", draft, err)
	}

	// 4. Sign draft with valid handwritten PNG
	pngBytes := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 0, 0, 0, 13, 'I', 'H', 'D', 'R'}
	dataURL := "data:image/png;base64," + base64.StdEncoding.EncodeToString(pngBytes)
	signed, err := actions.SignInformedConsentHandwritten(ctx, tenant.ID, draft.ID, "María Elena López", dataURL, "127.0.0.1", t.TempDir())
	if err != nil || signed.Estado != "firmado" || signed.SignatureHash == nil || *signed.SignatureHash == "" {
		t.Fatalf("expected signed consent with SHA-256 hash, got rec=%+v err=%v", signed, err)
	}

	// Re-signing an already signed consent must fail (immutability)
	if _, err := actions.SignInformedConsentHandwritten(ctx, tenant.ID, draft.ID, "Otro", dataURL, "127.0.0.1", t.TempDir()); err == nil {
		t.Fatalf("expected re-signing an immutable signed consent to fail")
	}

	// 5. Render official printable HTML
	htmlDoc, err := actions.RenderInformedConsentHTML(signed)
	if err != nil {
		t.Fatalf("RenderInformedConsentHTML failed: %v", err)
	}
	for _, needle := range []string{"María Elena López", "Juan Pérez", "Ana Torres", "CSIMS000123", "data:image/png;base64,"} {
		if !strings.Contains(htmlDoc, needle) {
			t.Fatalf("expected printed NOM-004 consent to contain %q", needle)
		}
	}

	// 6. Written revocation preserves original signature hash and appends revocation block
	revoked, err := actions.RevokeInformedConsent(ctx, tenant.ID, draft.ID, "María Elena López", "Decido posponer el procedimiento quirúrgico")
	if err != nil || revoked.Estado != "revocado" || revoked.RevocacionHash == nil || *revoked.RevocacionHash == "" {
		t.Fatalf("expected written revocation, got rec=%+v err=%v", revoked, err)
	}
	if revoked.SignatureHash == nil || *revoked.SignatureHash != *signed.SignatureHash {
		t.Fatalf("expected original signature hash to remain untouched after revocation")
	}
	revHTML, err := actions.RenderInformedConsentHTML(revoked)
	if err != nil || !strings.Contains(revHTML, "CONSTANCIA DE REVOCACIÓN POR ESCRITO") {
		t.Fatalf("expected revocation block in printed HTML, err=%v", err)
	}
}
