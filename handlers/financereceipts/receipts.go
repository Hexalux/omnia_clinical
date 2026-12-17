package financereceipts

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/legacy"
	"app/models"
	"app/tenancy"
)

func StoreReceipt(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	user := models.CurrentUser(r)

	var items []actions.SalesReceiptLine
	if raw := strings.TrimSpace(r.FormValue("items_json")); raw != "" {
		if err := json.Unmarshal([]byte(raw), &items); err != nil {
			inertia.Flash(r, "toast", "Formato de conceptos inválido.")
			return web.Redirect("/finanzas")
		}
	}

	var pacienteID, sucursalID, createdBy *int64
	clienteNombre := strings.TrimSpace(r.FormValue("cliente_nombre"))
	if pid, err := strconv.ParseInt(strings.TrimSpace(r.FormValue("paciente_id")), 10, 64); err == nil && pid > 0 {
		// Only link patients that belong to this clinic.
		pat, perr := legacy.GetPatientDetail(r, tenant.ID, pid)
		if perr != nil {
			// Un paciente elegido que no se encuentra no debe convertirse en venta de mostrador.
			if db.IsNotFound(perr) {
				inertia.Flash(r, "toast", "El paciente seleccionado no existe en esta clínica; la nota no se guardó.")
			} else {
				inertia.Flash(r, "toast", "No se pudo verificar el paciente; la nota no se guardó. Intenta de nuevo.")
			}
			return web.Redirect("/finanzas")
		}
		pacienteID = &pid
		if clienteNombre == "" {
			clienteNombre = strings.TrimSpace(pat.Nombres)
			if pat.Apellidos != nil && *pat.Apellidos != "" {
				clienteNombre += " " + strings.TrimSpace(*pat.Apellidos)
			}
		}
	}

	sucDir := ""
	sucTel := ""
	sucursales, _ := legacy.ListTenantSucursales(r, tenant.ID)
	reqSucID, _ := strconv.ParseInt(strings.TrimSpace(r.FormValue("sucursal_id")), 10, 64)
	for _, s := range sucursales {
		if (reqSucID > 0 && s.ID == reqSucID) || (reqSucID <= 0 && s.IsActive && sucursalID == nil) {
			id := s.ID
			sucursalID = &id
			if s.Direccion != nil {
				sucDir = *s.Direccion
			}
			if s.Telefono != nil {
				sucTel = *s.Telefono
			}
		}
	}
	if user != nil {
		id := user.ID
		createdBy = &id
	}

	aplicarIVA := r.FormValue("aplicar_iva") == "1" || r.FormValue("aplicar_iva") == "true" || r.FormValue("aplicar_iva") == "on"
	reqFactura := r.FormValue("requiere_factura") == "1" || r.FormValue("requiere_factura") == "true" || r.FormValue("requiere_factura") == "on"

	rec, err := actions.CreateSalesReceipt(r, actions.CreateSalesReceiptInput{
		TenantID:           tenant.ID,
		SucursalID:         sucursalID,
		PacienteID:         pacienteID,
		CreatedByUserID:    createdBy,
		ClinicaNombre:      tenant.Name,
		SucursalDireccion:  sucDir,
		SucursalTelefono:   sucTel,
		ClienteNombre:      clienteNombre,
		MetodoPago:         r.FormValue("metodo_pago"),
		AplicarIVA:         aplicarIVA,
		RequiereFactura:    reqFactura,
		FacturaRazonSocial: r.FormValue("factura_razon_social"),
		FacturaRFC:         r.FormValue("factura_rfc"),
		FacturaRegimen:     r.FormValue("factura_regimen"),
		FacturaCP:          r.FormValue("factura_cp"),
		FacturaUsoCFDI:     r.FormValue("factura_uso_cfdi"),
		FacturaEmail:       r.FormValue("factura_email"),
		FacturaTelefono:    r.FormValue("factura_telefono"),
		Items:              items,
		Notas:              r.FormValue("notas"),
	})
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/finanzas")
	}

	inertia.Flash(r, "toast", "Nota de venta "+rec.Folio+" emitida correctamente.")
	if pacienteID != nil && *pacienteID > 0 {
		return web.Redirect("/finanzas?paciente_id=" + strconv.FormatInt(*pacienteID, 10))
	}
	return web.Redirect("/finanzas")
}

func PrintReceipt(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	id, err := r.PathInt("id")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	rec, err := actions.FindSalesReceiptForTenant(r, tenant.ID, id)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	htmlDoc, err := actions.RenderSalesReceiptHTML(rec)
	if err != nil {
		return web.Fail(err)
	}
	return web.HTML(htmlDoc)
}

func SaveSocials(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	strPtr := func(s string) *string {
		s = strings.TrimSpace(s)
		if s == "" {
			return nil
		}
		return &s
	}
	if _, err := actions.SaveTenantSocialProfile(r, actions.TenantSocialProfile{
		TenantID:   tenant.ID,
		Facebook:   strPtr(r.FormValue("facebook")),
		Instagram:  strPtr(r.FormValue("instagram")),
		TikTok:     strPtr(r.FormValue("tiktok")),
		WhatsApp:   strPtr(r.FormValue("whatsapp")),
		Website:    strPtr(r.FormValue("website")),
		MensajePie: r.FormValue("mensaje_pie"),
	}); err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/finanzas")
	}
	inertia.Flash(r, "toast", "Redes sociales y pie de nota actualizados.")
	return web.Redirect("/finanzas")
}
