package tokens

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/legacy"
	"app/models"
	"app/security"
	"app/tenancy"
)

var scopePermissions = map[string]string{
	"api:read":            "",
	"catalogos:read":      "",
	"asistencia:write":    "asistencia.write",
	"salud:read":          "salud.read",
	"agenda:read":         "agenda.read",
	"clinico:read":        "expediente.read",
	"clinico:write":       "expediente.write",
	"clinico:sign":        "expediente.sign",
	"certificacion:read":  "expediente.read",
	"certificacion:write": "expediente.write",
	"abasto:read":         "farmacia.read",
	"abasto:write":        "farmacia.write",
	"compras:receive":     "compras.receive",
	"farmacia:read":       "farmacia.read",
	"finanzas:read":       "finanzas.read",
	"finanzas:write":      "finanzas.write",
	"nomina:approve":      "nomina.approve",
	"facturacion:read":    "facturacion.read",
	"facturacion:create":  "facturacion.create",
	"facturacion:stamp":   "facturacion.stamp",
	"facturacion:cancel":  "facturacion.cancel",
	"seguridad:manage":    "seguridad.manage",
	"integracion:send":    "integracion.send",
}

type IssueRequest struct {
	Email      string   `json:"email" transform:"lowercase"`
	Password   string   `json:"password"`
	MFACode    *string  `json:"mfa_code"`
	DeviceName string   `json:"device_name"`
	Scopes     []string `json:"scopes"`
}

func (f *IssueRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Password, rule.Required),
		rule.Field(&f.DeviceName, rule.Required, rule.Max(100)),
		rule.Field(&f.Scopes, rule.Required, rule.Min(1), rule.Max(20)),
	)
}

func Issue(r *web.Request) *web.Response {
	form, err := r.Validate[IssueRequest]()
	if err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(5)
	key := "api-token:" + strings.ToLower(form.Email) + "|" + r.IP()
	if _, err := rate.Check(r, key, limit); err != nil {
		return web.JSON(map[string]string{"message": "Demasiados intentos."}).WithStatus(http.StatusTooManyRequests)
	}

	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		_ = rate.Hit(r, key, limit)
		return web.Fail(err)
	}
	if user == nil || user.TenantID == nil || *user.TenantID <= 0 {
		_ = rate.Hit(r, key, limit)
		return web.JSON(map[string]string{"message": "Credenciales inválidas."}).WithStatus(http.StatusUnprocessableEntity)
	}
	if !legacy.IsUserActive(r, user.ID) {
		_ = rate.Hit(r, key, limit)
		return web.JSON(map[string]string{"message": "Cuenta deshabilitada o inactiva."}).WithStatus(http.StatusForbidden)
	}

	if user.HasTOTP() {
		if form.MFACode == nil || *form.MFACode == "" {
			_ = rate.Hit(r, key, limit)
			return web.JSON(map[string]string{"message": "MFA requerido o inválido."}).WithStatus(http.StatusUnprocessableEntity)
		}
		secret, err := crypt.DecryptString(r, *user.TOTPSecret)
		if err != nil || !security.VerifyTOTP(secret, *form.MFACode, time.Now().UTC()) {
			_ = rate.Hit(r, key, limit)
			return web.JSON(map[string]string{"message": "MFA requerido o inválido."}).WithStatus(http.StatusUnprocessableEntity)
		}
	}

	uniqueScopes := make([]string, 0, len(form.Scopes))
	for _, s := range form.Scopes {
		perm, valid := scopePermissions[s]
		if !valid {
			return web.JSON(map[string]string{"message": "Alcance solicitado no permitido: " + s}).WithStatus(http.StatusUnprocessableEntity)
		}
		if perm != "" {
			allowed, err := security.HasPermission(r, user, perm)
			if err != nil {
				return web.Fail(err)
			}
			if !allowed {
				return web.JSON(map[string]string{"message": "El usuario no tiene uno de los alcances solicitados."}).WithStatus(http.StatusForbidden)
			}
		}
		if !slices.Contains(uniqueScopes, s) {
			uniqueScopes = append(uniqueScopes, s)
		}
	}

	plain, tokenHash, err := security.GenerateBearerToken()
	if err != nil {
		return web.Fail(err)
	}

	scopesRaw, _ := json.Marshal(uniqueScopes)
	expiresAt := time.Now().UTC().Add(24 * time.Hour)

	record := models.PersonalAccessToken{
		UserID:     user.ID,
		TenantID:   *user.TenantID,
		Name:       form.DeviceName,
		TokenHash:  tokenHash,
		ScopesJSON: string(scopesRaw),
		ExpiresAt:  &expiresAt,
	}
	if err := model.Create(r, &record); err != nil {
		return web.Fail(err)
	}

	_ = rate.Clear(r, key)

	return web.JSON(map[string]any{
		"token_type":   "Bearer",
		"access_token": plain,
		"expires_at":   expiresAt.Format(time.RFC3339),
		"scopes":       uniqueScopes,
	}).WithStatus(http.StatusCreated)
}

func Revoke(r *web.Request) *web.Response {
	tok, ok := security.TokenFromContext(r)
	if ok {
		_ = model.Delete(r, &tok.Token)
	}

	return web.JSON(map[string]string{"message": "Token revocado."})
}

func Meta(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	tok, _ := security.TokenFromContext(r)

	return web.JSON(map[string]any{
		"app":       config.From(r).App.Name,
		"laravel":   laravel.Version,
		"tenant_id": tenant.ID,
		"scopes":    tok.Scopes,
	})
}

func CurrentUser(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	tenant, _ := tenancy.FromContext(r)
	tok, _ := security.TokenFromContext(r)

	return web.JSON(map[string]any{
		"user":      user,
		"tenant_id": tenant.ID,
		"scopes":    tok.Scopes,
	})
}
