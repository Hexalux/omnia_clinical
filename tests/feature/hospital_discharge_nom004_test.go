package feature_test

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/tests"
)

func TestHospitalDischargeNoteNOM004(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Hospital Egreso NOM-004", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatalf("create tenant: %v", err)
	}
	hashed, _ := hash.Make(ctx, "Secret2026!")
	doc := models.User{TenantID: &tenant.ID, Name: "Dr. Luis Estrada", Email: "dr.estrada@hospital.mx", Role: "medico", Password: hashed}
	if err := model.Create(ctx, &doc); err != nil {
		t.Fatalf("create doctor: %v", err)
	}

	// 1. Reject invalid motivo_egreso
	if _, err := actions.CreateHospitalDischargeNote(ctx, actions.CreateHospitalDischargeInput{
		TenantID:                tenant.ID,
		PacienteID:              44,
		AuthorUserID:            doc.ID,
		MotivoEgreso:            "otro_invalido",
		DiagnosticoFinalCIE10:   "K80.2",
		ResumenEvolucion:        "Evolución favorable",
		ManejoIntrahospitalario: "Cirugía y analgesia",
		PlanEgresoTratamiento:   "Reposo relativo",
		Pronostico:              "Bueno",
	}); err == nil {
		t.Fatalf("expected invalid motivo_egreso to fail")
	}

	// 2. Create complete NOM-004 numeral 8.9 discharge note
	rec, err := actions.CreateHospitalDischargeNote(ctx, actions.CreateHospitalDischargeInput{
		TenantID:                  tenant.ID,
		PacienteID:                44,
		AuthorUserID:              doc.ID,
		ClinicaNombre:             tenant.Name,
		CLUES:                     "CSIMS000789",
		PacienteNombre:            "Jorge Ramírez",
		MedicoNombre:              doc.Name,
		MedicoCedula:              "77665544",
		FechaIngreso:              time.Now().UTC().Add(-48 * time.Hour),
		FechaEgreso:               time.Now().UTC(),
		MotivoEgreso:              "mejoria",
		DiagnosticoIngresoCIE10:   "K80.0",
		DiagnosticoFinalCIE10:     "K80.2",
		ResumenEvolucion:          "Paciente postoperado de colecistectomía laparoscópica sin complicaciones, tolera vía oral.",
		ManejoIntrahospitalario:   "Analgesia IV, hidratación parenteral, vigilancia de signos vitales y herida quirúrgica.",
		ProblemasPendientes:       "Retiro de puntos en 7 días.",
		PlanEgresoTratamiento:     "Paracetamol 500mg c/8h por 5 días, dieta blanda.",
		RecomendacionesVigilancia: "Acudir a urgencias ante fiebre >38°C, ictericia o dolor abdominal intenso.",
		Pronostico:                "Bueno para la vida y la función.",
	})
	if err != nil || !strings.HasPrefix(rec.Folio, "EG-") || rec.SignatureHash == "" {
		t.Fatalf("unexpected discharge note: rec=%+v err=%v", rec, err)
	}

	// 3. Render official printable NOM-004 8.9 HTML
	htmlDoc, err := actions.RenderDischargeNoteHTML(rec)
	if err != nil {
		t.Fatalf("RenderDischargeNoteHTML failed: %v", err)
	}
	for _, needle := range []string{"Jorge Ramírez", "K80.2", "Mejoría clínica", "CSIMS000789", "Numeral 8.9"} {
		if !strings.Contains(htmlDoc, needle) {
			t.Fatalf("expected discharge HTML to contain %q", needle)
		}
	}
}
