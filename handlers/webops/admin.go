package webops

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/activations"
	"app/handlers/tenantadmin"
	"app/integrations"
	"app/legacy"
	"app/legal"
	"app/mails"
	"app/models"
	"app/security"
	"app/support"
	"app/version"
)

func isSuperAdmin(r *web.Request) bool {
	u := models.CurrentUser(r)
	if u == nil {
		return false
	}
	role := strings.ToLower(strings.TrimSpace(u.Role))
	return role == "superadmin" || role == "super_admin"
}

func AdminIndex(r *web.Request) *web.Response {
	if !isSuperAdmin(r) {
		return web.Abort(http.StatusForbidden)
	}
	overview, _ := legacy.GetPlatformOverview(r)
	tenants, _ := legacy.ListAdminTenants(r, 100)
	planes, _ := legacy.ListAdminPlanes(r)
	suscripciones, _ := legacy.ListAdminSuscripciones(r, 100)
	licencias, _ := legacy.ListAdminLicencias(r, 100)
	modulos, _ := legacy.ListAdminModulos(r)
	tenantModules, _ := legacy.ListAdminTenantModules(r, 300)
	addons, _ := legacy.ListAdminTenantAddons(r, 200)
	backups, _ := legacy.ListPlatformBackups(r, 30)
	auditLogs, _ := legacy.ListPlatformAuditLogs(r, 60)

	cfg := config.From(r)
	systemInfo := map[string]any{
		"version":              version.Version,
		"commit":               version.Commit,
		"app_env":              string(cfg.App.Env),
		"deployment_mode":      legal.LoadConfig().DeploymentMode,
		"is_on_premise":        legal.IsOnPremise(),
		"multi_tenant_enabled": !legal.IsOnPremise(),
		"pac_mode":             strings.TrimSpace(os.Getenv("PAC_MODE")),
		"mail_mailer":          cfg.Mail.Mailer,
		"mail_effective":       mails.EffectiveMailer(r),
		"gotenberg_configured": strings.TrimSpace(os.Getenv("GOTENBERG_URL")) != "",
	}

	supportGrants, _ := support.ListAdminGrants(r, 60)
	ownershipCandidates, _ := actions.ListAllOwnershipCandidates(r)
	subStats := legacy.ComputeSubscriptionStats(suscripciones)
	baseURL := ""
	if r.Host != "" {
		scheme := "https"
		if strings.HasPrefix(r.Host, "localhost") || strings.HasPrefix(r.Host, "127.0.0.1") {
			scheme = "http"
		}
		baseURL = scheme + "://" + r.Host
	}
	platformIntegrations := integrations.LoadPlatformIntegrationsView(r, baseURL)
	latestAgentVersion := integrations.GetPlatformSetting(r, "PRINT_AGENT_LATEST_VERSION")
	printAgentsTelemetry, _ := actions.ListGlobalPrintAgents(r, latestAgentVersion)
	adminHasMFA := false
	if u := models.CurrentUser(r); u != nil {
		adminHasMFA = u.HasTOTP()
	}

	return inertia.Render("Admin/Index", inertia.Props{
		"overview":              overview,
		"tenants":               tenants,
		"planes":                planes,
		"suscripciones":         suscripciones,
		"subscription_stats":    subStats,
		"platform_integrations":  platformIntegrations,
		"print_agents_telemetry": printAgentsTelemetry,
		"licencias":             licencias,
		"modulos":               modulos,
		"tenant_modules":        tenantModules,
		"addons":                addons,
		"backups":               backups,
		"audit_logs":            auditLogs,
		"system_info":           systemInfo,
		"smtp_config":           mails.LoadSMTPConfig(r),
		"mail_queue":            loadMailQueueStatus(r),
		"support_grants":        supportGrants,
		"ownership_candidates":  ownershipCandidates,
		"admin_has_mfa":         adminHasMFA,
	})
}

type storeTenantRequest struct {
	Name          string             `json:"name"`
	Email         string             `json:"email"`
	RFC           string             `json:"rfc"`
	PlanID        security.FlexInt64 `json:"plan_id"`
	Ciclo         string             `json:"ciclo"`
	FechaFin      string             `json:"fecha_fin"`
	PrecioPactado security.FlexFloat `json:"precio_pactado"`
}

type updateTenantRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	RFC   string `json:"rfc"`
}

type toggleActiveRequest struct {
	IsActive security.FlexBool `json:"is_active"`
}

type storePlanRequest struct {
	Nombre               string             `json:"nombre"`
	Slug                 string             `json:"slug"`
	Descripcion          string             `json:"descripcion"`
	Precio               security.FlexFloat `json:"precio"`
	LimiteUsuarios       security.FlexInt   `json:"limite_usuarios"`
	LimiteMedicos        string             `json:"limite_medicos"`
	LimiteConsultorios   string             `json:"limite_consultorios"`
	LimiteCamas          string             `json:"limite_camas"`
	LimiteCamasUrgencias string             `json:"limite_camas_urgencias"`
	LimiteQuirofanos     string             `json:"limite_quirofanos"`
	DeploymentMode       string             `json:"deployment_mode"`
	ModuloIDs            string             `json:"modulo_ids"`
}

type storeAddonRequest struct {
	TenantID  security.FlexInt64 `json:"tenant_id"`
	AddonType string             `json:"addon_type"`
	Quantity  security.FlexInt   `json:"quantity"`
	Precio    security.FlexFloat `json:"precio"`
	ExpiresAt string             `json:"expires_at"`
}

type storeSuscripcionRequest struct {
	TenantID             security.FlexInt64 `json:"tenant_id"`
	PlanID               security.FlexInt64 `json:"plan_id"`
	Ciclo                string             `json:"ciclo"`
	FechaInicio          string             `json:"fecha_inicio"`
	FechaFin             string             `json:"fecha_fin"`
	PrecioPactado        security.FlexFloat `json:"precio_pactado"`
	RenovacionAutomatica security.FlexBool  `json:"renovacion_automatica"`
}

type renewSuscripcionRequest struct {
	Months security.FlexInt `json:"months"`
}

type recordSubscriptionPaymentRequest struct {
	Months     security.FlexInt   `json:"months"`
	MontoMXN   security.FlexFloat `json:"monto_mxn"`
	HasAmount  security.FlexBool  `json:"has_amount"`
	Metodo     string             `json:"metodo"`
	Referencia string             `json:"referencia"`
	Notas      string             `json:"notas"`
}

type toggleSuscripcionRequest struct {
	Estado string `json:"estado"`
}

type storeLicenciaRequest struct {
	TenantID       security.FlexInt64 `json:"tenant_id"`
	ModuloID       security.FlexInt64 `json:"modulo_id"`
	FechaInicio    string             `json:"fecha_inicio"`
	FechaFin       string             `json:"fecha_fin"`
	LimiteUsuarios security.FlexInt   `json:"limite_usuarios"`
}

type saveTenantModuleRequest struct {
	TenantID  security.FlexInt64 `json:"tenant_id"`
	ModuleKey string             `json:"module_key"`
	Enabled   security.FlexBool  `json:"enabled"`
	ExpiresAt string             `json:"expires_at"`
}

func AdminStoreTenant(r *web.Request) *web.Response {
	if !isSuperAdmin(r) {
		return web.Abort(http.StatusForbidden)
	}
	if legal.IsOnPremise() {
		if ov, err := legacy.GetPlatformOverview(r); err == nil && ov.TenantsTotal >= 1 {
			inertia.Flash(r, "toast", "Modo On-Premise activo: la creación multi-tenant está deshabilitada.")
			return web.Redirect("/admin")
		}
	}
	// The panel's Inertia form posts JSON, which r.FormValue does not read; Bind reads JSON and form bodies.
	form, err := r.Bind[storeTenantRequest]()
	if err != nil {
		return web.Fail(err)
	}
	name := strings.TrimSpace(form.Name)
	email := strings.TrimSpace(form.Email)
	if name == "" || email == "" {
		inertia.Flash(r, "toast", "Escribe el nombre de la clínica y el correo del administrador.")
		return web.Redirect("/admin")
	}
	t, _, err := activations.RegisterClinicWithAdmin(r, legacy.CreateAdminTenantInput{
		Name:  name,
		Email: email,
		RFC:   strings.TrimSpace(form.RFC),
	}, tenantadmin.AvailablePermissions)
	if err != nil && !errors.Is(err, activations.ErrActivationNotSent) {
		if errors.Is(err, activations.ErrEmailInUse) {
			inertia.Flash(r, "toast", "No se registró la clínica: "+activations.ErrEmailInUse.Error()+".")
		} else {
			slog.ErrorContext(r, "clinic registration failed", "error", err)
			inertia.Flash(r, "toast", "No se pudo registrar la clínica. Intenta de nuevo.")
		}
		return web.Redirect("/admin")
	}

	planAppliedMsg := ""
	if planID := int64(form.PlanID); planID > 0 {
		ciclo := strings.ToLower(strings.TrimSpace(form.Ciclo))
		if ciclo != "anual" {
			ciclo = "mensual"
		}
		now := time.Now().UTC()
		fechaInicio := now.Format("2006-01-02")
		fechaFin := strings.TrimSpace(form.FechaFin)
		if fechaFin == "" {
			if ciclo == "anual" {
				fechaFin = now.AddDate(1, 0, 0).Format("2006-01-02")
			} else {
				fechaFin = now.AddDate(0, 1, 0).Format("2006-01-02")
			}
		}
		precio := float64(form.PrecioPactado)
		if precio <= 0 {
			if computed, perr := legacy.ComputePlanPrice(r, planID, ciclo); perr == nil {
				precio = computed
			}
		}
		var adminUserID int64
		if u := models.CurrentUser(r); u != nil {
			adminUserID = u.ID
		}
		if sub, serr := legacy.CreateAdminSuscripcion(r, adminUserID, legacy.CreateAdminSuscripcionInput{
			TenantID:             t.ID,
			PlanID:               planID,
			Ciclo:                ciclo,
			FechaInicio:          fechaInicio,
			FechaFin:             fechaFin,
			PrecioPactado:        precio,
			Moneda:               "MXN",
			RenovacionAutomatica: false,
		}); serr == nil {
			var expPtr *time.Time
			if parsed, perr := time.Parse("2006-01-02", fechaFin); perr == nil {
				expPtr = &parsed
			}
			_ = legacy.SyncPlanModulesToTenant(r, t.ID, planID, expPtr)
			_ = security.RecordAudit(r, "admin.suscripcion_created", "public.suscripciones", sub.ID, map[string]any{"tenant_id": t.ID, "plan_id": planID, "ciclo": ciclo})
			planAppliedMsg = " Plan y módulos activados automáticamente."
		} else {
			slog.WarnContext(r, "failed to auto-assign plan on tenant creation", "tenant_id", t.ID, "plan_id", planID, "error", serr)
		}
	}

	_ = security.RecordAudit(r, "admin.tenant_created", "public.tenants", t.ID, map[string]any{"name": t.Name, "plan_id": int64(form.PlanID)})
	if err != nil {
		inertia.Flash(r, "toast", "Clínica registrada, pero no se pudo enviar el correo de activación. Usa 'Reenviar activación'."+planAppliedMsg)
		return web.Redirect("/admin")
	}
	inertia.Flash(r, "toast", "Clínica registrada. Enviamos el enlace de activación a "+strings.ToLower(email)+"."+planAppliedMsg)
	return web.Redirect("/admin")
}

func AdminUpdateTenant(r *web.Request) *web.Response {
	if !isSuperAdmin(r) {
		return web.Abort(http.StatusForbidden)
	}
	id, err := r.PathInt("id")
	if err != nil || id <= 0 {
		return web.Redirect("/admin")
	}
	form, err := r.Bind[updateTenantRequest]()
	if err != nil {
		return web.Fail(err)
	}
	name := strings.TrimSpace(form.Name)
	email := strings.TrimSpace(form.Email)
	rfc := strings.TrimSpace(form.RFC)
	if name == "" || email == "" {
		inertia.Flash(r, "toast", "Nombre y correo son obligatorios.")
		return web.Redirect("/admin")
	}
	if _, err := legacy.UpdateAdminTenant(r, id, name, email, rfc); err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/admin")
	}
	_ = security.RecordAudit(r, "admin.tenant_updated", "public.tenants", id, map[string]any{"name": name})
	inertia.Flash(r, "toast", "Datos de la clínica actualizados.")
	return web.Redirect("/admin")
}

func AdminToggleTenant(r *web.Request) *web.Response {
	if !isSuperAdmin(r) {
		return web.Abort(http.StatusForbidden)
	}
	id, err := r.PathInt("id")
	if err != nil || id <= 0 {
		return web.Redirect("/admin")
	}
	form, err := r.Bind[toggleActiveRequest]()
	if err != nil {
		return web.Fail(err)
	}
	active := bool(form.IsActive)
	estado := "suspendido"
	if active {
		estado = "activo"
	}
	if _, err := legacy.UpdateAdminTenantStatus(r, id, legacy.UpdateTenantStatusInput{
		IsActive: active,
		Estado:   estado,
	}); err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/admin")
	}
	_ = security.RecordAudit(r, "admin.tenant_status", "public.tenants", id, map[string]any{"estado": estado})
	inertia.Flash(r, "toast", "Estado de clínica actualizado.")
	return web.Redirect("/admin")
}

type purgeTenantRequest struct {
	ConfirmName string `json:"confirm_name" form:"confirm_name"`
}

func AdminPurgeTenant(r *web.Request) *web.Response {
	if !isSuperAdmin(r) {
		return web.Abort(http.StatusForbidden)
	}
	id, err := r.PathInt("id")
	if err != nil || id <= 0 {
		return web.Redirect("/admin")
	}
	form, err := r.Bind[purgeTenantRequest]()
	if err != nil {
		return web.Fail(err)
	}
	confirm := strings.TrimSpace(form.ConfirmName)
	if confirm == "" {
		inertia.Flash(r, "toast", "Escribe el nombre exacto de la clínica para confirmar el borrado permanente.")
		return web.Redirect("/admin")
	}
	var existing struct {
		Name string `db:"name"`
	}
	existing, err = db.SelectOne[struct {
		Name string `db:"name"`
	}](legacy.Conn(r), `select name from public.tenants where id = ?`, id)
	if err != nil {
		inertia.Flash(r, "toast", "Clínica no encontrada.")
		return web.Redirect("/admin")
	}
	if !strings.EqualFold(strings.TrimSpace(existing.Name), confirm) {
		inertia.Flash(r, "toast", "El nombre de confirmación no coincide con la clínica.")
		return web.Redirect("/admin")
	}
	deletedName, err := legacy.PurgeAdminTenant(r, id)
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/admin")
	}
	_ = security.RecordAudit(r, "admin.tenant_purged", "public.tenants", id, map[string]any{"name": deletedName, "retention_days": 90})
	inertia.Flash(r, "toast", "Clínica y datos asociados eliminados permanentemente: "+deletedName)
	return web.Redirect("/admin")
}

func parseOptionalInt(raw string) *int {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return nil
	}
	return &v
}

func AdminStorePlan(r *web.Request) *web.Response {
	if !isSuperAdmin(r) {
		return web.Abort(http.StatusForbidden)
	}
	form, err := r.Bind[storePlanRequest]()
	if err != nil {
		return web.Fail(err)
	}
	nombre := strings.TrimSpace(form.Nombre)
	slug := strings.TrimSpace(form.Slug)
	precio := float64(form.Precio)
	limUsuarios := int(form.LimiteUsuarios)
	if nombre == "" || slug == "" {
		return web.Redirect("/admin")
	}
	mode := strings.TrimSpace(form.DeploymentMode)
	if mode != "on_premise" {
		mode = "saas"
		if limUsuarios <= 0 {
			limUsuarios = 3
		}
	}

	var modIDs []int64
	for _, part := range strings.Split(form.ModuloIDs, ",") {
		if id, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64); err == nil && id > 0 {
			modIDs = append(modIDs, id)
		}
	}

	p, err := legacy.CreateAdminPlan(r, legacy.CreateAdminPlanInput{
		Nombre:               nombre,
		Slug:                 slug,
		Descripcion:          strings.TrimSpace(form.Descripcion),
		Precio:               precio,
		LimiteUsuarios:       limUsuarios,
		LimiteMedicos:        parseOptionalInt(form.LimiteMedicos),
		LimiteConsultorios:   parseOptionalInt(form.LimiteConsultorios),
		LimiteCamas:          parseOptionalInt(form.LimiteCamas),
		LimiteCamasUrgencias: parseOptionalInt(form.LimiteCamasUrgencias),
		LimiteQuirofanos:     parseOptionalInt(form.LimiteQuirofanos),
		DeploymentMode:       mode,
		ModuloIDs:            modIDs,
	})
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/admin")
	}
	_ = security.RecordAudit(r, "admin.plan_created", "public.planes", p.ID, map[string]any{"slug": p.Slug, "mode": mode})
	inertia.Flash(r, "toast", "Plan comercial dinámico creado.")
	return web.Redirect("/admin")
}

func AdminStoreAddon(r *web.Request) *web.Response {
	if !isSuperAdmin(r) {
		return web.Abort(http.StatusForbidden)
	}
	form, err := r.Bind[storeAddonRequest]()
	if err != nil {
		return web.Fail(err)
	}
	tenantID := int64(form.TenantID)
	addonType := strings.ToLower(strings.TrimSpace(form.AddonType))
	quantity := int(form.Quantity)
	precio := float64(form.Precio)
	expiresAt := strings.TrimSpace(form.ExpiresAt)

	if tenantID <= 0 || addonType == "" || quantity <= 0 {
		inertia.Flash(r, "toast", "Clínica, tipo de add-on y paquete son obligatorios.")
		return web.Redirect("/admin")
	}
	ad, err := legacy.CreateAdminTenantAddon(r, legacy.CreateTenantAddonInput{
		TenantID:  tenantID,
		AddonType: addonType,
		Quantity:  quantity,
		Precio:    precio,
		ExpiresAt: expiresAt,
	})
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/admin")
	}
	_ = security.RecordAudit(r, "admin.addon_created", "public.tenant_addons", ad.ID, map[string]any{"tenant_id": tenantID, "type": addonType, "qty": quantity})
	inertia.Flash(r, "toast", fmt.Sprintf("Add-on +%d (%s) asignado a clínica #%d.", quantity, addonType, tenantID))
	return web.Redirect("/admin")
}

func AdminToggleAddon(r *web.Request) *web.Response {
	if !isSuperAdmin(r) {
		return web.Abort(http.StatusForbidden)
	}
	id, err := r.PathInt("id")
	if err != nil || id <= 0 {
		return web.Redirect("/admin")
	}
	form, err := r.Bind[toggleActiveRequest]()
	if err != nil {
		return web.Fail(err)
	}
	active := bool(form.IsActive)
	if _, err := legacy.ToggleAdminTenantAddon(r, id, active); err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/admin")
	}
	_ = security.RecordAudit(r, "admin.addon_toggled", "public.tenant_addons", id, map[string]any{"is_active": active})
	inertia.Flash(r, "toast", "Estado del paquete add-on actualizado.")
	return web.Redirect("/admin")
}

func AdminTogglePlan(r *web.Request) *web.Response {
	if !isSuperAdmin(r) {
		return web.Abort(http.StatusForbidden)
	}
	id, err := r.PathInt("id")
	if err != nil || id <= 0 {
		return web.Redirect("/admin")
	}
	form, err := r.Bind[toggleActiveRequest]()
	if err != nil {
		return web.Fail(err)
	}
	active := bool(form.IsActive)
	if _, err := legacy.ToggleAdminPlan(r, id, active); err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/admin")
	}
	_ = security.RecordAudit(r, "admin.plan_toggled", "public.planes", id, map[string]any{"is_active": active})
	inertia.Flash(r, "toast", "Estado del plan actualizado.")
	return web.Redirect("/admin")
}

func AdminStoreSuscripcion(r *web.Request) *web.Response {
	if !isSuperAdmin(r) {
		return web.Abort(http.StatusForbidden)
	}
	user := models.CurrentUser(r)
	form, err := r.Bind[storeSuscripcionRequest]()
	if err != nil {
		return web.Fail(err)
	}
	tenantID := int64(form.TenantID)
	planID := int64(form.PlanID)
	ciclo := strings.ToLower(strings.TrimSpace(form.Ciclo))
	if ciclo != "anual" {
		ciclo = "mensual"
	}
	fechaInicio := strings.TrimSpace(form.FechaInicio)
	fechaFin := strings.TrimSpace(form.FechaFin)
	precio := float64(form.PrecioPactado)

	if tenantID <= 0 || planID <= 0 || fechaInicio == "" || fechaFin == "" {
		inertia.Flash(r, "toast", "Clínica, plan, fecha de inicio y fecha fin son obligatorios.")
		return web.Redirect("/admin")
	}
	if precio <= 0 {
		if computed, perr := legacy.ComputePlanPrice(r, planID, ciclo); perr == nil {
			precio = computed
		}
	}
	sub, err := legacy.CreateAdminSuscripcion(r, user.ID, legacy.CreateAdminSuscripcionInput{
		TenantID:             tenantID,
		PlanID:               planID,
		Ciclo:                ciclo,
		FechaInicio:          fechaInicio,
		FechaFin:             fechaFin,
		PrecioPactado:        precio,
		Moneda:               "MXN",
		RenovacionAutomatica: bool(form.RenovacionAutomatica),
	})
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/admin")
	}
	expPtr := legacy.ModuleExpiryWithGrace(fechaFin, 10)
	_ = legacy.SyncPlanModulesToTenant(r, tenantID, planID, expPtr)
	_ = security.RecordAudit(r, "admin.suscripcion_created", "public.suscripciones", sub.ID, map[string]any{"tenant_id": tenantID, "plan_id": planID, "ciclo": ciclo})
	inertia.Flash(r, "toast", "Suscripción registrada y módulos del plan sincronizados automáticamente.")
	return web.Redirect("/admin")
}

type assignTenantPlanRequest struct {
	PlanID        security.FlexInt64 `json:"plan_id"`
	Ciclo         string             `json:"ciclo"`
	FechaInicio   string             `json:"fecha_inicio"`
	FechaFin      string             `json:"fecha_fin"`
	DiasGracia    security.FlexInt64 `json:"dias_gracia"`
	HasPrecio     security.FlexBool  `json:"has_precio"`
	PrecioPactado security.FlexFloat `json:"precio_pactado"`
	Notas         string             `json:"notas"`
}

func AdminAssignTenantPlan(r *web.Request) *web.Response {
	if !isSuperAdmin(r) {
		return web.Abort(http.StatusForbidden)
	}
	tenantID, err := r.PathInt("id")
	if err != nil || tenantID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[assignTenantPlanRequest]()
	if err != nil {
		return web.Fail(err)
	}
	var actorID int64
	if u := models.CurrentUser(r); u != nil {
		actorID = u.ID
	}
	diasGracia := 10
	if int64(form.DiasGracia) > 0 {
		diasGracia = int(form.DiasGracia)
	}
	sub, err := legacy.AssignTenantPlan(r, actorID, legacy.AssignTenantPlanInput{
		TenantID:      tenantID,
		PlanID:        int64(form.PlanID),
		Ciclo:         form.Ciclo,
		FechaInicio:   form.FechaInicio,
		FechaFin:      form.FechaFin,
		DiasGracia:    diasGracia,
		HasPrecio:     bool(form.HasPrecio) || float64(form.PrecioPactado) > 0,
		PrecioPactado: float64(form.PrecioPactado),
		Notes:         form.Notas,
	})
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/admin")
	}
	_ = security.RecordAudit(r, "admin.tenant_plan_assigned", "public.suscripciones", sub.ID, map[string]any{
		"tenant_id":   tenantID,
		"plan_id":     sub.PlanID,
		"ciclo":       sub.Ciclo,
		"fecha_fin":   sub.FechaFin,
		"dias_gracia": sub.DiasGracia,
	})
	inertia.Flash(r, "toast", "Plan asignado y módulos del tenant sincronizados automáticamente.")
	return web.Redirect("/admin")
}

func AdminRenewSuscripcion(r *web.Request) *web.Response {
	if !isSuperAdmin(r) {
		return web.Abort(http.StatusForbidden)
	}
	id, err := r.PathInt("id")
	if err != nil || id <= 0 {
		return web.Redirect("/admin")
	}
	form, err := r.Bind[renewSuscripcionRequest]()
	if err != nil {
		return web.Fail(err)
	}
	months := int(form.Months)
	if months <= 0 {
		months = 1
	}
	if _, err := legacy.RenewAdminSuscripcion(r, id, months); err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/admin")
	}
	_ = security.RecordAudit(r, "admin.suscripcion_renewed", "public.suscripciones", id, map[string]any{"months": months})
	inertia.Flash(r, "toast", fmt.Sprintf("Suscripción renovada por %d mes(es) y vigencia de módulos actualizada.", months))
	return web.Redirect("/admin")
}

func AdminRecordSuscripcionPayment(r *web.Request) *web.Response {
	if !isSuperAdmin(r) {
		return web.Abort(http.StatusForbidden)
	}
	id, err := r.PathInt("id")
	if err != nil || id <= 0 {
		return web.Redirect("/admin")
	}
	form, err := r.Bind[recordSubscriptionPaymentRequest]()
	if err != nil {
		return web.Fail(err)
	}
	months := int(form.Months)
	if months <= 0 {
		months = 1
	}
	var amountPtr *float64
	if bool(form.HasAmount) || float64(form.MontoMXN) > 0 {
		v := float64(form.MontoMXN)
		amountPtr = &v
	}
	var userID int64
	if u := models.CurrentUser(r); u != nil {
		userID = u.ID
	}
	payment, err := legacy.RecordSubscriptionPayment(r, legacy.RecordSubscriptionPaymentInput{
		SuscripcionID: id,
		Months:        months,
		AmountMXN:     amountPtr,
		Method:        form.Metodo,
		Reference:     form.Referencia,
		Notes:         form.Notas,
		RecordedByID:  userID,
	})
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/admin")
	}
	_ = security.RecordAudit(r, "admin.suscripcion_payment_recorded", "public.suscripcion_pagos", payment.ID, map[string]any{
		"tenant_id":         payment.TenantID,
		"suscripcion_id":    payment.SuscripcionID,
		"monto_mxn":         payment.MontoMXN,
		"meses":             payment.Meses,
		"metodo":            payment.Metodo,
		"fecha_fin_despues": payment.FechaFinDespues,
	})
	inertia.Flash(r, "toast", fmt.Sprintf("Pago registrado ($%.2f MXN). Vigente hasta %s.", payment.MontoMXN, payment.FechaFinDespues))
	return web.Redirect("/admin")
}

func AdminListSuscripcionPayments(r *web.Request) *web.Response {
	if !isSuperAdmin(r) {
		return web.Abort(http.StatusForbidden)
	}
	id, err := r.PathInt("id")
	if err != nil || id <= 0 {
		return web.JSON(map[string]any{"payments": []legacy.SubscriptionPaymentRecord{}})
	}
	payments, err := legacy.ListSubscriptionPayments(r, id, 50)
	if err != nil {
		return web.JSON(map[string]any{"payments": []legacy.SubscriptionPaymentRecord{}})
	}
	return web.JSON(map[string]any{"payments": payments})
}

func AdminToggleSuscripcion(r *web.Request) *web.Response {
	if !isSuperAdmin(r) {
		return web.Abort(http.StatusForbidden)
	}
	id, err := r.PathInt("id")
	if err != nil || id <= 0 {
		return web.Redirect("/admin")
	}
	form, err := r.Bind[toggleSuscripcionRequest]()
	if err != nil {
		return web.Fail(err)
	}
	estado := strings.TrimSpace(form.Estado)
	if estado != "activa" && estado != "suspendida" && estado != "cancelada" {
		estado = "suspendida"
	}
	if _, err := legacy.UpdateAdminSuscripcionEstado(r, id, estado); err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/admin")
	}
	_ = security.RecordAudit(r, "admin.suscripcion_status", "public.suscripciones", id, map[string]any{"estado": estado})
	inertia.Flash(r, "toast", "Estado de suscripción actualizado.")
	return web.Redirect("/admin")
}

func AdminExportSuscripcionesCSV(r *web.Request) *web.Response {
	if !isSuperAdmin(r) {
		return web.Abort(http.StatusForbidden)
	}
	items, err := legacy.ListAdminSuscripciones(r, 200)
	if err != nil {
		return web.Fail(err)
	}
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{"ID", "TenantID", "PlanID", "Estado", "Ciclo", "FechaInicio", "FechaFin", "PrecioPactado", "Moneda", "EstadoPago"})
	for _, s := range items {
		fin := ""
		if s.FechaFin != nil {
			fin = *s.FechaFin
		}
		pago := ""
		if s.EstadoPago != nil {
			pago = *s.EstadoPago
		}
		_ = w.Write([]string{
			strconv.FormatInt(s.ID, 10),
			strconv.FormatInt(s.TenantID, 10),
			strconv.FormatInt(s.PlanID, 10),
			security.CSVCell(s.Estado),
			security.CSVCell(s.Ciclo),
			security.CSVCell(s.FechaInicio),
			security.CSVCell(fin),
			fmt.Sprintf("%.2f", s.PrecioPactado),
			security.CSVCell(s.Moneda),
			security.CSVCell(pago),
		})
	}
	w.Flush()
	filename := fmt.Sprintf("suscripciones-omnia-%s.csv", time.Now().UTC().Format("20060102"))
	return web.Attachment(filename, bytes.NewReader(buf.Bytes())).
		WithHeader("Content-Type", "text/csv; charset=utf-8")
}

func AdminStoreLicencia(r *web.Request) *web.Response {
	if !isSuperAdmin(r) {
		return web.Abort(http.StatusForbidden)
	}
	form, err := r.Bind[storeLicenciaRequest]()
	if err != nil {
		return web.Fail(err)
	}
	tenantID := int64(form.TenantID)
	moduloID := int64(form.ModuloID)
	fechaInicio := strings.TrimSpace(form.FechaInicio)
	fechaFin := strings.TrimSpace(form.FechaFin)
	limUsuarios := int(form.LimiteUsuarios)

	if tenantID <= 0 || moduloID <= 0 || fechaInicio == "" || fechaFin == "" {
		inertia.Flash(r, "toast", "Clínica, módulo, fecha inicio y fecha fin son obligatorios.")
		return web.Redirect("/admin")
	}
	var limPtr *int
	if limUsuarios > 0 {
		limPtr = &limUsuarios
	}
	lic, err := legacy.CreateAdminLicencia(r, legacy.CreateAdminLicenciaInput{
		TenantID:       tenantID,
		ModuloID:       moduloID,
		FechaInicio:    fechaInicio,
		FechaFin:       fechaFin,
		LimiteUsuarios: limPtr,
	})
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/admin")
	}
	_ = security.RecordAudit(r, "admin.licencia_created", "public.licencias", lic.ID, map[string]any{"tenant_id": tenantID, "modulo_id": moduloID})
	inertia.Flash(r, "toast", "Licencia de módulo emitida correctamente.")
	return web.Redirect("/admin")
}

func AdminToggleLicencia(r *web.Request) *web.Response {
	if !isSuperAdmin(r) {
		return web.Abort(http.StatusForbidden)
	}
	id, err := r.PathInt("id")
	if err != nil || id <= 0 {
		return web.Redirect("/admin")
	}
	form, err := r.Bind[toggleActiveRequest]()
	if err != nil {
		return web.Fail(err)
	}
	active := bool(form.IsActive)
	if _, err := legacy.ToggleAdminLicencia(r, id, active); err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/admin")
	}
	_ = security.RecordAudit(r, "admin.licencia_toggled", "public.licencias", id, map[string]any{"is_active": active})
	inertia.Flash(r, "toast", "Estado de licencia actualizado.")
	return web.Redirect("/admin")
}

func AdminSaveTenantModule(r *web.Request) *web.Response {
	if !isSuperAdmin(r) {
		return web.Abort(http.StatusForbidden)
	}
	form, err := r.Bind[saveTenantModuleRequest]()
	if err != nil {
		return web.Fail(err)
	}
	tenantID := int64(form.TenantID)
	moduleKey := strings.ToLower(strings.TrimSpace(form.ModuleKey))
	enabled := bool(form.Enabled)
	if tenantID <= 0 || moduleKey == "" {
		inertia.Flash(r, "toast", "Selecciona clínica y módulo.")
		return web.Redirect("/admin")
	}
	var expiresAt *time.Time
	if expStr := strings.TrimSpace(form.ExpiresAt); expStr != "" {
		if parsed, err := time.Parse("2006-01-02", expStr); err == nil {
			expiresAt = &parsed
		}
	}
	if err := legacy.UpsertAdminTenantModule(r, tenantID, moduleKey, enabled, expiresAt); err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/admin")
	}
	_ = security.RecordAudit(r, "admin.tenant_module_saved", "public.tenant_modules", tenantID, map[string]any{"module_key": moduleKey, "enabled": enabled})
	inertia.Flash(r, "toast", fmt.Sprintf("Módulo '%s' actualizado para la clínica #%d.", moduleKey, tenantID))
	return web.Redirect("/admin")
}

type TestMailInput struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *TestMailInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
	)
}

func AdminSendTestMail(r *web.Request) *web.Response {
	if !isSuperAdmin(r) {
		return web.Abort(http.StatusForbidden)
	}
	form, err := r.Validate[TestMailInput]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	requestedBy := "super-admin"
	if user != nil && user.Email != "" {
		requestedBy = user.Email
	}
	mailable := mails.PlatformTestMail{
		RequestedBy: requestedBy,
		Environment: string(config.From(r).App.Env),
		SentAt:      time.Now().UTC().Format(time.RFC3339),
	}
	target := strings.TrimSpace(form.Email)

	smtpCfg := mails.LoadSMTPConfig(r)
	if smtpCfg.Source == "database" && smtpCfg.IsActive && smtpCfg.Host != "" {
		rendered, rerr := mail.Render(r, mailable)
		if rerr != nil {
			return web.Fail(rerr)
		}
		rendered.To = []mail.Address{mail.Addr(target)}
		if serr := (mails.DynamicSMTPTransport{}).Send(r, rendered); serr != nil {
			inertia.Flash(r, "toast", "Error SMTP enviando correo de prueba: "+serr.Error())
			return web.RedirectRoute("admin.index")
		}
		inertia.Flash(r, "toast", "Correo de prueba enviado por SMTP a "+target+".")
		return web.RedirectRoute("admin.index").With("status", "Correo de prueba enviado correctamente.")
	}

	if err := mail.To(mail.Addr(target)).Queue(r, mailable); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Correo de prueba enviado/encolado a "+target+".")
	return web.RedirectRoute("admin.index").With("status", "Correo de prueba encolado correctamente.")
}

type SaveSMTPForm struct {
	Host        string            `json:"host"`
	Port        security.FlexInt  `json:"port"`
	Encryption  string            `json:"encryption"`
	Username    string            `json:"username"`
	Password    string            `json:"password"`
	FromAddress string            `json:"from_address"`
	FromName    string            `json:"from_name"`
	IsActive    security.FlexBool `json:"is_active"`
}

func (f *SaveSMTPForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Host, rule.Required, rule.Max(255)),
	)
}

func AdminSaveSMTP(r *web.Request) *web.Response {
	if !isSuperAdmin(r) {
		return web.Abort(http.StatusForbidden)
	}
	form, err := r.Validate[SaveSMTPForm]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	var updatedBy int64
	if user != nil {
		updatedBy = user.ID
	}

	port := int(form.Port)
	if port < 1 || port > 65535 {
		port = 587
	}
	in := mails.SaveSMTPInput{
		Host:        strings.TrimSpace(form.Host),
		Port:        port,
		Encryption:  strings.TrimSpace(form.Encryption),
		Username:    strings.TrimSpace(form.Username),
		Password:    form.Password,
		FromAddress: strings.TrimSpace(form.FromAddress),
		FromName:    strings.TrimSpace(form.FromName),
		IsActive:    bool(form.IsActive),
	}

	saved, err := mails.SaveSMTPConfig(r, in, updatedBy)
	if err != nil {
		inertia.Flash(r, "toast", "No se pudo guardar la configuración SMTP: "+err.Error())
		return web.Redirect("/admin")
	}
	_ = security.RecordAudit(r, "admin.smtp_saved", "public.platform_smtp_settings", 1, map[string]any{
		"host":       saved.Host,
		"port":       saved.Port,
		"encryption": saved.Encryption,
		"is_active":  saved.IsActive,
	})
	inertia.Flash(r, "toast", fmt.Sprintf("Configuración SMTP guardada (%s:%d). Usa 'Verificar conexión' para probarla.", saved.Host, saved.Port))
	return web.Redirect("/admin")
}

type savePlatformIntegrationsRequest struct {
	MetaAppID                     string `json:"META_APP_ID" form:"META_APP_ID"`
	MetaConfigID                  string `json:"META_CONFIG_ID" form:"META_CONFIG_ID"`
	MetaGraphVersion              string `json:"META_GRAPH_VERSION" form:"META_GRAPH_VERSION"`
	MetaAppSecret                 string `json:"META_APP_SECRET" form:"META_APP_SECRET"`
	MetaVerifyToken               string `json:"META_VERIFY_TOKEN" form:"META_VERIFY_TOKEN"`
	MetaSystemToken               string `json:"META_SYSTEM_TOKEN" form:"META_SYSTEM_TOKEN"`
	MercadoPagoEnvironment        string `json:"MERCADO_PAGO_ENVIRONMENT" form:"MERCADO_PAGO_ENVIRONMENT"`
	MercadoPagoClientID           string `json:"MERCADO_PAGO_CLIENT_ID" form:"MERCADO_PAGO_CLIENT_ID"`
	MercadoPagoClientSecret       string `json:"MERCADO_PAGO_CLIENT_SECRET" form:"MERCADO_PAGO_CLIENT_SECRET"`
	MercadoPagoWebhookSecret      string `json:"MERCADO_PAGO_WEBHOOK_SIGNING_SECRET" form:"MERCADO_PAGO_WEBHOOK_SIGNING_SECRET"`
	MercadoPagoAccessToken        string `json:"MERCADO_PAGO_ACCESS_TOKEN" form:"MERCADO_PAGO_ACCESS_TOKEN"`
	MercadoPagoOAuthRedirectURI   string `json:"MERCADO_PAGO_OAUTH_REDIRECT_URI" form:"MERCADO_PAGO_OAUTH_REDIRECT_URI"`
	PlatformGeminiAPIKey          string `json:"PLATFORM_GEMINI_API_KEY" form:"PLATFORM_GEMINI_API_KEY"`
	PlatformOpenAIAPIKey          string `json:"PLATFORM_OPENAI_API_KEY" form:"PLATFORM_OPENAI_API_KEY"`
	PlatformAnthropicAPIKey       string `json:"PLATFORM_ANTHROPIC_API_KEY" form:"PLATFORM_ANTHROPIC_API_KEY"`
	PrintAgentLatestVersion       string `json:"PRINT_AGENT_LATEST_VERSION" form:"PRINT_AGENT_LATEST_VERSION"`
	PrintAgentWindowsURL          string `json:"PRINT_AGENT_WINDOWS_URL" form:"PRINT_AGENT_WINDOWS_URL"`
	PrintAgentWindowsSHA256       string `json:"PRINT_AGENT_WINDOWS_SHA256" form:"PRINT_AGENT_WINDOWS_SHA256"`
	PrintAgentReleaseNotes        string `json:"PRINT_AGENT_RELEASE_NOTES" form:"PRINT_AGENT_RELEASE_NOTES"`
	GoogleCalendarEnabled         string `json:"GOOGLE_CALENDAR_ENABLED" form:"GOOGLE_CALENDAR_ENABLED"`
	GoogleClientID                string `json:"GOOGLE_CLIENT_ID" form:"GOOGLE_CLIENT_ID"`
	GoogleClientSecret            string `json:"GOOGLE_CLIENT_SECRET" form:"GOOGLE_CLIENT_SECRET"`
	GoogleRedirectURI             string `json:"GOOGLE_REDIRECT_URI" form:"GOOGLE_REDIRECT_URI"`
	GoogleWebhookToken            string `json:"GOOGLE_WEBHOOK_TOKEN" form:"GOOGLE_WEBHOOK_TOKEN"`
}

func (s savePlatformIntegrationsRequest) toMap() map[string]string {
	raw := map[string]string{
		"META_APP_ID":                         s.MetaAppID,
		"META_CONFIG_ID":                      s.MetaConfigID,
		"META_GRAPH_VERSION":                  s.MetaGraphVersion,
		"META_APP_SECRET":                     s.MetaAppSecret,
		"META_VERIFY_TOKEN":                   s.MetaVerifyToken,
		"META_SYSTEM_TOKEN":                   s.MetaSystemToken,
		"MERCADO_PAGO_ENVIRONMENT":            s.MercadoPagoEnvironment,
		"MERCADO_PAGO_CLIENT_ID":              s.MercadoPagoClientID,
		"MERCADO_PAGO_CLIENT_SECRET":          s.MercadoPagoClientSecret,
		"MERCADO_PAGO_WEBHOOK_SIGNING_SECRET": s.MercadoPagoWebhookSecret,
		"MERCADO_PAGO_ACCESS_TOKEN":           s.MercadoPagoAccessToken,
		"MERCADO_PAGO_OAUTH_REDIRECT_URI":     s.MercadoPagoOAuthRedirectURI,
		"PLATFORM_GEMINI_API_KEY":             s.PlatformGeminiAPIKey,
		"PLATFORM_OPENAI_API_KEY":             s.PlatformOpenAIAPIKey,
		"PLATFORM_ANTHROPIC_API_KEY":          s.PlatformAnthropicAPIKey,
		"PRINT_AGENT_LATEST_VERSION":          s.PrintAgentLatestVersion,
		"PRINT_AGENT_WINDOWS_URL":             s.PrintAgentWindowsURL,
		"PRINT_AGENT_WINDOWS_SHA256":          s.PrintAgentWindowsSHA256,
		"PRINT_AGENT_RELEASE_NOTES":           s.PrintAgentReleaseNotes,
		"GOOGLE_CALENDAR_ENABLED":             s.GoogleCalendarEnabled,
		"GOOGLE_CLIENT_ID":                    s.GoogleClientID,
		"GOOGLE_CLIENT_SECRET":                s.GoogleClientSecret,
		"GOOGLE_REDIRECT_URI":                 s.GoogleRedirectURI,
		"GOOGLE_WEBHOOK_TOKEN":                s.GoogleWebhookToken,
	}
	out := make(map[string]string, len(raw))
	for k, v := range raw {
		if strings.TrimSpace(v) != "" {
			out[k] = v
		}
	}
	return out
}

func AdminSavePlatformIntegrations(r *web.Request) *web.Response {
	if !isSuperAdmin(r) {
		return web.Abort(http.StatusForbidden)
	}
	parsed, err := r.Bind[savePlatformIntegrationsRequest]()
	if err != nil {
		return web.Fail(err)
	}
	form := parsed.toMap()
	for _, def := range integrations.PlatformSettingCatalog {
		if _, exists := form[def.Key]; !exists {
			if fv := strings.TrimSpace(r.FormValue(def.Key)); fv != "" {
				form[def.Key] = fv
			}
		}
	}
	var updatedBy int64
	if u := models.CurrentUser(r); u != nil {
		updatedBy = u.ID
	}
	saved, err := integrations.SavePlatformSettings(r, form, updatedBy)
	if err != nil {
		inertia.Flash(r, "toast", "No se pudieron guardar las integraciones: "+err.Error())
		return web.Redirect("/admin")
	}
	// Audit only which keys were touched — never secret values.
	keys := make([]string, 0, len(form))
	for k := range form {
		keys = append(keys, k)
	}
	_ = security.RecordAudit(r, "admin.platform_integrations_saved", "public.platform_integration_settings", 1, map[string]any{
		"updated_count": saved,
		"keys":          keys,
	})
	inertia.Flash(r, "toast", fmt.Sprintf("Integraciones globales guardadas (%d ajuste(s) actualizados).", saved))
	return web.Redirect("/admin")
}

func AdminVerifySMTP(r *web.Request) *web.Response {
	if !isSuperAdmin(r) {
		return web.Abort(http.StatusForbidden)
	}
	cfg := mails.LoadSMTPConfig(r)
	if cfg.Host == "" {
		inertia.Flash(r, "toast", "Primero guarda el servidor SMTP antes de verificar la conexión.")
		return web.Redirect("/admin")
	}

	latency, err := mails.TestSMTPConnection(r, cfg)
	if err != nil {
		msg := err.Error()
		mails.RecordSMTPVerifyResult(r, false, msg)
		inertia.Flash(r, "toast", "Fallo al conectar con SMTP: "+msg)
		return web.Redirect("/admin")
	}

	okMsg := fmt.Sprintf("Conexión SMTP exitosa con %s:%d (%s) en %d ms.", cfg.Host, cfg.Port, strings.ToUpper(cfg.Encryption), latency.Milliseconds())
	mails.RecordSMTPVerifyResult(r, true, okMsg)
	_ = security.RecordAudit(r, "admin.smtp_verified", "public.platform_smtp_settings", 1, map[string]any{
		"host":       cfg.Host,
		"port":       cfg.Port,
		"latency_ms": latency.Milliseconds(),
	})
	inertia.Flash(r, "toast", okMsg)
	return web.Redirect("/admin")
}

func AdminResendActivation(r *web.Request) *web.Response {
	if !isSuperAdmin(r) {
		return web.Abort(http.StatusForbidden)
	}
	tenantID, err := r.PathInt("id")
	if err != nil || tenantID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	tenant, err := model.Find[models.Tenant](r, tenantID)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	email, err := activations.ResendClinicActivation(r, tenantID, tenant.Name)
	if err != nil {
		var msg string
		switch {
		case errors.Is(err, activations.ErrNoClinicAdmin):
			msg = "No se encontró un administrador para esta clínica."
		case errors.Is(err, activations.ErrAlreadyActivated):
			msg = "El administrador (" + email + ") ya activó su cuenta; no se envió un enlace nuevo."
		default:
			msg = "No se pudo enviar la activación a " + email + ": " + err.Error()
		}
		inertia.Flash(r, "toast", msg)
		return web.RedirectRoute("admin.index").With("status", msg)
	}
	_ = security.RecordAudit(r, "admin.activation_resent", "public.tenants", tenantID, map[string]any{"email": email})
	msg := "Enlace de activación enviado a " + email + "."
	inertia.Flash(r, "toast", msg)
	return web.RedirectRoute("admin.index").With("status", msg)
}
