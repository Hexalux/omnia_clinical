package feature_test

import (
	"encoding/base64"
	"os"
	"testing"

	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/tests"
)

func TestClinicalAttachmentsMedsAndStorageUsage(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Clínica Adjuntos", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatalf("create tenant: %v", err)
	}

	tmpDir := t.TempDir()

	// Minimal valid PDF bytes
	pdfBytes := []byte("%PDF-1.4\n1 0 obj<<>>endobj\ntrailer<<>>\n%%EOF\n")
	att, err := actions.SaveClinicalAttachment(ctx, actions.SaveAttachmentInput{
		TenantID:         tenant.ID,
		PacienteID:       42,
		Category:         "lab_external",
		Title:            "Biometría Hemática Externa",
		OriginalFilename: "bh-externa.pdf",
		Content:          pdfBytes,
		BaseStorageDir:   tmpDir,
	})
	if err != nil {
		t.Fatalf("SaveClinicalAttachment failed: %v", err)
	}
	if att.MimeType != "application/pdf" || att.SizeBytes != int64(len(pdfBytes)) || att.SHA256 == "" {
		t.Fatalf("unexpected attachment metadata: %+v", att)
	}
	if _, err := os.Stat(att.StoragePath); err != nil {
		t.Fatalf("expected stored file on disk: %v", err)
	}

	// Reject disallowed executable/HTML MIME
	if _, err := actions.SaveClinicalAttachment(ctx, actions.SaveAttachmentInput{
		TenantID:         tenant.ID,
		PacienteID:       42,
		Category:         "clinical_photo",
		Title:            "Script inválido",
		OriginalFilename: "bad.html",
		Content:          []byte("<html><script>alert(1)</script></html>"),
		BaseStorageDir:   tmpDir,
	}); err == nil {
		t.Fatalf("expected HTML attachment to be rejected")
	}

	// Verify tenant storage usage sums bytes cleanly
	used := actions.GetTenantStorageUsageBytes(ctx, tenant.ID)
	if used != int64(len(pdfBytes)) {
		t.Fatalf("expected tenant storage usage %d, got %d", len(pdfBytes), used)
	}
	quota := actions.GetTenantStorageQuota(ctx, tenant.ID)
	if quota.UsedBytes != int64(len(pdfBytes)) {
		t.Fatalf("expected quota.UsedBytes=%d, got %d", len(pdfBytes), quota.UsedBytes)
	}

	// Verify medications CRUD
	med, err := actions.CreatePatientMedication(ctx, tenant.ID, 42, nil, "Metformina", "850 mg", "cada 12h", "Oral", "Dr. Demo", "")
	if err != nil || !med.Activo {
		t.Fatalf("CreatePatientMedication failed: med=%+v err=%v", med, err)
	}
	if err := actions.TogglePatientMedication(ctx, tenant.ID, med.ID, false); err != nil {
		t.Fatalf("TogglePatientMedication failed: %v", err)
	}
	meds, err := actions.ListPatientMedications(ctx, tenant.ID, 42)
	if err != nil || len(meds) != 1 || meds[0].Activo {
		t.Fatalf("expected 1 suspended medication, got %+v err=%v", meds, err)
	}

	// Sanity check PNG header validation for handwritten signature helper
	badDataURL := "data:image/png;base64," + base64.StdEncoding.EncodeToString([]byte("not-a-png"))
	if _, err := actions.SaveConsentHandwrittenSignature(ctx, tenant.ID, 1, 42, "Paciente", badDataURL, "127.0.0.1", tmpDir); err == nil {
		t.Fatalf("expected invalid PNG header to be rejected")
	}
}
