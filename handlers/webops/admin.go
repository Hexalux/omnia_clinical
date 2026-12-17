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
	adminHasMFA := false
	if u := models.CurrentUser(r); u != nil {
		adminHasMFA = u.HasTOTP()
	}

	return inertia.Render("Admin/Index", inertia.Props{
		"overview":             overview,
		"tenants":              tenants,
		"planes":               planes,
		"suscripciones":        suscripciones,
		"licencias":            licencias,
		"modulos":              modulos,
		"tenant_modules":       tenantModules,
		"addons":               addons,
		"backups":              backups,
		"audit_logs":           auditLogs,
		"system_info":          systemInfo,
		"smtp_config":          mails.LoadSMTPConfig(r),
		"mail_queue":           loadMailQueueStatus(r),
		"support_grants":       supportGrants,
		"ownership_candidates": ownershipCandidates,
		"admin_has_mfa":        adminHasMFA,
	})
}

type storeTenantRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	RFC   string `json:"rfc"`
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
	_ = security.RecordAudit(r, "admin.tenant_created", "public.tenants", t.ID, map[string]any{"name": t.Name})
	if err != nil {
		inertia.Flash(r, "toast", "Clínica registrada, pero no se pudo enviar el correo de activación. Usa 'Reenviar activación'.")
		return web.Redirect("/admin")
	}
	inertia.Flash(r, "toast", "Clínica registrada. Enviamos el enlace de activación a "+strings.ToLower(email)+".")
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
	name := strings.TrimSpace(r.FormValue("name"))
	email := strings.TrimSpace(r.FormValue("email"))
	rfc := strings.TrimSpace(r.FormValue("rfc"))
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
	active := r.FormValue("is_active") == "true"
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
	nombre := strings.TrimSpace(r.FormValue("nombre"))
	slug := strings.TrimSpace(r.FormValue("slug"))
	precio, _ := strconv.ParseFloat(r.FormValue("precio"), 64)
	limUsuarios, _ := strconv.Atoi(r.FormValue("limite_usuarios"))
	if nombre == "" || slug == "" {
		return web.Redirect("/admin")
	}
	mode := strings.TrimSpace(r.FormValue("deployment_mode"))
	if mode != "on_premise" {
		mode = "saas"
		if limUsuarios <= 0 {
			limUsuarios = 3
		}
	}

	var modIDs []int64
	for _, part := range strings.Split(r.FormValue("modulo_ids"), ",") {
		if id, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64); err == nil && id > 0 {
			modIDs = append(modIDs, id)
		}
	}

	p, err := legacy.CreateAdminPlan(r, legacy.CreateAdminPlanInput{
		Nombre:               nombre,
		Slug:                 slug,
		Descripcion:          strings.TrimSpace(r.FormValue("descripcion")),
		Precio:               precio,
		LimiteUsuarios:       limUsuarios,
		LimiteMedicos:        parseOptionalInt(r.FormValue("limite_medicos")),
		LimiteConsultorios:   parseOptionalInt(r.FormValue("limite_consultorios")),
		LimiteCamas:          parseOptionalInt(r.FormValue("limite_camas")),
		LimiteCamasUrgencias: parseOptionalInt(r.FormValue("limite_camas_urgencias")),
		LimiteQuirofanos:     parseOptionalInt(r.FormValue("limite_quirofanos")),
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
	tenantID, _ := strconv.ParseInt(r.FormValue("tenant_id"), 10, 64)
	addonType := strings.ToLower(strings.TrimSpace(r.FormValue("addon_type")))
	quantity, _ := strconv.Atoi(r.FormValue("quantity"))
	precio, _ := strconv.ParseFloat(r.FormValue("precio"), 64)
	expiresAt := strings.TrimSpace(r.FormValue("expires_at"))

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
	active := r.FormValue("is_active") == "true"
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
	active := r.FormValue("is_active") == "true"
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
	tenantID, _ := strconv.ParseInt(r.FormValue("tenant_id"), 10, 64)
	planID, _ := strconv.ParseInt(r.FormValue("plan_id"), 10, 64)
	ciclo := strings.TrimSpace(r.FormValue("ciclo"))
	fechaInicio := strings.TrimSpace(r.FormValue("fecha_inicio"))
	fechaFin := strings.TrimSpace(r.FormValue("fecha_fin"))
	precio, _ := strconv.ParseFloat(r.FormValue("precio_pactado"), 64)

	if tenantID <= 0 || planID <= 0 || fechaInicio == "" || fechaFin == "" {
		inertia.Flash(r, "toast", "Clínica, plan, fecha de inicio y fecha fin son obligatorios.")
		return web.Redirect("/admin")
	}
	sub, err := legacy.CreateAdminSuscripcion(r, user.ID, legacy.CreateAdminSuscripcionInput{
		TenantID:             tenantID,
		PlanID:               planID,
		Ciclo:                ciclo,
		FechaInicio:          fechaInicio,
		FechaFin:             fechaFin,
		PrecioPactado:        precio,
		Moneda:               "MXN",
		RenovacionAutomatica: r.FormValue("renovacion_automatica") == "true" || r.FormValue("renovacion_automatica") == "1",
	})
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/admin")
	}
	var expPtr *time.Time
	if parsed, err := time.Parse("2006-01-02", fechaFin); err == nil {
		expPtr = &parsed
	}
	_ = legacy.SyncPlanModulesToTenant(r, tenantID, planID, expPtr)
	_ = security.RecordAudit(r, "admin.suscripcion_created", "public.suscripciones", sub.ID, map[string]any{"tenant_id": tenantID, "plan_id": planID})
	inertia.Flash(r, "toast", "Suscripción registrada y módulos del plan habilitados automáticamente.")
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
	months, _ := strconv.Atoi(r.FormValue("months"))
	if months <= 0 {
		months = 1
	}
	if _, err := legacy.RenewAdminSuscripcion(r, id, months); err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/admin")
	}
	_ = security.RecordAudit(r, "admin.suscripcion_renewed", "public.suscripciones", id, map[string]any{"months": months})
	inertia.Flash(r, "toast", fmt.Sprintf("Suscripción renovada por %d mes(es).", months))
	return web.Redirect("/admin")
}

func AdminToggleSuscripcion(r *web.Request) *web.Response {
	if !isSuperAdmin(r) {
		return web.Abort(http.StatusForbidden)
	}
	id, err := r.PathInt("id")
	if err != nil || id <= 0 {
		return web.Redirect("/admin")
	}
	estado := strings.TrimSpace(r.FormValue("estado"))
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
			s.Estado,
			s.Ciclo,
			s.FechaInicio,
			fin,
			fmt.Sprintf("%.2f", s.PrecioPactado),
			s.Moneda,
			pago,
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
	tenantID, _ := strconv.ParseInt(r.FormValue("tenant_id"), 10, 64)
	moduloID, _ := strconv.ParseInt(r.FormValue("modulo_id"), 10, 64)
	fechaInicio := strings.TrimSpace(r.FormValue("fecha_inicio"))
	fechaFin := strings.TrimSpace(r.FormValue("fecha_fin"))
	limUsuarios, _ := strconv.Atoi(r.FormValue("limite_usuarios"))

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
	active := r.FormValue("is_active") == "true"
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
	tenantID, _ := strconv.ParseInt(r.FormValue("tenant_id"), 10, 64)
	moduleKey := strings.ToLower(strings.TrimSpace(r.FormValue("module_key")))
	enabled := r.FormValue("enabled") == "true" || r.FormValue("enabled") == "1"
	if tenantID <= 0 || moduleKey == "" {
		inertia.Flash(r, "toast", "Selecciona clínica y módulo.")
		return web.Redirect("/admin")
	}
	var expiresAt *time.Time
	if expStr := strings.TrimSpace(r.FormValue("expires_at")); expStr != "" {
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
