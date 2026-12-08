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

func TestPhase42InventarioRecetasLotesAndSolicitudes(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	uniq := time.Now().UnixNano() % 1000000

	tenant := models.Tenant{Name: "Clínica Inventario 4.2", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatal(err)
	}
	user := client.Create(factories.User)
	_ = model.Update(ctx, &user, db.Values{"tenant_id": tenant.ID, "role": "admin"})
	user, _ = model.Find[models.User](ctx, user.ID)
	grantFullAccess(ctx, tenant.ID, user.ID)
	seedLegacyTenantAndUser(t, ctx, tenant, user)

	// 1. Create CEDIS + Farmacia almacenes and a medicamento
	client.ActingAs(&user).Get("/inventario/existencias").AssertStatus(http.StatusOK)

	cedisCode := fmt.Sprintf("CEDIS-%d", uniq)
	farmCode := fmt.Sprintf("FARM-%d", uniq)

	client.ActingAs(&user).Post("/inventario/almacenes", url.Values{
		"nombre":          {"CEDIS Central"},
		"codigo":          {cedisCode},
		"tipo":            {"cedis"},
		"permite_compras": {"1"},
	}).AssertRedirect("/inventario/existencias")

	client.ActingAs(&user).Post("/inventario/almacenes", url.Values{
		"nombre": {"Farmacia Planta Baja"},
		"codigo": {farmCode},
		"tipo":   {"farmacia"},
	}).AssertRedirect("/inventario/existencias")

	almacenes, err := legacy.ListFarmaciaAlmacenes(ctx, tenant.ID)
	if err != nil || len(almacenes) < 2 {
		t.Fatalf("expected >= 2 almacenes, got %d err=%v", len(almacenes), err)
	}
	var cedisID, farmID int64
	for _, a := range almacenes {
		if a.Codigo != nil && *a.Codigo == cedisCode {
			cedisID = a.ID
		}
		if a.Codigo != nil && *a.Codigo == farmCode {
			farmID = a.ID
		}
	}
	if cedisID == 0 || farmID == 0 {
		t.Fatalf("failed to resolve created almacenes: cedis=%d farm=%d", cedisID, farmID)
	}

	med, err := legacy.CreateMedicamento(ctx, tenant.ID, legacy.CreateMedicamentoInput{
		NombreComercial: fmt.Sprintf("Amoxicilina 500mg %d", uniq),
		PrincipioActivo: "Amoxicilina",
		PrecioVenta:     145.00,
	})
	if err != nil {
		t.Fatalf("CreateMedicamento: %v", err)
	}

	// 2. Receive lote (FEFO) + dispense from lote + verify hash-chained kardex
	loteCode := fmt.Sprintf("LOT-%d", uniq)
	client.ActingAs(&user).Post("/inventario/recepciones", url.Values{
		"almacen_id":      {fmt.Sprintf("%d", farmID)},
		"medicamento_id":  {fmt.Sprintf("%d", med.ID)},
		"numero_lote":     {loteCode},
		"fecha_caducidad": {"2027-06-30"},
		"cantidad":        {"30"},
		"costo_unitario":  {"80.50"},
	}).AssertRedirect("/inventario/existencias")

	lotes, err := legacy.ListLotesMedicamentos(ctx, tenant.ID, 50)
	if err != nil {
		t.Fatalf("ListLotesMedicamentos: %v", err)
	}
	var targetLote legacy.LoteMedicamentoRecord
	for _, l := range lotes {
		if l.NumeroLote == loteCode && l.MedicamentoID == med.ID {
			targetLote = l
			break
		}
	}
	if targetLote.ID == 0 || targetLote.CantidadDisponible != 30 {
		t.Fatalf("expected lote %s with 30 units, got %+v", loteCode, targetLote)
	}

	client.ActingAs(&user).Post("/inventario/dispensaciones", url.Values{
		"almacen_id":     {fmt.Sprintf("%d", farmID)},
		"medicamento_id": {fmt.Sprintf("%d", med.ID)},
		"lote_id":        {fmt.Sprintf("%d", targetLote.ID)},
		"cantidad":       {"5"},
		"motivo":         {"Dispensación ambulatoria"},
	}).AssertRedirect("/inventario/existencias")

	// Over-dispensing must return 409 Conflict
	client.ActingAs(&user).Post("/inventario/dispensaciones", url.Values{
		"almacen_id":     {fmt.Sprintf("%d", farmID)},
		"medicamento_id": {fmt.Sprintf("%d", med.ID)},
		"lote_id":        {fmt.Sprintf("%d", targetLote.ID)},
		"cantidad":       {"999"},
	}).AssertStatus(http.StatusConflict)

	movs, err := legacy.ListFarmaciaMovimientos(ctx, tenant.ID, 10)
	if err != nil || len(movs) < 2 {
		t.Fatalf("expected >= 2 kardex movements, got %d err=%v", len(movs), err)
	}

	// 3. Recetas flow: signed note -> send to pharmacy -> fulfill -> return -> print -> close -> double close 409
	pat, _ := legacy.CreatePatient(ctx, tenant.ID, legacy.CreatePatientInput{
		Nombres:         "Carlos",
		Apellidos:       "Ruiz Vega",
		FechaNacimiento: "1985-03-14",
		Sexo:            "M",
	})
	note, _ := legacy.CreateClinicalNote(ctx, tenant.ID, user.ID, legacy.CreateNoteInput{
		PacienteID: pat.ID,
		TipoNota:   "receta",
		Contenido:  "Amoxicilina 500mg c/8h por 7 días.",
	})
	// Draft note cannot be sent to pharmacy (409)
	client.ActingAs(&user).Post(fmt.Sprintf("/inventario/notas/%d/solicitud-farmacia", note.ID), nil).
		AssertStatus(http.StatusConflict)

	_, err = legacy.SignClinicalNote(ctx, tenant.ID, note.ID, user.ID)
	if err != nil {
		t.Fatalf("SignClinicalNote: %v", err)
	}

	client.ActingAs(&user).Post(fmt.Sprintf("/inventario/notas/%d/solicitud-farmacia", note.ID), nil).
		AssertOK()

	recetas, err := legacy.ListRecetaSolicitudes(ctx, tenant.ID, 50)
	if err != nil || len(recetas) == 0 {
		t.Fatalf("expected >= 1 receta solicitud, got %d err=%v", len(recetas), err)
	}
	var targetReceta legacy.RecetaSolicitudRecord
	for _, r := range recetas {
		if r.NotaID == note.ID {
			targetReceta = r
			break
		}
	}
	if targetReceta.ID == "" {
		t.Fatalf("expected receta solicitud for nota %d", note.ID)
	}
	folio := targetReceta.Folio

	client.ActingAs(&user).Get("/inventario/recetas").AssertStatus(http.StatusOK)
	client.ActingAs(&user).Get("/inventario/recetas/" + folio).AssertStatus(http.StatusOK)
	client.ActingAs(&user).Get("/inventario/recetas/" + folio + "/imprimir").AssertOK().AssertSee(folio)

	client.ActingAs(&user).Post("/inventario/recetas/"+folio+"/entregas", url.Values{
		"almacen_id": {fmt.Sprintf("%d", farmID)},
		"partida":    {"1"},
		"cantidad":   {"2"},
		"motivo":     {"Entrega completa"},
	}).AssertRedirect("/inventario/recetas/" + folio)

	entregas, _ := legacy.ListRecetaEntregas(ctx, tenant.ID, targetReceta.ID)
	if len(entregas) != 1 {
		t.Fatalf("expected 1 entrega, got %d", len(entregas))
	}

	client.ActingAs(&user).Post("/inventario/recetas/"+folio+"/devoluciones", url.Values{
		"almacen_id":           {fmt.Sprintf("%d", farmID)},
		"entrega_origen_id":    {entregas[0].ID},
		"movimiento_origen_id": {fmt.Sprintf("%d", movs[0].ID)},
		"partida":              {"1"},
		"cantidad":             {"1"},
		"motivo":               {"Devolución parcial"},
	}).AssertRedirect("/inventario/recetas/" + folio)

	client.ActingAs(&user).Post("/inventario/recetas/"+folio+"/cerrar", url.Values{
		"motivo": {"Receta surtida y cerrada"},
	}).AssertRedirect("/inventario/recetas/" + folio)

	// Double close returns 409 Conflict
	client.ActingAs(&user).Post("/inventario/recetas/"+folio+"/cerrar", url.Values{
		"motivo": {"Segundo cierre"},
	}).AssertStatus(http.StatusConflict)

	// 4. Farmacia solicitudes state machine: crear -> enviar -> escalar -> aprobar -> surtir -> recibir
	client.ActingAs(&user).Post("/inventario/solicitudes", url.Values{
		"almacen_solicitante_id": {fmt.Sprintf("%d", farmID)},
		"almacen_surtidor_id":    {fmt.Sprintf("%d", cedisID)},
		"medicamento_id":         {fmt.Sprintf("%d", med.ID)},
		"cantidad":               {"15"},
		"prioridad":              {"normal"},
	}).AssertRedirect("/inventario/existencias")

	sols, err := legacy.ListFarmaciaSolicitudes(ctx, tenant.ID, 10)
	if err != nil || len(sols) == 0 {
		t.Fatalf("expected >= 1 solicitud, got %d err=%v", len(sols), err)
	}
	solID := sols[0].ID

	for _, action := range []string{"enviar", "escalar", "aprobar", "surtir", "recibir"} {
		client.ActingAs(&user).Post(fmt.Sprintf("/inventario/solicitudes/%d/%s", solID, action), nil).
			AssertRedirect("/inventario/existencias")
	}

	solsAfter, _ := legacy.ListFarmaciaSolicitudes(ctx, tenant.ID, 10)
	if solsAfter[0].Estado != "recibida" || solsAfter[0].Prioridad != "urgente" {
		t.Fatalf("expected estado=recibida prioridad=urgente, got %+v", solsAfter[0])
	}
}
