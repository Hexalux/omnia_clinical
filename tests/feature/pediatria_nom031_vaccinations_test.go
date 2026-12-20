package feature_test

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/tests"
)

func TestPediatriaNOM031MedicinaFamiliarAndVaccinations(t *testing.T) {
	defs := actions.ListSpecialtyDefinitions()
	found := map[string]bool{}
	for _, d := range defs {
		found[d.Key] = true
	}
	if !found["pediatria"] || !found["medicina_familiar"] {
		t.Fatalf("expected pediatria and medicina_familiar definitions, got %+v", found)
	}
	if len(actions.NationalVaccineSchedule) < 10 {
		t.Fatalf("expected Mexican national vaccine schedule entries, got %d", len(actions.NationalVaccineSchedule))
	}

	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Clínica Pediatría NOM-031", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatalf("create tenant: %v", err)
	}
	hashed, _ := hash.Make(ctx, "Secret2026!")
	doc := models.User{
		TenantID: &tenant.ID,
		Name:     "Dra. Pediatra",
		Email:    fmt.Sprintf("pediatra.%d@omnia.mx", time.Now().UnixNano()),
		Role:     "superadmin",
		Password: hashed,
	}
	if err := model.Create(ctx, &doc); err != nil {
		t.Fatalf("create doc: %v", err)
	}
	_ = model.Create(ctx, &models.TenantModule{TenantID: tenant.ID, ModuleKey: "expediente", Enabled: true})

	authed := client.ActingAs(&doc)

	// Record a Hexavalente 1ra dose on patient #999.
	postRes := authed.PostJSON("/expediente/pacientes/999/vacunas", map[string]any{
		"vaccine_code":    "hexavalente",
		"vaccine_name":    "Hexavalente Acelular (DTaP-VIP-Hib-HB)",
		"dose_label":      "1ra",
		"recommended_age": "2 meses",
		"applied_at":      "2026-12-19",
		"lot_number":      "LOT-HX-2026A",
		"route":           "Intramuscular",
		"site":            "Vasto externo muslo derecho",
		"next_dose_at":    "2027-02-19",
		"esavi_notes":     "Sin reacción",
	})
	if postRes.Status != 201 {
		t.Fatalf("expected 201 creating vaccination, got %d body=%s", postRes.Status, postRes.Body)
	}
	var created struct {
		OK          bool                       `json:"ok"`
		Vaccination actions.PatientVaccination `json:"vaccination"`
	}
	if err := json.Unmarshal([]byte(postRes.Body), &created); err != nil || !created.OK || created.Vaccination.ID == 0 {
		t.Fatalf("unexpected create payload: %s err=%v", postRes.Body, err)
	}

	// List returns the recorded dose plus national schedule.
	listRes := authed.Get("/expediente/pacientes/999/vacunas")
	if listRes.Status != 200 {
		t.Fatalf("expected 200 listing vaccinations, got %d body=%s", listRes.Status, listRes.Body)
	}
	var listed struct {
		Vaccinations []actions.PatientVaccination   `json:"vaccinations"`
		Schedule     []actions.VaccineScheduleEntry `json:"schedule"`
	}
	if err := json.Unmarshal([]byte(listRes.Body), &listed); err != nil {
		t.Fatalf("decode list JSON: %v", err)
	}
	if len(listed.Vaccinations) != 1 || len(listed.Schedule) < 10 {
		t.Fatalf("expected 1 vaccination and national schedule, got %d / %d", len(listed.Vaccinations), len(listed.Schedule))
	}

	// Delete removes the record.
	delRes := authed.Delete(fmt.Sprintf("/expediente/pacientes/999/vacunas/%d", created.Vaccination.ID))
	if delRes.Status != 200 {
		t.Fatalf("expected 200 deleting vaccination, got %d body=%s", delRes.Status, delRes.Body)
	}

	after, err := actions.ListPatientVaccinations(ctx, tenant.ID, 999)
	if err != nil || len(after) != 0 {
		t.Fatalf("expected 0 vaccinations after delete, got %d err=%v", len(after), err)
	}
}
