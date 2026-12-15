package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/tests"
)

func TestSpecialtyTemplatesAndSUIVE1Report(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Clínica Especialidades", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatalf("create tenant: %v", err)
	}
	hashed, _ := hash.Make(ctx, "Secret2026!")
	doc := models.User{TenantID: &tenant.ID, Name: "Dra. Especialista", Email: "esp@clinica.mx", Role: "medico", Password: hashed}
	if err := model.Create(ctx, &doc); err != nil {
		t.Fatalf("create doctor: %v", err)
	}

	// 1. Odontología with digital odontogram
	recOd, err := actions.CreateSpecialtyRecord(ctx, actions.CreateSpecialtyRecordInput{
		TenantID:         tenant.ID,
		PacienteID:       55,
		AuthorUserID:     doc.ID,
		SpecialtyKey:     "odontologia",
		DiagnosticoCIE10: "K02",
		Summary:          "Caries en molar 16 y obturación en 26",
		Payload: map[string]any{
			"odontograma":  map[string]string{"16": "caries", "26": "obturado"},
			"higiene_oral": "regular",
		},
	})
	if err != nil || recOd.NormaRef != "NOM-013-SSA2-2015" || recOd.SignatureHash == "" {
		t.Fatalf("unexpected odontologia record: rec=%+v err=%v", recOd, err)
	}

	// 2. Medicina Interna (Diabetes E11), Obstetricia (NOM-007-SSA2-2016), Planificación Familiar (NOM-005-SSA-2026) & Medicina Estética
	if _, err := actions.CreateSpecialtyRecord(ctx, actions.CreateSpecialtyRecordInput{
		TenantID:         tenant.ID,
		PacienteID:       55,
		AuthorUserID:     doc.ID,
		SpecialtyKey:     "medicina_interna",
		DiagnosticoCIE10: "E11",
		Summary:          "Control metabólico trimestral",
		Payload:          map[string]any{"hba1c_pct": "6.8", "ta_mmhg": "125/80"},
	}); err != nil {
		t.Fatalf("medicina_interna record failed: %v", err)
	}
	obs, err := actions.CreateSpecialtyRecord(ctx, actions.CreateSpecialtyRecordInput{
		TenantID:     tenant.ID,
		PacienteID:   55,
		AuthorUserID: doc.ID,
		SpecialtyKey: "obstetricia",
		Summary:      "Control prenatal 2do trimestre",
		Payload:      map[string]any{"sdg": "22", "riesgo_obstetrico": "bajo"},
	})
	if err != nil || obs.NormaRef != "NOM-007-SSA2-2016" {
		t.Fatalf("unexpected obstetricia record: rec=%+v err=%v", obs, err)
	}
	pf, err := actions.CreateSpecialtyRecord(ctx, actions.CreateSpecialtyRecordInput{
		TenantID:     tenant.ID,
		PacienteID:   55,
		AuthorUserID: doc.ID,
		SpecialtyKey: "planificacion_familiar",
		Summary:      "Consejería confidencial y colocación LARC",
		Payload:      map[string]any{"categoria_metodo": "larc_diu_implante", "consentimiento_firmado": "si"},
	})
	if err != nil || pf.NormaRef != "NOM-005-SSA-2026" {
		t.Fatalf("unexpected planificacion_familiar record: rec=%+v err=%v", pf, err)
	}
	if _, err := actions.CreateSpecialtyRecord(ctx, actions.CreateSpecialtyRecordInput{
		TenantID:     tenant.ID,
		PacienteID:   55,
		AuthorUserID: doc.ID,
		SpecialtyKey: "medicina_estetica",
		Summary:      "Aplicación estética tercio superior",
		Payload:      map[string]any{"zonas_faciales": "Frente, Entrecejo (Glabela)"},
	}); err != nil {
		t.Fatalf("medicina_estetica record failed: %v", err)
	}
	for _, tc := range []struct {
		key   string
		norma string
	}{
		{"anestesiologia", "NOM-006-SSA3-2011"},
		{"oncologia", "NOM-011-SSA3-2014 / NOM-041-SSA2-2011"},
		{"hemodialisis", "NOM-003-SSA3-2010"},
	} {
		rec, err := actions.CreateSpecialtyRecord(ctx, actions.CreateSpecialtyRecordInput{
			TenantID:     tenant.ID,
			PacienteID:   55,
			AuthorUserID: doc.ID,
			SpecialtyKey: tc.key,
			Summary:      "Registro " + tc.key,
		})
		if err != nil || rec.NormaRef != tc.norma {
			t.Fatalf("expected %s -> %s, got rec=%+v err=%v", tc.key, tc.norma, rec, err)
		}
	}

	// 3. Reject unsupported specialty
	if _, err := actions.CreateSpecialtyRecord(ctx, actions.CreateSpecialtyRecordInput{
		TenantID:     tenant.ID,
		PacienteID:   55,
		AuthorUserID: doc.ID,
		SpecialtyKey: "astrologia",
	}); err == nil {
		t.Fatalf("expected unsupported specialty to fail")
	}

	// 4. Verify SUIVE-1 aggregation includes E11 and K02
	now := time.Now().UTC()
	rows := actions.GenerateSUIVE1Report(ctx, tenant.ID, now.AddDate(0, 0, -7), now)
	if len(rows) < 2 {
		t.Fatalf("expected at least 2 SUIVE-1 CIE-10 rows, got %+v", rows)
	}

	// 5. Verify specialty catalog & Consultorio -> Specialty binding
	defs := actions.ListSpecialtyDefinitions()
	if len(defs) != 13 {
		t.Fatalf("expected 13 NOM specialty definitions, got %d", len(defs))
	}
	if _, err := actions.CreateTenantConsultorio(ctx, tenant.ID, nil, "Sala Inválida", "X-1", "inexistente"); err == nil {
		t.Fatalf("expected CreateTenantConsultorio to reject unsupported specialty")
	}
	consultorioID, err := actions.CreateTenantConsultorio(ctx, tenant.ID, nil, "Consultorio Obstetricia 1", "OB-1", "obstetricia")
	if err != nil || consultorioID <= 0 {
		t.Fatalf("expected valid consultorio creation, got id=%d err=%v", consultorioID, err)
	}
	resolved := actions.ResolveDefaultSpecialtyForPatient(ctx, tenant.ID, 999999)
	if resolved != "obstetricia" {
		t.Fatalf("expected default specialty from tenant consultorio 'obstetricia', got %q", resolved)
	}
}
