package financehr

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/legacy"
	"app/models"
	"app/tenancy"
)

func StoreNominaPeriodo(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	var in legacy.CreateNominaPeriodoInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return web.JSON(map[string]string{"error": "payload JSON inválido"}).WithStatus(http.StatusUnprocessableEntity)
	}
	if strings.TrimSpace(in.Inicio) == "" || strings.TrimSpace(in.Fin) == "" || strings.TrimSpace(in.FechaPago) == "" {
		return web.JSON(map[string]string{"error": "inicio, fin y fecha_pago son obligatorios"}).WithStatus(http.StatusUnprocessableEntity)
	}
	out, err := legacy.CreateNominaPeriodo(r, tenant.ID, in)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(out).WithStatus(http.StatusCreated)
}

func StoreNominaCorrida(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	var in legacy.CreateNominaCorridaInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return web.JSON(map[string]string{"error": "payload JSON inválido"}).WithStatus(http.StatusUnprocessableEntity)
	}
	if in.PeriodoID <= 0 {
		return web.JSON(map[string]string{"error": "periodo_id es obligatorio"}).WithStatus(http.StatusUnprocessableEntity)
	}
	out, err := legacy.CreateNominaCorrida(r, tenant.ID, in)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(out).WithStatus(http.StatusCreated)
}

func ApproveNominaCorrida(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	corridaID, err := r.PathInt("corrida")
	if err != nil || corridaID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	out, err := legacy.ApproveNominaCorrida(r, tenant.ID, corridaID, user.ID)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, legacy.ErrCorridaAlreadyApproved) {
			return web.JSON(map[string]string{"error": err.Error()}).WithStatus(http.StatusConflict)
		}
		return web.Fail(err)
	}
	return web.JSON(out)
}
