package security

import (
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	appsec "app/security"
	"app/support"
	"app/tenancy"
)

type ConfirmTOTPInput struct {
	Code string `json:"code"`
}

func (f *ConfirmTOTPInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Min(6), rule.Max(8)),
	)
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	tenant, _ := tenancy.FromContext(r)

	licenses, err := appsec.ActiveLicenses(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}

	permissions, err := appsec.UserPermissions(r, user)
	if err != nil {
		return web.Fail(err)
	}

	supportGrant, _ := support.ActiveGrantForTenant(r, tenant.ID)
	supportSessions, _ := support.ListSessionsForTenant(r, tenant.ID, 15)

	props := inertia.Props{
		"totpEnabled":      user.HasTOTP(),
		"totpPending":      false,
		"licenses":         licenses,
		"permissions":      permissions,
		"support_grant":    supportGrant,
		"support_sessions": supportSessions,
	}

	if user.TOTPSecret != nil && *user.TOTPSecret != "" && user.TOTPConfirmedAt == nil {
		secret, err := crypt.DecryptString(r, *user.TOTPSecret)
		if err == nil {
			props["totpPending"] = true
			props["pendingSecret"] = secret
			props["otpauthUri"] = appsec.BuildOTPAuthURI(config.From(r).App.Name, user.Email, secret)
		}
	}

	return inertia.Render("Security/Index", props)
}

func totpRedirectRoute(r *web.Request) string {
	ref := strings.ToLower(r.Header.Get("Referer"))
	if strings.Contains(ref, "/profile") || strings.Contains(ref, "/mfa/setup") {
		return "profile.edit"
	}
	return "security.index"
}

func EnableTOTP(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	secret, err := appsec.GenerateSecret()
	if err != nil {
		return web.Fail(err)
	}

	encrypted, err := crypt.EncryptString(r, secret)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, user, db.Values{
		"totp_secret":       encrypted,
		"totp_confirmed_at": nil,
	}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute(totpRedirectRoute(r)).With("status", "Clave TOTP generada. Ingresa el código de 6 dígitos para confirmar.")
}

func ConfirmTOTP(r *web.Request) *web.Response {
	form, err := r.Validate[ConfirmTOTPInput]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if user.TOTPSecret == nil || *user.TOTPSecret == "" {
		return web.Invalid("code", "Primero genera una clave TOTP antes de confirmar.")
	}

	secret, err := crypt.DecryptString(r, *user.TOTPSecret)
	if err != nil {
		return web.Fail(err)
	}

	if !appsec.VerifyTOTP(secret, form.Code, time.Now().UTC()) {
		return web.Invalid("code", "El código de 6 dígitos no coincide.")
	}

	now := time.Now().UTC()
	if err := model.Update(r, user, db.Values{
		"totp_confirmed_at": now,
	}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute(totpRedirectRoute(r)).With("status", "Autenticación de dos factores (TOTP) activada correctamente.")
}

func DisableTOTP(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := model.Update(r, user, db.Values{
		"totp_secret":       nil,
		"totp_confirmed_at": nil,
	}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute(totpRedirectRoute(r)).With("status", "Autenticación de dos factores (TOTP) desactivada.")
}
