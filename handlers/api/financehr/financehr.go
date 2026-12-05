package financehr

import (
	"encoding/json"
	"net/http"
	"strconv"

	"go.laravel.com/web"

	"app/legacy"
	"app/tenancy"
)

func Liquidaciones(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := legacy.ListLiquidacionesHonorarios(r, tenant.ID, limit)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"count": len(items), "items": items})
}

func Comisiones(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	items, err := legacy.ListComisionesBancarias(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"count": len(items), "items": items})
}

type calcInput struct {
	MontoBruto          float64 `json:"monto_bruto"`
	PorcentajeComision  float64 `json:"porcentaje_comision"`
	CuotaFija           float64 `json:"cuota_fija"`
	PorcentajeIVA       float64 `json:"porcentaje_iva"`
	PorcentajeHonorario float64 `json:"porcentaje_honorario"`
	IncluyeIVA          bool    `json:"incluye_iva"`
}

func CalcularHonorario(r *web.Request) *web.Response {
	var in calcInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		res := web.JSON(map[string]string{"error": "payload JSON inválido"})
		res.Status = http.StatusUnprocessableEntity
		return res
	}
	if in.MontoBruto <= 0 || in.PorcentajeHonorario < 0 || in.PorcentajeHonorario > 100 {
		res := web.JSON(map[string]string{"error": "monto_bruto debe ser > 0 y porcentaje_honorario entre 0 y 100"})
		res.Status = http.StatusUnprocessableEntity
		return res
	}
	res := legacy.CalcularHonorarioNeto(in.MontoBruto, in.PorcentajeComision, in.CuotaFija, in.PorcentajeIVA, in.PorcentajeHonorario, in.IncluyeIVA)
	return web.JSON(res)
}

func Cotizaciones(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := legacy.ListCotizaciones(r, tenant.ID, limit)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"count": len(items), "items": items})
}

func Empleados(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := legacy.ListEmpleadosSafe(r, tenant.ID, limit)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"count": len(items), "items": items})
}

func NominaPeriodos(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := legacy.ListNominaPeriodos(r, tenant.ID, limit)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"count": len(items), "items": items})
}

func NominaCorridas(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := legacy.ListNominaCorridas(r, tenant.ID, limit)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"count": len(items), "items": items})
}
