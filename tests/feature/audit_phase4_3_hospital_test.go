package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/legacy"
	"app/models"
	"app/tests"
)

func TestPhase43HospitalCuentasTrasladosUrgenciasQuirofano(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	uniq := time.Now().UnixNano() % 1000000

	tenant := models.Tenant{Name: "Clínica Hospital 4.3", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatal(err)
	}
	user := client.Create(factories.User)
	_ = model.Update(ctx, &user, db.Values{"tenant_id": tenant.ID, "role": "admin"})
	user, _ = model.Find[models.User](ctx, user.ID)
	grantFullAccess(ctx, tenant.ID, user.ID)
	seedLegacyTenantAndUser(t, ctx, tenant, user)

	pat, _ := legacy.CreatePatient(ctx, tenant.ID, legacy.CreatePatientInput{
		Nombres:         "Elena",
		Apellidos:       "Torres Gil",
		FechaNacimiento: "1980-08-22",
		Sexo:            "F",
	})
	bedA, _ := legacy.CreateHospitalBed(ctx, tenant.ID, legacy.CreateHospitalBedInput{Area: "Piso 1", Codigo: fmt.Sprintf("C-%d-A", uniq)})
	bedB, _ := legacy.CreateHospitalBed(ctx, tenant.ID, legacy.CreateHospitalBedInput{Area: "UCI", Codigo: fmt.Sprintf("C-%d-B", uniq)})
	adm, err := legacy.AdmitHospitalPatient(ctx, tenant.ID, legacy.CreateHospitalAdmissionInput{
		PacienteID: pat.ID,
		CamaID:     bedA.ID,
	})
	if err != nil {
		t.Fatalf("AdmitHospitalPatient: %v", err)
	}

	// 1. Transfer bed A -> bed B + nursing care + printable epicrisis
	client.ActingAs(&user).Post(fmt.Sprintf("/hospital/admisiones/%d/traslados", adm.ID), url.Values{
		"cama_destino_id": {fmt.Sprintf("%d", bedB.ID)},
		"motivo":          {"Vigilancia en UCI"},
	}).AssertRedirect("/hospital")

	client.ActingAs(&user).Post(fmt.Sprintf("/hospital/admisiones/%d/cuidados", adm.ID), url.Values{
		"tipo":        {"enfermeria"},
		"descripcion": {"Canalización periférica y monitoreo continuo."},
	}).AssertRedirect("/hospital")

	client.ActingAs(&user).Get(fmt.Sprintf("/hospital/admisiones/%d/epicrisis", adm.ID)).
		AssertOK().AssertSee("Canalización periférica")

	// 2. Patient account: charge $1500 -> payment $1500 -> liquidated + print
	client.ActingAs(&user).Post("/hospital/cuentas/cargos", url.Values{
		"paciente_id": {fmt.Sprintf("%d", pat.ID)},
		"admision_id": {fmt.Sprintf("%d", adm.ID)},
		"rubro":       {"hospitalizacion"},
		"concepto":    {"Día cama UCI"},
		"importe":     {"1500.00"},
	}).AssertOK()

	cuentas, err := legacy.ListCuentasPaciente(ctx, tenant.ID, 10)
	if err != nil || len(cuentas) == 0 {
		t.Fatalf("expected cuenta paciente, got %d err=%v", len(cuentas), err)
	}
	cuentaID := cuentas[0].ID

	client.ActingAs(&user).GetJSON(fmt.Sprintf("/hospital/cuentas/%d", cuentaID)).AssertOK()
	client.ActingAs(&user).Get(fmt.Sprintf("/hospital/cuentas/%d/imprimir", cuentaID)).AssertOK().AssertSee("Día cama UCI")

	client.ActingAs(&user).Post(fmt.Sprintf("/hospital/cuentas/%d/pagos", cuentaID), url.Values{
		"importe":    {"1500.00"},
		"metodo":     {"tarjeta"},
		"referencia": {"AUTH-9988"},
	}).AssertOK()

	ctaAfter, _, _, _ := legacy.GetCuentaDetail(ctx, tenant.ID, cuentaID)
	if ctaAfter.Estado != "liquidada" || ctaAfter.Saldo != 0 {
		t.Fatalf("expected cuenta liquidada saldo=0, got estado=%s saldo=%.2f", ctaAfter.Estado, ctaAfter.Saldo)
	}

	// 3. Interconsultas: create -> accept -> respond
	client.ActingAs(&user).Post("/hospital/interconsultas", url.Values{
		"paciente_id":  {fmt.Sprintf("%d", pat.ID)},
		"especialidad": {"Cardiología"},
		"prioridad":    {"alta"},
		"motivo":       {"Valoración preoperatoria"},
	}).AssertRedirect("/hospital")

	ics, _ := legacy.ListInterconsultas(ctx, tenant.ID, 10)
	if len(ics) == 0 {
		t.Fatalf("expected interconsulta created")
	}
	client.ActingAs(&user).Post(fmt.Sprintf("/hospital/interconsultas/%d/aceptar", ics[0].ID), nil).AssertRedirect("/hospital")
	client.ActingAs(&user).Post(fmt.Sprintf("/hospital/interconsultas/%d/responder", ics[0].ID), url.Values{
		"respuesta": {"Riesgo quirúrgico Goldman I, apta para cirugía."},
	}).AssertRedirect("/hospital")

	// 4. Urgencias: create -> observacion -> resolver
	client.ActingAs(&user).Post("/urgencias/episodios", url.Values{
		"paciente_id": {fmt.Sprintf("%d", pat.ID)},
		"prioridad":   {"amarillo"},
		"motivo":      {"Dolor abdominal agudo"},
	}).AssertRedirect("/hospital")

	eps, _ := legacy.ListUrgencias(ctx, tenant.ID, 10)
	if len(eps) == 0 {
		t.Fatalf("expected urgencias episode")
	}
	client.ActingAs(&user).Post(fmt.Sprintf("/urgencias/episodios/%d/observacion", eps[0].ID), nil).AssertRedirect("/hospital")
	client.ActingAs(&user).Post(fmt.Sprintf("/urgencias/episodios/%d/resolver", eps[0].ID), url.Values{
		"disposicion": {"Ingreso a quirófano"},
	}).AssertRedirect("/hospital")

	// 5. Quirófano: view -> create -> update
	client.ActingAs(&user).Get("/quirofanos").AssertStatus(http.StatusOK)
	client.ActingAs(&user).Post("/quirofanos/casos", url.Values{
		"paciente_id":   {fmt.Sprintf("%d", pat.ID)},
		"sala":          {"QX-2"},
		"procedimiento": {"Apendicectomía laparoscópica"},
	}).AssertRedirect("/quirofanos")

	casos, _ := legacy.ListQuirofanoCasos(ctx, tenant.ID, 10)
	if len(casos) == 0 {
		t.Fatalf("expected quirofano caso")
	}
	client.ActingAs(&user).Post(fmt.Sprintf("/quirofanos/casos/%d", casos[0].ID), url.Values{
		"estado":              {"finalizado"},
		"nota_postoperatoria": {"Procedimiento sin complicaciones, sangrado mínimo."},
	}).AssertRedirect("/quirofanos")
}
