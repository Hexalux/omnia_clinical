package supportaccess

import (
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
	"app/security"
	"app/support"
	"app/tenancy"
)

type CreateGrantForm struct {
	Mode          string           `json:"mode"`
	DurationHours security.FlexInt `json:"duration_hours"`
	TicketRef     string           `json:"ticket_ref"`
	Note          string           `json:"note"`
}

func (f *CreateGrantForm) Rules() validation.Rules {
	return validation.For(f)
}

func canManageSupportGrant(r *web.Request) bool {
	if _, inSupport := support.FromContext(r); inSupport {
		return false
	}
	u := models.CurrentUser(r)
	if u == nil {
		return false
	}
	role := strings.ToLower(strings.TrimSpace(u.Role))
	if role == "superadmin" || role == "super_admin" || role == "tenant_admin" || role == "admin" {
		return true
	}
	ok, _ := security.HasPermission(r, u, "seguridad.manage")
	return ok
}

func redirectTarget(r *web.Request) string {
	ref := strings.ToLower(r.Header.Get("Referer"))
	if strings.Contains(ref, "/administracion") {
		return "/administracion"
	}
	return "/seguridad"
}

func StoreGrant(r *web.Request) *web.Response {
	if !canManageSupportGrant(r) {
		return web.Abort(http.StatusForbidden)
	}
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	user := models.CurrentUser(r)

	form, err := r.Validate[CreateGrantForm]()
	if err != nil {
		return web.Fail(err)
	}
	hours := int(form.DurationHours)
	if !support.ValidateDuration(hours) {
		return web.Invalid("duration_hours", "Selecciona una duración válida: 4 h, 24 h, 72 h o 7 días.")
	}

	grant, err := support.CreateGrant(r, tenant.ID, user.ID, form.Mode, hours, form.TicketRef, form.Note)
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect(redirectTarget(r))
	}

	_ = security.RecordAudit(r, "support.grant_enabled", "public.support_grants", grant.ID, map[string]any{
		"mode":           grant.Mode,
		"duration_hours": grant.DurationHours,
		"ticket_ref":     strings.TrimSpace(form.TicketRef),
	})

	modeTxt := "Solo lectura"
	if grant.Mode == support.ModeWrite {
		modeTxt = "Lectura y corrección"
	}
	inertia.Flash(r, "toast", fmt.Sprintf("Acceso de soporte habilitado (%s · %d h). Puedes revocarlo en cualquier momento.", modeTxt, grant.DurationHours))
	return web.Redirect(redirectTarget(r))
}

func RevokeGrant(r *web.Request) *web.Response {
	if !canManageSupportGrant(r) {
		return web.Abort(http.StatusForbidden)
	}
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	user := models.CurrentUser(r)

	if err := support.RevokeActiveGrant(r, tenant.ID, user.ID); err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect(redirectTarget(r))
	}

	_ = security.RecordAudit(r, "support.grant_revoked", "public.support_grants", tenant.ID, nil)
	inertia.Flash(r, "toast", "Acceso de soporte revocado de inmediato. Cualquier sesión activa fue cerrada.")
	return web.Redirect(redirectTarget(r))
}

func SessionActions(r *web.Request) *web.Response {
	if !canManageSupportGrant(r) {
		return web.Abort(http.StatusForbidden)
	}
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	sessionID, err := r.PathInt("session")
	if err != nil || sessionID <= 0 {
		return web.Abort(http.StatusNotFound)
	}

	actions, err := support.ListSessionActions(r, tenant.ID, sessionID, 100)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"actions": actions})
}
