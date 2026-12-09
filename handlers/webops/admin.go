package webops

import (
	"net/http"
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

	"app/handlers/activations"
	"app/legacy"
	"app/mails"
	"app/models"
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
	tenants, _ := legacy.ListAdminTenants(r, 50)
	planes, _ := legacy.ListAdminPlanes(r)
	suscripciones, _ := legacy.ListAdminSuscripciones(r, 40)
	licencias, _ := legacy.ListAdminLicencias(r, 40)
	backups, _ := legacy.ListPlatformBackups(r, 15)

	return inertia.Render("Admin/Index", inertia.Props{
		"overview":      overview,
		"tenants":       tenants,
		"planes":        planes,
		"suscripciones": suscripciones,
		"licencias":     licencias,
		"backups":       backups,
	})
}

func AdminStoreTenant(r *web.Request) *web.Response {
	if !isSuperAdmin(r) {
		return web.Abort(http.StatusForbidden)
	}
	name := strings.TrimSpace(r.FormValue("name"))
	email := strings.TrimSpace(r.FormValue("email"))
	if name == "" || email == "" {
		return web.Redirect("/admin")
	}
	if _, err := legacy.CreateAdminTenant(r, legacy.CreateAdminTenantInput{
		Name:  name,
		Email: email,
		RFC:   strings.TrimSpace(r.FormValue("rfc")),
	}); err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/admin")
	}
	inertia.Flash(r, "toast", "Clínica registrada en la plataforma.")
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
	inertia.Flash(r, "toast", "Estado de clínica actualizado.")
	return web.Redirect("/admin")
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
	if limUsuarios <= 0 {
		limUsuarios = 10
	}
	if _, err := legacy.CreateAdminPlan(r, legacy.CreateAdminPlanInput{
		Nombre:         nombre,
		Slug:           slug,
		Precio:         precio,
		LimiteUsuarios: limUsuarios,
	}); err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/admin")
	}
	inertia.Flash(r, "toast", "Plan comercial creado.")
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
	if err := mail.To(mail.Addr(strings.TrimSpace(form.Email))).Queue(r, mails.PlatformTestMail{
		RequestedBy: requestedBy,
		Environment: string(config.From(r).App.Env),
		SentAt:      time.Now().UTC().Format(time.RFC3339),
	}); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("admin.index").With("status", "Correo de prueba encolado correctamente.")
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
	users, err := db.Select[models.User](r, `select * from users where tenant_id = ? order by id asc limit 1`, tenantID)
	if err != nil || len(users) == 0 {
		return web.RedirectRoute("admin.index").With("status", "No se encontró usuario administrador para esta clínica.")
	}
	if _, err := activations.IssueToken(r, &users[0], tenant.Name); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("admin.index").With("status", "Enlace de activación reenviado por correo.")
}
