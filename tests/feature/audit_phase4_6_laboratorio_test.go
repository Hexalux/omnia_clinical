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

func TestPhase46LaboratorioCatalogoMuestrasConveniosConciliacion(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	uniq := time.Now().UnixNano() % 1000000

	tenant := models.Tenant{Name: "Clínica Lab 4.6", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatal(err)
	}
	user := client.Create(factories.User)
	_ = model.Update(ctx, &user, db.Values{"tenant_id": tenant.ID, "role": "admin"})
	user, _ = model.Find[models.User](ctx, user.ID)
	grantFullAccess(ctx, tenant.ID, user.ID)
	seedLegacyTenantAndUser(t, ctx, tenant, user)

	client.ActingAs(&user).Get("/laboratorio").AssertStatus(http.StatusOK)

	// 1. Estudio + Proveedor + Convenio
	estCode := fmt.Sprintf("BH-%d", uniq)
	client.ActingAs(&user).Post("/laboratorio/estudios", url.Values{
		"codigo":       {estCode},
		"nombre":       {"Biometría Hemática Completa"},
		"area":         {"Hematología"},
		"muestra_tipo": {"sangre_edta"},
		"precio_base":  {"320.00"},
	}).AssertRedirect("/laboratorio")

	client.ActingAs(&user).Post("/laboratorio/proveedores", url.Values{
		"nombre":            {"Lab Referencia Nacional"},
		"rfc":               {"LRN010101AAA"},
		"sla_entrega_horas": {"12"},
	}).AssertRedirect("/laboratorio")

	estudios, _ := legacy.ListLabEstudios(ctx, tenant.ID, 50)
	provs, _ := legacy.ListLabProveedores(ctx, tenant.ID)
	var estudioID int64
	for _, e := range estudios {
		if e.Codigo == estCode {
			estudioID = e.ID
			break
		}
	}
	if estudioID == 0 || len(provs) == 0 {
		t.Fatalf("expected estudio & proveedor created")
	}

	client.ActingAs(&user).Post("/laboratorio/convenios", url.Values{
		"proveedor_id":   {fmt.Sprintf("%d", provs[0].ID)},
		"estudio_id":     {fmt.Sprintf("%d", estudioID)},
		"codigo_externo": {"EXT-BH01"},
		"costo_pactado":  {"140.00"},
		"sla_horas":      {"12"},
	}).AssertRedirect("/laboratorio")

	// 2. Orden + Partida + Muestra lifecycle (tomada -> enviar -> recibir -> procesar) + Conciliación
	pat, _ := legacy.CreatePatient(ctx, tenant.ID, legacy.CreatePatientInput{
		Nombres:         "Sofía",
		Apellidos:       "Lara Ruiz",
		FechaNacimiento: "1995-02-11",
		Sexo:            "F",
	})
	ord, err := legacy.CreateLabOrder(ctx, tenant.ID, user.ID, legacy.CreateLabOrderInput{
		PacienteID:           pat.ID,
		Prioridad:            "normal",
		IndicacionesClinicas: "Ayuno 8 horas",
	})
	if err != nil {
		t.Fatalf("CreateLabOrder: %v", err)
	}

	part, err := legacy.CreateLabOrdenPartida(ctx, tenant.ID, ord.ID, estudioID)
	if err != nil {
		t.Fatalf("CreateLabOrdenPartida: %v", err)
	}

	client.ActingAs(&user).Post(fmt.Sprintf("/laboratorio/ordenes/%d/muestras", ord.ID), url.Values{
		"partida_id":   {fmt.Sprintf("%d", part.ID)},
		"muestra_tipo": {"sangre_edta"},
	}).AssertRedirect("/laboratorio")

	muestras, _ := legacy.ListLabMuestras(ctx, tenant.ID, 10)
	if len(muestras) == 0 {
		t.Fatalf("expected muestra created")
	}
	mID := muestras[0].ID
	for _, action := range []string{"enviar", "recibir", "procesar"} {
		client.ActingAs(&user).Post(fmt.Sprintf("/laboratorio/muestras/%d/%s", mID, action), nil).
			AssertRedirect("/laboratorio")
	}

	muestrasAfter, _ := legacy.ListLabMuestras(ctx, tenant.ID, 10)
	if len(muestrasAfter) == 0 || muestrasAfter[0].Estado != "procesada" {
		t.Fatalf("expected muestra estado=procesada, got %+v", muestrasAfter)
	}

	client.ActingAs(&user).Post(fmt.Sprintf("/laboratorio/partidas/%d/conciliar", part.ID), url.Values{
		"referencia": {"FAC-MAQ-2026-01"},
	}).AssertRedirect("/laboratorio")
}
