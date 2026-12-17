package webops

import (
	"strconv"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/legacy"
	"app/models"
	"app/tenancy"
)

type financePatientOption struct {
	ID        int64   `json:"id"`
	Nombres   string  `json:"nombres"`
	Apellidos *string `json:"apellidos"`
}

func FinanceIndex(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	liquidaciones, _ := legacy.ListLiquidacionesHonorarios(r, tenant.ID, 30)
	comisiones, _ := legacy.ListComisionesBancarias(r, tenant.ID)
	cotizaciones, _ := legacy.ListCotizaciones(r, tenant.ID, 30)
	periodos, _ := legacy.ListNominaPeriodos(r, tenant.ID, 20)
	corridas, _ := legacy.ListNominaCorridas(r, tenant.ID, 20)
	empleados, _ := legacy.ListEmpleadosSafe(r, tenant.ID, 50)
	patientQuery := strings.TrimSpace(r.URL.Query().Get("paciente_q"))
	patientRows, _ := legacy.ListPatients(r, tenant.ID, patientQuery, 100)
	sucursales, _ := legacy.ListTenantSucursales(r, tenant.ID)
	receipts, _ := actions.ListSalesReceipts(r, tenant.ID, 0, 40)
	socialProfile := actions.GetTenantSocialProfile(r, tenant.ID)

	// Los selectores de finanzas solo necesitan id y nombre; no se envían otros datos del paciente.
	patients := make([]financePatientOption, 0, len(patientRows)+1)
	for _, p := range patientRows {
		patients = append(patients, financePatientOption{ID: p.ID, Nombres: p.Nombres, Apellidos: p.Apellidos})
	}

	selectedPacienteID, _ := strconv.ParseInt(strings.TrimSpace(r.URL.Query().Get("paciente_id")), 10, 64)
	var patientAccount *actions.PatientUnifiedFinancialAccount
	if selectedPacienteID > 0 {
		var selected *financePatientOption
		for i := range patients {
			if patients[i].ID == selectedPacienteID {
				selected = &patients[i]
				break
			}
		}
		if selected == nil {
			// El paciente elegido puede quedar fuera de la búsqueda actual; se agrega para no perderlo.
			if det, err := legacy.GetPatientDetail(r, tenant.ID, selectedPacienteID); err == nil {
				patients = append(patients, financePatientOption{ID: det.ID, Nombres: det.Nombres, Apellidos: det.Apellidos})
				selected = &patients[len(patients)-1]
			} else {
				selectedPacienteID = 0
			}
		}
		if selected != nil {
			pacName := strings.TrimSpace(selected.Nombres)
			if selected.Apellidos != nil && *selected.Apellidos != "" {
				pacName += " " + strings.TrimSpace(*selected.Apellidos)
			}
			acc := actions.GetPatientUnifiedFinancialAccount(r, tenant.ID, selectedPacienteID, pacName)
			patientAccount = &acc
		}
	}

	return inertia.Render("Finance/Index", inertia.Props{
		"liquidaciones":        liquidaciones,
		"comisiones":           comisiones,
		"cotizaciones":         cotizaciones,
		"periodos":             periodos,
		"corridas":             corridas,
		"empleados":            empleados,
		"patients":             patients,
		"sucursales":           sucursales,
		"sales_receipts":       receipts,
		"social_profile":       socialProfile,
		"selected_paciente_id": selectedPacienteID,
		"paciente_q":           patientQuery,
		"patient_account":      patientAccount,
	})
}

func FinanceStoreCotizacion(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	subtotal, _ := strconv.ParseFloat(r.FormValue("subtotal"), 64)
	iva, _ := strconv.ParseFloat(r.FormValue("iva"), 64)
	total, _ := strconv.ParseFloat(r.FormValue("total"), 64)
	if total <= 0 {
		total = subtotal + iva
	}
	if total <= 0 {
		return web.Redirect("/finanzas")
	}
	if _, err := legacy.CreateCotizacion(r, tenant.ID, user.ID, legacy.CreateCotizacionInput{
		ProspectoNombre: strings.TrimSpace(r.FormValue("prospecto_nombre")),
		Subtotal:        subtotal,
		IVA:             iva,
		Total:           total,
		Notas:           strings.TrimSpace(r.FormValue("notas")),
	}); err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/finanzas")
	}
	inertia.Flash(r, "toast", "Cotización clínica generada con huella SHA-256.")
	return web.Redirect("/finanzas")
}

func FinanceApproveCorrida(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	id, err := r.PathInt("corrida")
	if err != nil || id <= 0 {
		return web.Redirect("/finanzas")
	}
	if _, err := legacy.ApproveNominaCorrida(r, tenant.ID, id, user.ID); err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/finanzas")
	}
	inertia.Flash(r, "toast", "Corrida de nómina aprobada correctamente.")
	return web.Redirect("/finanzas")
}

func ComprasIndex(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	proveedores, _ := legacy.ListComprasProveedores(r, tenant.ID)
	ordenes, _ := legacy.ListComprasOrdenes(r, tenant.ID, 40)
	almacenes, _ := legacy.ListFarmaciaAlmacenes(r, tenant.ID)
	articulos, _ := legacy.ListArticulosGenerales(r, tenant.ID, 50)

	return inertia.Render("Compras/Index", inertia.Props{
		"proveedores": proveedores,
		"ordenes":     ordenes,
		"almacenes":   almacenes,
		"articulos":   articulos,
	})
}

func ComprasStoreProveedor(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	razon := strings.TrimSpace(r.FormValue("razon_social"))
	if razon == "" {
		return web.Redirect("/compras")
	}
	if _, err := legacy.CreateComprasProveedor(r, tenant.ID, legacy.CreateProveedorInput{
		RazonSocial:     razon,
		NombreComercial: strings.TrimSpace(r.FormValue("nombre_comercial")),
		RFC:             strings.TrimSpace(r.FormValue("rfc")),
	}); err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/compras")
	}
	inertia.Flash(r, "toast", "Proveedor registrado correctamente.")
	return web.Redirect("/compras")
}

func ComprasReceiveOrden(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	id, err := r.PathInt("orden")
	if err != nil || id <= 0 {
		return web.Redirect("/compras")
	}
	if _, err := legacy.ReceiveCompraOrden(r, tenant.ID, id, user.ID); err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/compras")
	}
	inertia.Flash(r, "toast", "Orden de compra marcada como recibida.")
	return web.Redirect("/compras")
}
