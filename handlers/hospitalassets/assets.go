package hospitalassets

import (
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/formnum"
	"app/tenancy"
)

func Index(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	assets, _ := actions.ListHospitalAssets(r, tenant.ID)
	trays, _ := actions.ListCEYEInstrumentTrays(r, tenant.ID)
	linens, _ := actions.ListLinenItems(r, tenant.ID)

	return inertia.Render("Inventory/HospitalAssets", inertia.Props{
		"assets": assets,
		"trays":  trays,
		"linens": linens,
	})
}

func StoreAsset(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	tarifaHora, okHora := formnum.Amount(r.FormValue("tarifa_hora"))
	tarifaDia, okDia := formnum.Amount(r.FormValue("tarifa_dia"))
	if !okHora || !okDia {
		inertia.Flash(r, "toast", "No se registró el activo: revisa las tarifas (números de 0 en adelante).")
		return web.Redirect("/inventario/activos")
	}

	rec, err := actions.CreateHospitalAsset(r, actions.CreateHospitalAssetInput{
		TenantID:             tenant.ID,
		CodigoActivo:         r.FormValue("codigo_activo"),
		NumeroSerie:          r.FormValue("numero_serie"),
		Nombre:               r.FormValue("nombre"),
		Categoria:            r.FormValue("categoria"),
		Marca:                r.FormValue("marca"),
		Modelo:               r.FormValue("modelo"),
		Ubicacion:            r.FormValue("ubicacion"),
		ResguardoPersona:     r.FormValue("resguardo_persona"),
		TarifaHora:           tarifaHora,
		TarifaDia:            tarifaDia,
		UltimoMantenimiento:  r.FormValue("ultimo_mantenimiento"),
		ProximoMantenimiento: r.FormValue("proximo_mantenimiento"),
		VidaUtilHasta:        r.FormValue("vida_util_hasta"),
		Notas:                r.FormValue("notas"),
	})
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/inventario/activos")
	}
	inertia.Flash(r, "toast", "Activo "+rec.CodigoActivo+" ("+rec.Nombre+") registrado en inventario.")
	return web.Redirect("/inventario/activos")
}

func UpdateAssetStatus(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	id, err := r.PathInt("id")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	if err := actions.UpdateHospitalAssetStatus(
		r, tenant.ID, id,
		r.FormValue("estado"),
		r.FormValue("ubicacion"),
		r.FormValue("resguardo_persona"),
	); err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/inventario/activos")
	}
	inertia.Flash(r, "toast", "Estado/ubicación del activo actualizado.")
	return web.Redirect("/inventario/activos")
}

func StoreTray(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	piezas, okPiezas := formnum.Count(r.FormValue("piezas_totales"), 0)
	if !okPiezas {
		inertia.Flash(r, "toast", "No se registró la charola: escribe un número de piezas válido.")
		return web.Redirect("/inventario/activos")
	}
	rec, err := actions.CreateCEYEInstrumentTray(r, actions.CreateCEYETrayInput{
		TenantID:      tenant.ID,
		Codigo:        r.FormValue("codigo"),
		Nombre:        r.FormValue("nombre"),
		Especialidad:  r.FormValue("especialidad"),
		PiezasTotales: piezas,
		LoteAutoclave: r.FormValue("lote_autoclave"),
		Vigencia:      r.FormValue("vigencia_esterilidad"),
		Ubicacion:     r.FormValue("ubicacion_actual"),
		Notas:         r.FormValue("notas"),
	})
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/inventario/activos")
	}
	inertia.Flash(r, "toast", "Charola CEyE "+rec.Codigo+" registrada.")
	return web.Redirect("/inventario/activos")
}

func TransitionTray(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	id, err := r.PathInt("id")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	piezas := -1
	if raw := strings.TrimSpace(r.FormValue("piezas_verificadas")); raw != "" {
		n, convErr := strconv.Atoi(raw)
		if convErr != nil || n < 0 {
			inertia.Flash(r, "toast", "Escribe un número válido de piezas verificadas.")
			return web.Redirect("/inventario/activos")
		}
		piezas = n
	}
	rec, err := actions.TransitionCEYETrayStatus(
		r, tenant.ID, id,
		r.FormValue("estado"),
		piezas,
		r.FormValue("lote_autoclave"),
		r.FormValue("vigencia_esterilidad"),
		r.FormValue("ubicacion_actual"),
	)
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/inventario/activos")
	}
	msg := "Charola " + rec.Codigo + " actualizada a " + rec.Estado + "."
	if rec.Estado == "incompleto" {
		msg = "ALERTA CEyE: Charola " + rec.Codigo + " marcada INCOMPLETA (" + strconv.Itoa(rec.PiezasVerificadas) + "/" + strconv.Itoa(rec.PiezasTotales) + " piezas)."
	}
	inertia.Flash(r, "toast", msg)
	return web.Redirect("/inventario/activos")
}

func StoreLinen(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	qty, okQty := formnum.Count(r.FormValue("qty_inicial"), 0)
	min, okMin := formnum.Count(r.FormValue("stock_minimo"), 0)
	if !okQty || !okMin {
		inertia.Flash(r, "toast", "No se registró el artículo: revisa la cantidad inicial y el stock mínimo.")
		return web.Redirect("/inventario/activos")
	}
	rec, err := actions.CreateLinenItem(
		r, tenant.ID,
		r.FormValue("codigo"),
		r.FormValue("nombre"),
		r.FormValue("tipo"),
		qty, min,
		r.FormValue("notas"),
	)
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/inventario/activos")
	}
	inertia.Flash(r, "toast", "Artículo de ropería "+rec.Nombre+" registrado.")
	return web.Redirect("/inventario/activos")
}

func MoveLinen(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	id, err := r.PathInt("id")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	qty, _ := strconv.Atoi(strings.TrimSpace(r.FormValue("cantidad")))
	if _, err := actions.MoveLinenStock(r, tenant.ID, id, r.FormValue("accion"), qty); err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/inventario/activos")
	}
	inertia.Flash(r, "toast", "Movimiento de ropería / lavandería registrado.")
	return web.Redirect("/inventario/activos")
}
