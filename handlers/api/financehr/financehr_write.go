package financehr

import (
	"encoding/json"
	"net/http"
	"strings"

	"go.laravel.com/web"

	"app/legacy"
	"app/models"
	"app/tenancy"
)

func StoreCotizacion(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	var in legacy.CreateCotizacionInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return web.JSON(map[string]string{"error": "payload JSON inválido"}).WithStatus(http.StatusUnprocessableEntity)
	}
	if in.Total <= 0 {
		return web.JSON(map[string]string{"error": "total debe ser > 0"}).WithStatus(http.StatusUnprocessableEntity)
	}
	out, err := legacy.CreateCotizacion(r, tenant.ID, user.ID, in)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(out).WithStatus(http.StatusCreated)
}

func StoreLiquidacion(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	var in legacy.CreateLiquidacionInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return web.JSON(map[string]string{"error": "payload JSON inválido"}).WithStatus(http.StatusUnprocessableEntity)
	}
	if in.ProfesionalID <= 0 || strings.TrimSpace(in.PeriodoInicio) == "" || strings.TrimSpace(in.PeriodoFin) == "" || in.TotalCobrado <= 0 {
		return web.JSON(map[string]string{"error": "profesional_id, periodo_inicio, periodo_fin y total_cobrado > 0 son obligatorios"}).WithStatus(http.StatusUnprocessableEntity)
	}
	out, err := legacy.CreateLiquidacionHonorario(r, tenant.ID, user.ID, in)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(out).WithStatus(http.StatusCreated)
}
