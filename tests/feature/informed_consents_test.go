package feature_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"os"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/actions"
	"app/legacy"
	"app/models"
	"app/tests"
)

func makeValidPNGDataURL(t *testing.T) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	img.Set(1, 1, color.RGBA{R: 15, G: 23, B: 42, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode valid png: %v", err)
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}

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
	tenantOther := models.Tenant{Name: "Clínica Aislada B", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenantOther); err != nil {
		t.Fatalf("create tenant B: %v", err)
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

	// 3. Create valid draft consent with legal representative
	storageDir := t.TempDir()
	draft, err := actions.CreateInformedConsent(ctx, actions.CreateInformedConsentInput{
		TenantID:                 tenant.ID,
		PacienteID:               77,
		AuthorUserID:             doc.ID,
		TemplateKey:              "cirugia_mayor",
		ClinicaNombre:            tenant.Name,
		CLUES:                    "CSIMS000123",
		LugarEmision:             "Tuxtla Gutiérrez, Chiapas",
		PacienteNombre:           "Luis López",
		RepresentanteLegalNombre: "Ana Gómez",
		MedicoNombre:             doc.Name,
		MedicoCedula:             "88776655",
		ActoAutorizado:           "Colecistectomía laparoscópica",
		BeneficiosEsperados:      "Resolución de litiasis vesicular sintomática",
		RiesgosEsperados:         "Sangrado, infección, lesión de vía biliar",
		Testigo1Nombre:           "Juan Pérez",
		Testigo2Nombre:           "Ana Torres",
		BaseStorageDir:           storageDir,
	})
	if err != nil || draft.Estado != "borrador" || !strings.HasPrefix(draft.Folio, "CI-") {
		t.Fatalf("unexpected draft consent: rec=%+v err=%v", draft, err)
	}

	// Draft without signature must remain printable with blank signature lines
	if draftHTML, err := actions.RenderInformedConsentHTML(draft); err != nil || !strings.Contains(draftHTML, "Borrador") {
		t.Fatalf("expected unsigned draft to remain printable, err=%v", err)
	}

	// 4. Reject truncated 16-byte PNG and keep draft unsigned
	truncatedPNG := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 0, 0, 0, 13, 'I', 'H', 'D', 'R'}
	truncatedURL := "data:image/png;base64," + base64.StdEncoding.EncodeToString(truncatedPNG)
	if _, err := actions.SignInformedConsentHandwritten(ctx, tenant.ID, draft.ID, "", truncatedURL, "127.0.0.1", storageDir); err == nil {
		t.Fatalf("expected truncated PNG signature to be rejected")
	}
	stillDraft, err := actions.FindInformedConsentForTenant(ctx, tenant.ID, draft.ID)
	if err != nil || stillDraft.Estado != "borrador" {
		t.Fatalf("expected truncated PNG rejection to leave record in borrador, got estado=%q err=%v", stillDraft.Estado, err)
	}

	// 5. Sign draft with real PNG -> estado becomes 'firma_paciente' and blank signer attributes to legal representative (Ana Gómez)
	validDataURL := makeValidPNGDataURL(t)
	signed, err := actions.SignInformedConsentHandwritten(ctx, tenant.ID, draft.ID, "", validDataURL, "127.0.0.1", storageDir)
	if err != nil || signed.Estado != "firma_paciente" || signed.SignatureHash == nil || *signed.SignatureHash == "" {
		t.Fatalf("expected firma_paciente with SHA-256 hash, got rec=%+v err=%v", signed, err)
	}
	if signed.SignedByName == nil || *signed.SignedByName != "Ana Gómez" {
		t.Fatalf("expected representative-aware signer attribution 'Ana Gómez', got %v", signed.SignedByName)
	}

	// Re-signing an already signed consent must fail (immutability)
	if _, err := actions.SignInformedConsentHandwritten(ctx, tenant.ID, draft.ID, "Otro", validDataURL, "127.0.0.1", storageDir); err == nil {
		t.Fatalf("expected re-signing a non-draft consent to fail")
	}

	// 6. Integrity seal must bind material consent text (risks/benefits/contingencies)
	recA, err := actions.CreateInformedConsent(ctx, actions.CreateInformedConsentInput{
		TenantID:            tenant.ID,
		PacienteID:          77,
		AuthorUserID:        doc.ID,
		TemplateKey:         "universal",
		ClinicaNombre:       tenant.Name,
		LugarEmision:        "CDMX",
		PacienteNombre:      "Luis López",
		MedicoNombre:        doc.Name,
		ActoAutorizado:      "Biopsia de piel",
		BeneficiosEsperados: "Diagnóstico histopatológico",
		RiesgosEsperados:    "Riesgo A: sangrado leve",
		Testigo1Nombre:      "T1",
		Testigo2Nombre:      "T2",
		SignedByName:        "Luis López",
		SignatureDataURL:    validDataURL,
		BaseStorageDir:      storageDir,
	})
	if err != nil || recA.Estado != "firma_paciente" {
		t.Fatalf("create signed recA: rec=%+v err=%v", recA, err)
	}
	recB, err := actions.CreateInformedConsent(ctx, actions.CreateInformedConsentInput{
		TenantID:            tenant.ID,
		PacienteID:          77,
		AuthorUserID:        doc.ID,
		TemplateKey:         "universal",
		ClinicaNombre:       tenant.Name,
		LugarEmision:        "CDMX",
		PacienteNombre:      "Luis López",
		MedicoNombre:        doc.Name,
		ActoAutorizado:      "Biopsia de piel",
		BeneficiosEsperados: "Diagnóstico histopatológico",
		RiesgosEsperados:    "Riesgo B: cicatriz queloide e infección severa",
		Testigo1Nombre:      "T1",
		Testigo2Nombre:      "T2",
		SignedByName:        "Luis López",
		SignatureDataURL:    validDataURL,
		BaseStorageDir:      storageDir,
	})
	if err != nil {
		t.Fatalf("create signed recB: %v", err)
	}
	if recA.SignatureHash == nil || recB.SignatureHash == nil || *recA.SignatureHash == *recB.SignatureHash {
		t.Fatalf("expected different SHA-256 integrity seals when risks change")
	}

	// 7. Complete letter after physician & 2 witness physical signatures -> estado becomes 'firmado'
	completed, err := actions.CompleteInformedConsent(ctx, tenant.ID, draft.ID, doc.Name)
	if err != nil || completed.Estado != "firmado" {
		t.Fatalf("expected completed estado 'firmado', got rec=%+v err=%v", completed, err)
	}

	// 8. Render official printable HTML & verify missing signature PNG returns an error
	htmlDoc, err := actions.RenderInformedConsentHTML(completed)
	if err != nil {
		t.Fatalf("RenderInformedConsentHTML failed: %v", err)
	}
	for _, needle := range []string{"Luis López", "Ana Gómez", "Juan Pérez", "Ana Torres", "CSIMS000123", "data:image/png;base64,"} {
		if !strings.Contains(htmlDoc, needle) {
			t.Fatalf("expected printed NOM-004 consent to contain %q", needle)
		}
	}
	// Changing only the risks of the same letter must break its seal: the signature is not printed.
	tampered := completed
	changedRisks := "Riesgos editados después de firmar"
	tampered.RiesgosEsperados = changedRisks
	tamperedHTML, err := actions.RenderInformedConsentHTML(tampered)
	if err != nil {
		t.Fatalf("RenderInformedConsentHTML (riesgos cambiados) failed: %v", err)
	}
	if !strings.Contains(tamperedHTML, "no coincide con el sello de integridad") {
		t.Fatalf("expected an integrity warning when the risks of a signed letter change")
	}
	if strings.Contains(tamperedHTML, "data:image/png;base64,") {
		t.Fatalf("expected the signature image to be omitted when the seal does not match")
	}

	missingPath := "/nonexistent/signature/file.png"
	brokenRec := completed
	brokenRec.SignatureImagePath = &missingPath
	if _, err := actions.RenderInformedConsentHTML(brokenRec); err == nil {
		t.Fatalf("expected RenderInformedConsentHTML to fail when stored signature file is missing")
	}

	// 9. Written revocation is permanent (second revocation preserves the first reason and hash)
	revoked, err := actions.RevokeInformedConsent(ctx, tenant.ID, draft.ID, "Ana Gómez", "Decido posponer el procedimiento quirúrgico")
	if err != nil || revoked.Estado != "revocado" || revoked.RevocacionHash == nil || *revoked.RevocacionHash == "" {
		t.Fatalf("expected written revocation, got rec=%+v err=%v", revoked, err)
	}
	if revoked.SignatureHash == nil || *revoked.SignatureHash != *signed.SignatureHash {
		t.Fatalf("expected original signature hash to remain untouched after revocation")
	}
	secondRev, err := actions.RevokeInformedConsent(ctx, tenant.ID, draft.ID, "Otro Usuario", "Motivo sobrescrito ilegal")
	if err != nil {
		t.Fatalf("second revoke returned unexpected error: %v", err)
	}
	if secondRev.RevocacionMotivo == nil || *secondRev.RevocacionMotivo != "Decido posponer el procedimiento quirúrgico" {
		t.Fatalf("expected first revocation reason to remain permanent, got %v", secondRev.RevocacionMotivo)
	}
	if secondRev.RevocacionHash == nil || *secondRev.RevocacionHash != *revoked.RevocacionHash {
		t.Fatalf("expected first revocation hash to remain permanent")
	}
	revHTML, err := actions.RenderInformedConsentHTML(revoked)
	if err != nil || !strings.Contains(revHTML, "CONSTANCIA DE REVOCACIÓN POR ESCRITO") {
		t.Fatalf("expected revocation block in printed HTML, err=%v", err)
	}

	// 10. Verify PostgreSQL RLS blocks cross-tenant reads under restricted omnia_app role
	if err := legacy.WithTenantTx(ctx, tenantOther.ID, func(txCtx context.Context) error {
		rows, qerr := db.Select[actions.InformedConsentRecord](txCtx,
			`select id, tenant_id, paciente_id, author_user_id, folio, template_key, titulo, norma_ref,
			        clinica_nombre, clues, lugar_emision, paciente_nombre, paciente_fecha_nacimiento, paciente_sexo,
			        medico_nombre, medico_cedula, acto_autorizado, riesgos_esperados, beneficios_esperados,
			        alternativas, clausula_contingencias, notas_adicionales,
			        representante_legal_nombre, representante_legal_parentesco, testigo_1_nombre, testigo_2_nombre,
			        estado, signed_by_name, signature_image_path, signature_ip, signature_hash, firmado_en,
			        revocado_en, revocado_por_nombre, revocacion_motivo, revocacion_hash, created_at
			 from public.informed_consents
			 where id = ?`,
			draft.ID,
		)
		if qerr != nil {
			return qerr
		}
		if len(rows) != 0 {
			t.Fatalf("RLS failed: tenant %d read tenant %d consent row %d", tenantOther.ID, tenant.ID, draft.ID)
		}
		return nil
	}); err != nil {
		t.Fatalf("RLS tenant isolation check failed: %v", err)
	}

	// 11. Pagination and server-side search
	page1, total, err := actions.ListTenantInformedConsents(ctx, tenant.ID, 77, "", "", 1, 2)
	if err != nil || total != 3 || len(page1) != 2 {
		t.Fatalf("expected total=3 len(page1)=2, got total=%d len=%d err=%v", total, len(page1), err)
	}
	page2, _, err := actions.ListTenantInformedConsents(ctx, tenant.ID, 77, "", "", 2, 2)
	if err != nil || len(page2) != 1 {
		t.Fatalf("expected len(page2)=1, got len=%d err=%v", len(page2), err)
	}
	searched, searchTotal, err := actions.ListTenantInformedConsents(ctx, tenant.ID, 77, "", "Biopsia", 1, 10)
	if err != nil || searchTotal != 2 || len(searched) != 2 {
		t.Fatalf("expected searchTotal=2 for 'Biopsia', got total=%d len=%d err=%v", searchTotal, len(searched), err)
	}

	// Clean up temp signature file check
	_ = os.RemoveAll(storageDir)
}

func TestNOM004InformedConsentsHTTPBindingAndSigningPermissions(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Clínica Permisos NOM-004", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatalf("create tenant: %v", err)
	}
	hashed, _ := hash.Make(ctx, "Secret2026!")
	recep := models.User{TenantID: &tenant.ID, Name: "Recep Sin Firma", Email: "recep.ci@omnia.mx", Role: "recepcionista", Password: hashed}
	if err := model.Create(ctx, &recep); err != nil {
		t.Fatalf("create recep: %v", err)
	}
	// Puede leer y preparar cartas, pero no firmarlas.
	for _, perm := range []string{"expediente.read", "expediente.write"} {
		if err := model.Create(ctx, &models.UserPermission{UserID: recep.ID, Permission: perm}); err != nil {
			t.Fatalf("grant %s: %v", perm, err)
		}
	}

	// Create a real patient in salud.pacientes
	pat, err := legacy.CreatePatient(ctx, tenant.ID, legacy.CreatePatientInput{
		Nombres:         "Sofía",
		Apellidos:       "Martínez",
		Sexo:            "F",
		FechaNacimiento: "1990-05-14",
	})
	if err != nil {
		t.Fatalf("create patient: %v", err)
	}
	patID := pat.ID

	// Recepcionista can create unsigned draft via Inertia JSON body (tests r.Bind JSON support!)
	authedRecep := client.ActingAs(&recep)
	res := authedRecep.PostJSON("/consentimientos", map[string]any{
		"paciente_id":          patID,
		"template_key":         "universal",
		"lugar_emision":        "Guadalajara, Jalisco",
		"medico_nombre":        "Dr. Prueba",
		"acto_autorizado":      "Curación de herida",
		"beneficios_esperados": "Cicatrización limpia",
		"riesgos_esperados":    "Ardor temporal",
		"testigo_1_nombre":     "Testigo Uno",
		"testigo_2_nombre":     "Testigo Dos",
	})
	// El cliente de pruebas sigue la redirección, así que un 200 de la página también es éxito.
	if res.Status != 200 && res.Status != 302 && res.Status != 303 {
		t.Fatalf("expected success on valid JSON create, got %d body=%s", res.Status, res.Body)
	}

	// Recepcionista WITHOUT expediente.sign must be forbidden (403) when attempting signed creation
	validPNG := makeValidPNGDataURL(t)
	authedRecep.PostJSON("/consentimientos", map[string]any{
		"paciente_id":          patID,
		"template_key":         "universal",
		"lugar_emision":        "Guadalajara, Jalisco",
		"medico_nombre":        "Dr. Prueba",
		"acto_autorizado":      "Curación de herida",
		"beneficios_esperados": "Cicatrización limpia",
		"riesgos_esperados":    "Ardor temporal",
		"testigo_1_nombre":     "Testigo Uno",
		"testigo_2_nombre":     "Testigo Dos",
		"signed_by_name":       "Sofía Martínez",
		"signature_data_url":   validPNG,
	}).AssertForbidden()

	// Recepcionista WITHOUT expediente.sign must be forbidden (403) on deferred signing route
	list, _, err := actions.ListTenantInformedConsents(ctx, tenant.ID, patID, "", "", 1, 10)
	if err != nil || len(list) == 0 {
		t.Fatalf("expected created draft in list, err=%v", err)
	}
	authedRecep.PostJSON("/consentimientos/"+strings.TrimSpace(strconvFormatInt(list[0].ID))+"/firmar", map[string]any{
		"signer_name":        "Sofía Martínez",
		"signature_data_url": validPNG,
		"filter_paciente_id": patID,
	}).AssertForbidden()
}

func strconvFormatInt(v int64) string {
	return strings.TrimSpace(func() string {
		var buf [20]byte
		i := len(buf)
		u := uint64(v)
		for u >= 10 {
			i--
			buf[i] = byte('0' + u%10)
			u /= 10
		}
		i--
		buf[i] = byte('0' + u)
		return string(buf[i:])
	}())
}
