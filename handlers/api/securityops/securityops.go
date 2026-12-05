package securityops

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/web"

	"app/legacy"
	"app/models"
	"app/tenancy"
)

func DataAccessIndex(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := legacy.ListDataAccessLogs(r, tenant.ID, limit)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"count": len(items), "items": items})
}

func DataAccessStore(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	var in legacy.LogDataAccessInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return web.JSON(map[string]string{"error": "payload JSON inválido"}).WithStatus(http.StatusUnprocessableEntity)
	}
	if strings.TrimSpace(in.Accion) == "" || strings.TrimSpace(in.Recurso) == "" {
		return web.JSON(map[string]string{"error": "accion y recurso son obligatorios"}).WithStatus(http.StatusUnprocessableEntity)
	}
	out, err := legacy.LogDataAccess(r, tenant.ID, user.ID, r.RemoteAddr, r.UserAgent(), in)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(out).WithStatus(http.StatusCreated)
}

func BreakGlassIndex(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := legacy.ListBreakGlass(r, tenant.ID, limit)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"count": len(items), "items": items})
}

func BreakGlassStore(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	var in legacy.BreakGlassInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return web.JSON(map[string]string{"error": "payload JSON inválido"}).WithStatus(http.StatusUnprocessableEntity)
	}
	if in.PacienteID <= 0 {
		return web.JSON(map[string]string{"error": "paciente_id es obligatorio"}).WithStatus(http.StatusUnprocessableEntity)
	}
	out, err := legacy.GrantBreakGlass(r, tenant.ID, user.ID, in)
	if err != nil {
		return web.JSON(map[string]string{"error": err.Error()}).WithStatus(http.StatusUnprocessableEntity)
	}
	return web.JSON(out).WithStatus(http.StatusCreated)
}

func DevicesIndex(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := legacy.ListRegisteredDevices(r, tenant.ID, limit)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"count": len(items), "items": items})
}
