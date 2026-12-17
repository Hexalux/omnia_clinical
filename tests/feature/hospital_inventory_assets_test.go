package feature_test

import (
	"testing"

	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/tests"
)

func TestHospitalInventoryAssetsCEYEAndLinen(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Hospital Activos Test", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatalf("create tenant: %v", err)
	}

	// 1. Serialized hospital assets (bed, stretcher, mattress, stethoscope)
	asset, err := actions.CreateHospitalAsset(ctx, actions.CreateHospitalAssetInput{
		TenantID:             tenant.ID,
		CodigoActivo:         "COL-201",
		NumeroSerie:          "SN-MAT-8899",
		Nombre:               "Colchón Antiescaras Neumático",
		Categoria:            "colchon",
		Ubicacion:            "Habitación 201",
		TarifaDia:            250,
		ProximoMantenimiento: "2027-06-01",
		VidaUtilHasta:        "2029-12-31",
	})
	if err != nil || asset.Estado != "disponible" {
		t.Fatalf("unexpected hospital asset: rec=%+v err=%v", asset, err)
	}
	if err := actions.UpdateHospitalAssetStatus(ctx, tenant.ID, asset.ID, "sanitizacion", "Central Sanitización", ""); err != nil {
		t.Fatalf("update asset status failed: %v", err)
	}

	// 2. CEyE Surgical Instrument Tray + missing-piece detection
	tray, err := actions.CreateCEYEInstrumentTray(ctx, actions.CreateCEYETrayInput{
		TenantID:      tenant.ID,
		Codigo:        "CEYE-CG-01",
		Nombre:        "Charola Cirugía General",
		Especialidad:  "Cirugía General",
		PiezasTotales: 28,
		LoteAutoclave: "AUT-2026-12",
	})
	if err != nil || tray.Estado != "esteril_disponible" {
		t.Fatalf("unexpected tray: rec=%+v err=%v", tray, err)
	}
	// Return with 27/28 pieces must auto-flag as incompleto
	inc, err := actions.TransitionCEYETrayStatus(ctx, tenant.ID, tray.ID, "sucio_recepcion", 27, "", "", "CEyE")
	if err != nil || inc.Estado != "incompleto" {
		t.Fatalf("expected tray with missing piece to be flagged 'incompleto', got rec=%+v err=%v", inc, err)
	}

	// 3. Linen / Laundry 4-bucket circulating stock
	linen, err := actions.CreateLinenItem(ctx, tenant.ID, "ROP-SAB-01", "Sábana clínica individual", "sabana", 40, 10, "")
	if err != nil || linen.QtyLimpioAlmacen != 40 {
		t.Fatalf("unexpected linen item: rec=%+v err=%v", linen, err)
	}
	linen, err = actions.MoveLinenStock(ctx, tenant.ID, linen.ID, "dotar_piso", 12)
	if err != nil || linen.QtyLimpioAlmacen != 28 || linen.QtyEnHabitaciones != 12 {
		t.Fatalf("dotar_piso mismatch: %+v err=%v", linen, err)
	}
	linen, err = actions.MoveLinenStock(ctx, tenant.ID, linen.ID, "enviar_lavanderia", 10)
	if err != nil || linen.QtyEnHabitaciones != 2 || linen.QtySucioLavanderia != 10 {
		t.Fatalf("enviar_lavanderia mismatch: %+v err=%v", linen, err)
	}
	linen, err = actions.MoveLinenStock(ctx, tenant.ID, linen.ID, "recibir_lavanderia", 9)
	if err != nil || linen.QtyLimpioAlmacen != 37 || linen.QtySucioLavanderia != 1 {
		t.Fatalf("recibir_lavanderia mismatch: %+v err=%v", linen, err)
	}
	linen, err = actions.MoveLinenStock(ctx, tenant.ID, linen.ID, "baja_merma", 1)
	if err != nil || linen.QtyMermaBaja != 1 {
		t.Fatalf("baja_merma mismatch: %+v err=%v", linen, err)
	}
}
