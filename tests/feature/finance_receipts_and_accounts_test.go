package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/tests"
)

func TestFinanceSalesReceiptAndUnifiedPatientAccount(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Clínica Omnia Finanzas", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatalf("create tenant: %v", err)
	}

	// 1. Configure clinic social media & footer message
	fb := "@clinicaomnia"
	ig := "@omnia.salud"
	if _, err := actions.SaveTenantSocialProfile(ctx, actions.TenantSocialProfile{
		TenantID:   tenant.ID,
		Facebook:   &fb,
		Instagram:  &ig,
		MensajePie: "¡Gracias por su compra!",
	}); err != nil {
		t.Fatalf("save social profile failed: %v", err)
	}

	// 2. Fast walk-in sale without invoice (Público en General)
	walkIn, err := actions.CreateSalesReceipt(ctx, actions.CreateSalesReceiptInput{
		TenantID:          tenant.ID,
		ClinicaNombre:     tenant.Name,
		SucursalDireccion: "Av. Central 123, Tuxtla Gutiérrez",
		SucursalTelefono:  "961 100 2030",
		MetodoPago:        "efectivo",
		Items: []actions.SalesReceiptLine{
			{Cantidad: 2, Tipo: "producto", Descripcion: "Paracetamol 500mg caja", PrecioUnitario: 65},
			{Cantidad: 1, Tipo: "servicio", Descripcion: "Curación simple", PrecioUnitario: 250},
		},
	})
	if err != nil || !strings.HasPrefix(walkIn.Folio, "NV-") || walkIn.Total != 380 || walkIn.ClienteNombre != "Público en General" {
		t.Fatalf("unexpected walk-in receipt: rec=%+v err=%v", walkIn, err)
	}

	// 3. Print receipt HTML must include clinic, address, phone, unique folio, items, sum, thanks & socials
	htmlDoc, err := actions.RenderSalesReceiptHTML(walkIn)
	if err != nil {
		t.Fatalf("RenderSalesReceiptHTML failed: %v", err)
	}
	for _, needle := range []string{
		"Clínica Omnia Finanzas", "Av. Central 123", "961 100 2030",
		walkIn.Folio, "Paracetamol 500mg caja", "380.00", "¡Gracias por su compra!", "@clinicaomnia", "@omnia.salud",
	} {
		if !strings.Contains(htmlDoc, needle) {
			t.Fatalf("expected sales receipt HTML to contain %q", needle)
		}
	}

	// 4. Patient receipt requesting invoice must reject missing RFC, then succeed with fiscal data
	pid := int64(99)
	if _, err := actions.CreateSalesReceipt(ctx, actions.CreateSalesReceiptInput{
		TenantID:        tenant.ID,
		PacienteID:      &pid,
		RequiereFactura: true,
		Items:           []actions.SalesReceiptLine{{Cantidad: 1, Tipo: "tratamiento", Descripcion: "Limpieza dental", PrecioUnitario: 900}},
	}); err == nil {
		t.Fatalf("expected missing RFC/razon_social to fail when requiere_factura=true")
	}

	invoiced, err := actions.CreateSalesReceipt(ctx, actions.CreateSalesReceiptInput{
		TenantID:           tenant.ID,
		PacienteID:         &pid,
		RequiereFactura:    true,
		FacturaRazonSocial: "Ana Sofía Morales",
		FacturaRFC:         "MORA900101ABC",
		AplicarIVA:         true,
		Items:              []actions.SalesReceiptLine{{Cantidad: 1, Tipo: "tratamiento", Descripcion: "Limpieza dental", PrecioUnitario: 1000}},
	})
	if err != nil || invoiced.BillingCustomerID == nil || invoiced.Total != 1160 {
		t.Fatalf("unexpected invoiced receipt: rec=%+v err=%v", invoiced, err)
	}

	// 5. Option A unified financial account for patient #99
	acc := actions.GetPatientUnifiedFinancialAccount(ctx, tenant.ID, pid, "Ana Sofía Morales")
	if acc.TotalPagadoAmbulatorio != 1160 || len(acc.Timeline) == 0 {
		t.Fatalf("unexpected unified account: %+v", acc)
	}
}
