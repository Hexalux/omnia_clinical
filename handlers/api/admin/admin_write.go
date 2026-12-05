package admin

import (
	"encoding/json"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/legacy"
)

func StoreTenant(r *web.Request) *web.Response {
	if denied := requireSuperAdmin(r); denied != nil {
		return denied
	}
	var in legacy.CreateAdminTenantInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return web.JSON(map[string]string{"error": "payload JSON inválido"}).WithStatus(http.StatusUnprocessableEntity)
	}
	if strings.TrimSpace(in.Name) == "" || strings.TrimSpace(in.Email) == "" {
		return web.JSON(map[string]string{"error": "name y email son obligatorios"}).WithStatus(http.StatusUnprocessableEntity)
	}
	out, err := legacy.CreateAdminTenant(r, in)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(out).WithStatus(http.StatusCreated)
}

func UpdateTenantStatus(r *web.Request) *web.Response {
	if denied := requireSuperAdmin(r); denied != nil {
		return denied
	}
	id, err := r.PathInt("id")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	var in legacy.UpdateTenantStatusInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return web.JSON(map[string]string{"error": "payload JSON inválido"}).WithStatus(http.StatusUnprocessableEntity)
	}
	out, err := legacy.UpdateAdminTenantStatus(r, id, in)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	return web.JSON(out)
}
