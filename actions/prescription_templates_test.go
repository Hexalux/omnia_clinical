package actions

import (
	"testing"
)

func TestPresetPrescriptionTemplatesComplyWithMexicoLaw(t *testing.T) {
	presets := PresetPrescriptionTemplates()
	if len(presets) != 3 {
		t.Fatalf("expected 3 preset templates, got %d", len(presets))
	}
	for _, p := range presets {
		if len(p.MissingKeys) > 0 {
			t.Fatalf("preset %q is missing mandatory legal keys: %v", p.Name, p.MissingKeys)
		}
	}
}

func TestValidatePrescriptionLayoutFlagsMissingKeys(t *testing.T) {
	incomplete := PrescriptionLayout{
		Header:  []string{"medico_nombre"},
		Patient: []string{"paciente_nombre"},
		Body:    []string{"medicamentos_lista"},
		Footer:  []string{},
	}
	missing := ValidatePrescriptionLayout(incomplete)
	if len(missing) != 4 {
		t.Fatalf("expected 4 missing mandatory keys (cedula, direccion, fecha, firma), got %v", missing)
	}
}

func TestPrescriptionVariablesIncludeAllMandatoryKeys(t *testing.T) {
	vars := PrescriptionVariables()
	present := make(map[string]bool, len(vars))
	for _, v := range vars {
		present[v.Key] = true
	}
	for _, req := range MandatoryPrescriptionKeys() {
		if !present[req] {
			t.Fatalf("mandatory key %q missing from draggable variable catalog", req)
		}
	}
}
