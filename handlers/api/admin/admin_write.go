package admin

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/handlers/activations"
	"app/handlers/tenantadmin"
	"app/legacy"
	"app/models"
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
	if inUse, err := activations.EmailInUse(r, in.Email); err != nil {
		return web.Fail(err)
	} else if inUse {
		return web.JSON(map[string]string{"error": activations.ErrEmailInUse.Error()}).WithStatus(http.StatusUnprocessableEntity)
	}
	out, err := legacy.CreateAdminTenant(r, in)
	if err != nil {
		return web.Fail(err)
	}
	if _, err := activations.InviteClinicAdmin(r, out.ID, out.Name, in.Email, tenantadmin.AvailablePermissions); err != nil {
		// The clinic exists already; the superadmin can resend the activation from the panel.
		slog.ErrorContext(r, "clinic created but activation email failed", "tenant_id", out.ID, "error", err)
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

func StorePlan(r *web.Request) *web.Response {
	if denied := requireSuperAdmin(r); denied != nil {
		return denied
	}
	var in legacy.CreateAdminPlanInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return web.JSON(map[string]string{"error": "payload JSON inválido"}).WithStatus(http.StatusUnprocessableEntity)
	}
	if strings.TrimSpace(in.Nombre) == "" || strings.TrimSpace(in.Slug) == "" {
		return web.JSON(map[string]string{"error": "nombre y slug son obligatorios"}).WithStatus(http.StatusUnprocessableEntity)
	}
	out, err := legacy.CreateAdminPlan(r, in)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(out).WithStatus(http.StatusCreated)
}

func StoreSuscripcion(r *web.Request) *web.Response {
	if denied := requireSuperAdmin(r); denied != nil {
		return denied
	}
	user := models.CurrentUser(r)
	var in legacy.CreateAdminSuscripcionInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return web.JSON(map[string]string{"error": "payload JSON inválido"}).WithStatus(http.StatusUnprocessableEntity)
	}
	if in.TenantID <= 0 || in.PlanID <= 0 || strings.TrimSpace(in.FechaInicio) == "" || strings.TrimSpace(in.FechaFin) == "" {
		return web.JSON(map[string]string{"error": "tenant_id, plan_id, fecha_inicio y fecha_fin son obligatorios"}).WithStatus(http.StatusUnprocessableEntity)
	}
	out, err := legacy.CreateAdminSuscripcion(r, user.ID, in)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(out).WithStatus(http.StatusCreated)
}

func StoreLicencia(r *web.Request) *web.Response {
	if denied := requireSuperAdmin(r); denied != nil {
		return denied
	}
	var in legacy.CreateAdminLicenciaInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return web.JSON(map[string]string{"error": "payload JSON inválido"}).WithStatus(http.StatusUnprocessableEntity)
	}
	if in.TenantID <= 0 || in.ModuloID <= 0 || strings.TrimSpace(in.FechaInicio) == "" || strings.TrimSpace(in.FechaFin) == "" {
		return web.JSON(map[string]string{"error": "tenant_id, modulo_id, fecha_inicio y fecha_fin son obligatorios"}).WithStatus(http.StatusUnprocessableEntity)
	}
	out, err := legacy.CreateAdminLicencia(r, in)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(out).WithStatus(http.StatusCreated)
}
