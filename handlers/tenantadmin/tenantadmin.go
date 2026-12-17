package tenantadmin

import (
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/integrations"
	"app/legacy"
	"app/models"
	"app/security"
	"app/support"
	"app/tenancy"
)

var AvailablePermissions = []string{
	"agenda.read", "agenda.write",
	"expediente.read", "expediente.write", "expediente.sign",
	"hospital.write", "hospital.discharge",
	"farmacia.read", "farmacia.write", "compras.receive",
	"facturacion.read", "facturacion.create", "facturacion.cancel",
	"finanzas.read", "finanzas.write", "nomina.approve",
	"seguridad.manage",
}

func canManageClinic(r *web.Request) bool {
	u := models.CurrentUser(r)
	if u == nil {
		return false
	}
	role := strings.ToLower(strings.TrimSpace(u.Role))
	if role == "superadmin" || role == "super_admin" || role == "tenant_admin" || role == "admin" {
		return true
	}
	perms, err := security.UserPermissions(r, u)
	if err != nil {
		return false
	}
	for _, p := range perms {
		if p == "seguridad.manage" {
			return true
		}
	}
	return false
}

func parseCSVPerms(raw string) []string {
	var out []string
	seen := map[string]bool{}
	for _, part := range strings.Split(raw, ",") {
		p := strings.TrimSpace(part)
		if p != "" && !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	return out
}

func Index(r *web.Request) *web.Response {
	if !canManageClinic(r) {
		return web.Abort(http.StatusForbidden)
	}
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}

	users, _ := legacy.ListTenantUsers(r, tenant.ID)
	sucursales, _ := legacy.ListTenantSucursales(r, tenant.ID)
	consultorios, _ := legacy.ListConsultorios(r, tenant.ID)
	modules, _ := legacy.ListTenantModulesForTenant(r, tenant.ID)
	licencias, _ := legacy.ListTenantLicenciasForTenant(r, tenant.ID)
	addons, _ := legacy.ListTenantAddonsForTenant(r, tenant.ID)
	modulosCatalog, _ := legacy.ListAdminModulos(r)
	capacity := legacy.GetTenantCapacity(r, tenant.ID)
	supportGrant, _ := support.ActiveGrantForTenant(r, tenant.ID)
	supportSessions, _ := support.ListSessionsForTenant(r, tenant.ID, 15)
	ownershipTransfers, _ := actions.ListOwnershipTransfers(r, tenant.ID, 15)
	waConsents, _ := actions.ListWhatsAppConsents(r, tenant.ID, 25)
	waLogs, _ := actions.ListWhatsAppMessageLogs(r, tenant.ID, 20)
	waClient := integrations.NewWhatsAppClientFromEnv()
	waQRLink := integrations.BuildReceptionQRLink(waClient.BusinessPhone, tenant.Name)
	currentUser := models.CurrentUser(r)
	dirEligible, dirPlanName := actions.IsTenantEligibleForDirectory(r, tenant.ID)
	var dirProfile *actions.DirectoryProfile
	if currentUser != nil {
		dirProfile = actions.GetDoctorDirectoryProfile(r, tenant.ID, currentUser.ID)
	}
	isCurrentOwner := false
	if currentUser != nil {
		if tenant.OwnerUserID != nil {
			isCurrentOwner = *tenant.OwnerUserID == currentUser.ID
		} else if strings.EqualFold(strings.TrimSpace(currentUser.Role), "tenant_admin") {
			isCurrentOwner = true
		}
	}

	return inertia.Render("TenantAdmin/Index", inertia.Props{
		"users":                 users,
		"owner_user_id":         tenant.OwnerUserID,
		"is_current_owner":      isCurrentOwner,
		"ownership_transfers":   ownershipTransfers,
		"whatsapp_qr_link":      waQRLink,
		"whatsapp_configured":   waClient.Configured(),
		"whatsapp_consents":     waConsents,
		"whatsapp_logs":         waLogs,
		"directory_eligible":    dirEligible,
		"directory_plan_name":   dirPlanName,
		"directory_profile":     dirProfile,
		"directory_legal_text":  actions.DirectoryLegalConsentText,
		"support_grant":         supportGrant,
		"support_sessions":      supportSessions,
		"sucursales":            sucursales,
		"consultorios":          consultorios,
		"specialty_catalog":     actions.ListSpecialtyDefinitions(),
		"modules":               modules,
		"licencias":             licencias,
		"addons":                addons,
		"modulos_catalog":       modulosCatalog,
		"capacity":              capacity,
		"available_permissions": AvailablePermissions,
	})
}

func StoreUser(r *web.Request) *web.Response {
	if !canManageClinic(r) {
		return web.Abort(http.StatusForbidden)
	}
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}

	name := strings.TrimSpace(r.FormValue("name"))
	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	password := r.FormValue("password")
	role := strings.ToLower(strings.TrimSpace(r.FormValue("role")))
	if name == "" || email == "" || len(password) < 8 {
		inertia.Flash(r, "toast", "Nombre, correo y contraseña (mínimo 8 caracteres) son obligatorios.")
		return web.Redirect("/administracion")
	}

	capInfo := legacy.GetTenantCapacity(r, tenant.ID)
	if capInfo.UsersLimit >= 0 && capInfo.UsersUsed >= capInfo.UsersLimit {
		inertia.Flash(r, "toast", "Límite de asientos alcanzado ("+strconv.Itoa(capInfo.UsersUsed)+"/"+strconv.Itoa(capInfo.UsersLimit)+"). Suspende un usuario para liberar su asiento o solicita un paquete add-on de usuarios.")
		return web.Redirect("/administracion")
	}
	if role == "medico" && capInfo.MedicosLimit >= 0 && capInfo.MedicosUsed >= capInfo.MedicosLimit {
		inertia.Flash(r, "toast", "Límite de médicos alcanzado ("+strconv.Itoa(capInfo.MedicosUsed)+"/"+strconv.Itoa(capInfo.MedicosLimit)+"). Solicita un paquete add-on de médicos (1, 3, 5 o 10).")
		return web.Redirect("/administracion")
	}
	if role == "superadmin" || role == "super_admin" {
		role = "tenant_admin"
	}

	hashed, err := hash.Make(r, password)
	if err != nil {
		return web.Fail(err)
	}

	var sucursalID *int64
	if sid, err := strconv.ParseInt(strings.TrimSpace(r.FormValue("sucursal_id")), 10, 64); err == nil && sid > 0 {
		sucursalID = &sid
	}
	perms := parseCSVPerms(r.FormValue("permissions"))

	u, err := legacy.CreateTenantUser(r, tenant.ID, legacy.CreateTenantUserInput{
		Name:         name,
		Email:        email,
		PasswordHash: hashed,
		Role:         role,
		SucursalID:   sucursalID,
		Permissions:  perms,
	})
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/administracion")
	}

	_ = security.RecordAudit(r, "tenant.user_created", "public.users", u.ID, map[string]any{"email": u.Email, "role": u.Role})
	inertia.Flash(r, "toast", "Usuario creado en la clínica. Deberá cambiar su contraseña temporal al ingresar.")
	return web.Redirect("/administracion")
}

func UpdateUserAccess(r *web.Request) *web.Response {
	if !canManageClinic(r) {
		return web.Abort(http.StatusForbidden)
	}
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	userID, err := r.PathInt("id")
	if err != nil || userID <= 0 {
		return web.Redirect("/administracion")
	}
	role := strings.ToLower(strings.TrimSpace(r.FormValue("role")))
	if role == "superadmin" || role == "super_admin" {
		role = "tenant_admin"
	}
	var sucursalID *int64
	if sid, err := strconv.ParseInt(strings.TrimSpace(r.FormValue("sucursal_id")), 10, 64); err == nil && sid > 0 {
		sucursalID = &sid
	}
	perms := parseCSVPerms(r.FormValue("permissions"))

	if err := legacy.UpdateTenantUserAccess(r, tenant.ID, userID, role, sucursalID, perms); err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/administracion")
	}
	_ = security.RecordAudit(r, "tenant.user_access_updated", "public.users", userID, map[string]any{"role": role, "permissions_count": len(perms)})
	inertia.Flash(r, "toast", "Rol y permisos del usuario actualizados.")
	return web.Redirect("/administracion")
}

func ToggleUserActive(r *web.Request) *web.Response {
	if !canManageClinic(r) {
		return web.Abort(http.StatusForbidden)
	}
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	userID, err := r.PathInt("id")
	if err != nil || userID <= 0 {
		return web.Redirect("/administracion")
	}
	current := models.CurrentUser(r)
	active := r.FormValue("is_active") == "true"
	if !active && current != nil && current.ID == userID {
		inertia.Flash(r, "toast", "No puedes suspender tu propia cuenta activa.")
		return web.Redirect("/administracion")
	}
	if active {
		capInfo := legacy.GetTenantCapacity(r, tenant.ID)
		if capInfo.UsersLimit >= 0 && capInfo.UsersUsed >= capInfo.UsersLimit {
			inertia.Flash(r, "toast", "No hay asientos disponibles ("+strconv.Itoa(capInfo.UsersUsed)+"/"+strconv.Itoa(capInfo.UsersLimit)+"). Suspende otro usuario o contrata un paquete add-on.")
			return web.Redirect("/administracion")
		}
	}
	if err := legacy.ToggleTenantUserActive(r, tenant.ID, userID, active); err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/administracion")
	}
	_ = security.RecordAudit(r, "tenant.user_seat_toggled", "public.users", userID, map[string]any{"is_active": active})
	if active {
		inertia.Flash(r, "toast", "Asiento reactivado correctamente.")
	} else {
		inertia.Flash(r, "toast", "Usuario suspendido y asiento liberado.")
	}
	return web.Redirect("/administracion")
}

func StoreSucursal(r *web.Request) *web.Response {
	if !canManageClinic(r) {
		return web.Abort(http.StatusForbidden)
	}
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	nombre := strings.TrimSpace(r.FormValue("nombre"))
	if nombre == "" {
		inertia.Flash(r, "toast", "El nombre de la sucursal es obligatorio.")
		return web.Redirect("/administracion")
	}
	capInfo := legacy.GetTenantCapacity(r, tenant.ID)
	if capInfo.ConsultoriosLimit >= 0 && capInfo.ConsultoriosUsed >= capInfo.ConsultoriosLimit {
		inertia.Flash(r, "toast", "Límite de consultorios/sucursales alcanzado ("+strconv.Itoa(capInfo.ConsultoriosUsed)+"/"+strconv.Itoa(capInfo.ConsultoriosLimit)+"). Desactiva una sede o solicita un paquete add-on de consultorios.")
		return web.Redirect("/administracion")
	}
	s, err := legacy.CreateTenantSucursal(r, tenant.ID, legacy.SaveSucursalInput{
		Nombre:               nombre,
		Direccion:            r.FormValue("direccion"),
		Telefono:             r.FormValue("telefono"),
		CLUES:                r.FormValue("clues"),
		ResponsableSanitario: r.FormValue("responsable_sanitario"),
		CedulaResponsable:    r.FormValue("cedula_responsable"),
	})
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/administracion")
	}
	_ = security.RecordAudit(r, "tenant.sucursal_created", "public.sucursales", s.ID, map[string]any{"nombre": s.Nombre})
	inertia.Flash(r, "toast", "Sucursal registrada correctamente.")
	return web.Redirect("/administracion")
}

func StoreConsultorio(r *web.Request) *web.Response {
	if !canManageClinic(r) {
		return web.Abort(http.StatusForbidden)
	}
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	capInfo := legacy.GetTenantCapacity(r, tenant.ID)
	if capInfo.ConsultoriosLimit >= 0 && capInfo.ConsultoriosUsed >= capInfo.ConsultoriosLimit {
		inertia.Flash(r, "toast", "Límite de consultorios/salas del plan alcanzado ("+strconv.Itoa(capInfo.ConsultoriosUsed)+"/"+strconv.Itoa(capInfo.ConsultoriosLimit)+"). Solicita un add-on de consultorios.")
		return web.Redirect("/administracion")
	}
	var sucursalID *int64
	if sid, err := strconv.ParseInt(strings.TrimSpace(r.FormValue("sucursal_id")), 10, 64); err == nil && sid > 0 {
		sucursalID = &sid
	}
	if _, err := actions.CreateTenantConsultorio(
		r, tenant.ID, sucursalID,
		r.FormValue("nombre"),
		r.FormValue("codigo"),
		r.FormValue("especialidad"),
	); err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/administracion")
	}
	inertia.Flash(r, "toast", "Consultorio / Sala registrado y vinculado a su plantilla de especialidad NOM.")
	return web.Redirect("/administracion")
}

func UpdateSucursal(r *web.Request) *web.Response {
	if !canManageClinic(r) {
		return web.Abort(http.StatusForbidden)
	}
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	id, err := r.PathInt("id")
	if err != nil || id <= 0 {
		return web.Redirect("/administracion")
	}
	nombre := strings.TrimSpace(r.FormValue("nombre"))
	if nombre == "" {
		inertia.Flash(r, "toast", "El nombre de la sucursal es obligatorio.")
		return web.Redirect("/administracion")
	}
	capInfo := legacy.GetTenantCapacity(r, tenant.ID)
	if capInfo.ConsultoriosLimit >= 0 && capInfo.ConsultoriosUsed >= capInfo.ConsultoriosLimit {
		inertia.Flash(r, "toast", "Límite de consultorios/sucursales alcanzado ("+strconv.Itoa(capInfo.ConsultoriosUsed)+"/"+strconv.Itoa(capInfo.ConsultoriosLimit)+"). Desactiva una sede o solicita un paquete add-on de consultorios.")
		return web.Redirect("/administracion")
	}
	if _, err := legacy.UpdateTenantSucursal(r, tenant.ID, id, legacy.SaveSucursalInput{
		Nombre:               nombre,
		Direccion:            r.FormValue("direccion"),
		Telefono:             r.FormValue("telefono"),
		CLUES:                r.FormValue("clues"),
		ResponsableSanitario: r.FormValue("responsable_sanitario"),
		CedulaResponsable:    r.FormValue("cedula_responsable"),
	}); err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/administracion")
	}
	_ = security.RecordAudit(r, "tenant.sucursal_updated", "public.sucursales", id, map[string]any{"nombre": nombre})
	inertia.Flash(r, "toast", "Sucursal actualizada.")
	return web.Redirect("/administracion")
}

func ToggleSucursal(r *web.Request) *web.Response {
	if !canManageClinic(r) {
		return web.Abort(http.StatusForbidden)
	}
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	id, err := r.PathInt("id")
	if err != nil || id <= 0 {
		return web.Redirect("/administracion")
	}
	active := r.FormValue("is_active") == "true"
	if active {
		capInfo := legacy.GetTenantCapacity(r, tenant.ID)
		if capInfo.ConsultoriosLimit >= 0 && capInfo.ConsultoriosUsed >= capInfo.ConsultoriosLimit {
			inertia.Flash(r, "toast", "Límite de consultorios/sucursales alcanzado ("+strconv.Itoa(capInfo.ConsultoriosUsed)+"/"+strconv.Itoa(capInfo.ConsultoriosLimit)+"). Desactiva otra sede o solicita un paquete add-on.")
			return web.Redirect("/administracion")
		}
	}
	if _, err := legacy.ToggleTenantSucursal(r, tenant.ID, id, active); err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/administracion")
	}
	_ = security.RecordAudit(r, "tenant.sucursal_toggled", "public.sucursales", id, map[string]any{"is_active": active})
	inertia.Flash(r, "toast", "Estado de sucursal actualizado.")
	return web.Redirect("/administracion")
}
