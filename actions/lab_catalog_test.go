package actions

import (
	"testing"
)

func TestLoadLabCatalogMX(t *testing.T) {
	cat, err := LoadLabCatalogMX()
	if err != nil {
		t.Fatalf("LoadLabCatalogMX() failed: %v", err)
	}
	if len(cat.Analitos) != 19 {
		t.Fatalf("expected 19 LOINC analytes, got %d", len(cat.Analitos))
	}
	if len(cat.EstudiosCatalogo) != 7 {
		t.Fatalf("expected 7 commercial studies/profiles, got %d", len(cat.EstudiosCatalogo))
	}
}

func TestDeduplicateStudyAnalytes(t *testing.T) {
	cat, err := LoadLabCatalogMX()
	if err != nil {
		t.Fatalf("LoadLabCatalogMX() failed: %v", err)
	}
	// QS6 includes Glucosa (2345-7). Adding GLU should NOT duplicate Glucosa.
	plan := DeduplicateStudyAnalytes(cat, []string{"QS6", "GLU"})
	if len(plan.Analitos) != 6 {
		t.Fatalf("expected 6 unique analytes for QS6+GLU, got %d", len(plan.Analitos))
	}

	// QS6 + BHC-BASE should require 2 sample tubes: Suero and Sangre total (EDTA).
	mixed := DeduplicateStudyAnalytes(cat, []string{"QS6", "BHC-BASE"})
	if len(mixed.Tubos) != 2 {
		t.Fatalf("expected 2 tube groups for QS6+BHC-BASE, got %d: %+v", len(mixed.Tubos), mixed.Tubos)
	}
}

func TestEvaluateLabResult(t *testing.T) {
	min, max := 70.0, 100.0
	if got := EvaluateLabResult(69.9, &min, &max); got != "BAJO" {
		t.Fatalf("expected BAJO, got %s", got)
	}
	if got := EvaluateLabResult(70.0, &min, &max); got != "NORMAL" {
		t.Fatalf("expected NORMAL at lower boundary, got %s", got)
	}
	if got := EvaluateLabResult(100.0, &min, &max); got != "NORMAL" {
		t.Fatalf("expected NORMAL at upper boundary, got %s", got)
	}
	if got := EvaluateLabResult(142.5, &min, &max); got != "ALTO" {
		t.Fatalf("expected ALTO, got %s", got)
	}
}

func TestPickReferenceRangePriority(t *testing.T) {
	tenantID := int64(42)
	otherTenant := int64(99)
	ranges := []LabAnalyteRange{
		{ID: 1, Sexo: "M", EdadMinDias: 6570, EdadMaxDias: 36500, RangoMin: 0.7, RangoMax: 1.3, Metodo: "Global M"},
		{ID: 2, Sexo: "F", EdadMinDias: 6570, EdadMaxDias: 36500, RangoMin: 0.6, RangoMax: 1.1, Metodo: "Global F"},
		{ID: 3, TenantID: &tenantID, Sexo: "F", EdadMinDias: 6570, EdadMaxDias: 36500, RangoMin: 0.55, RangoMax: 1.05, Metodo: "Clinica F"},
		{ID: 4, TenantID: &otherTenant, Sexo: "M", EdadMinDias: 0, EdadMaxDias: 36500, RangoMin: 0.1, RangoMax: 9.9, Metodo: "Otra Clinica"},
	}

	gotF := PickReferenceRange(ranges, tenantID, "F", 10000)
	if gotF == nil || gotF.ID != 3 {
		t.Fatalf("expected clinic override ID=3 for F, got %+v", gotF)
	}
	gotM := PickReferenceRange(ranges, tenantID, "M", 10000)
	if gotM == nil || gotM.ID != 1 {
		t.Fatalf("expected global M ID=1 (ignoring other tenant), got %+v", gotM)
	}
}

func TestTubeRecommendationForSample(t *testing.T) {
	if got := TubeRecommendationForSample("Suero"); got != "Tubo tapa roja / oro (gel separador)" {
		t.Fatalf("unexpected tube for Suero: %s", got)
	}
	if got := TubeRecommendationForSample("Sangre total (EDTA)"); got != "Tubo tapa lila (EDTA)" {
		t.Fatalf("unexpected tube for EDTA: %s", got)
	}
}
