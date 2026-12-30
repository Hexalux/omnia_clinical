package legacy

import "testing"

func TestNormalizeTipoSede(t *testing.T) {
	cases := map[string]string{
		"clinica":     "clinica",
		"CEDIS":       "cedis",
		" Farmacia ":  "farmacia",
		"Laboratorio": "laboratorio",
		"":            "clinica",
		"invalido":    "clinica",
	}
	for in, want := range cases {
		if got := NormalizeTipoSede(in); got != want {
			t.Fatalf("NormalizeTipoSede(%q) = %q, want %q", in, got, want)
		}
	}
}
