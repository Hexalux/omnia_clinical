package tenantownership

import (
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/tenancy"
)

func isSuperAdmin(u *models.User) bool {
	if u == nil {
		return false
	}
	role := strings.ToLower(strings.TrimSpace(u.Role))
	return role == "superadmin" || role == "super_admin"
}

func StoreBySuperAdmin(r *web.Request) *web.Response {
	actor := models.CurrentUser(r)
	if !isSuperAdmin(actor) {
		return web.Abort(http.StatusForbidden)
	}

	tenantID, err := r.PathInt("id")
	if err != nil || tenantID <= 0 {
		inertia.Flash(r, "toast", "Clínica inválida para cambio de titularidad.")
		return web.Redirect("/admin")
	}

	password := r.FormValue("password")
	if password == "" || !hash.Check(password, actor.Password) {
		inertia.Flash(r, "toast", "Contraseña de Super-Admin incorrecta. No se realizó el cambio de titularidad.")
		return web.Redirect("/admin")
	}

	toUserID, err := strconv.ParseInt(strings.TrimSpace(r.FormValue("to_user_id")), 10, 64)
	if err != nil || toUserID <= 0 {
		inertia.Flash(r, "toast", "Selecciona un usuario válido de la clínica como nuevo titular.")
		return web.Redirect("/admin")
	}

	actorID := actor.ID
	res, err := actions.TransferOwnership(r, actions.TransferOwnershipInput{
		TenantID:             tenantID,
		ToUserID:             toUserID,
		ActorUserID:          &actorID,
		ActorType:            "superadmin",
		ActorLabel:           actor.Name + " (Super-Admin)",
		PreviousOwnerNewRole: r.FormValue("previous_owner_new_role"),
		UpdateTenantEmail:    r.FormValue("update_tenant_email") == "true" || r.FormValue("update_tenant_email") == "1",
		Reason:               r.FormValue("reason"),
		IPAddress:            r.IP(),
	})
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/admin")
	}

	inertia.Flash(r, "toast", "Titularidad de "+res.TenantName+" transferida a "+res.ToUserName+" ("+res.ToUserEmail+").")
	return web.Redirect("/admin")
}

func StoreByOwner(r *web.Request) *web.Response {
	actor := models.CurrentUser(r)
	if actor == nil {
		return web.Abort(http.StatusForbidden)
	}
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}

	isOwner := tenant.OwnerUserID != nil && *tenant.OwnerUserID == actor.ID
	if !isOwner && tenant.OwnerUserID == nil && strings.EqualFold(strings.TrimSpace(actor.Role), "tenant_admin") {
		isOwner = true
	}
	if !isOwner {
		return web.Abort(http.StatusForbidden)
	}

	password := r.FormValue("password")
	if password == "" || !hash.Check(password, actor.Password) {
		inertia.Flash(r, "toast", "Contraseña actual incorrecta. No se realizó el cambio de titularidad.")
		return web.Redirect("/administracion")
	}

	toUserID, err := strconv.ParseInt(strings.TrimSpace(r.FormValue("to_user_id")), 10, 64)
	if err != nil || toUserID <= 0 {
		inertia.Flash(r, "toast", "Selecciona un usuario válido de la clínica como nuevo titular.")
		return web.Redirect("/administracion")
	}

	actorID := actor.ID
	res, err := actions.TransferOwnership(r, actions.TransferOwnershipInput{
		TenantID:             tenant.ID,
		ToUserID:             toUserID,
		ActorUserID:          &actorID,
		ActorType:            "owner",
		ActorLabel:           actor.Name + " (Titular actual)",
		PreviousOwnerNewRole: r.FormValue("previous_owner_new_role"),
		UpdateTenantEmail:    r.FormValue("update_tenant_email") == "true" || r.FormValue("update_tenant_email") == "1",
		Reason:               r.FormValue("reason"),
		IPAddress:            r.IP(),
	})
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/administracion")
	}

	inertia.Flash(r, "toast", "Titularidad transferida a "+res.ToUserName+" ("+res.ToUserEmail+"). Conservas acceso con rol "+res.PreviousOwnerNewRole+".")
	return web.Redirect("/administracion")
}
