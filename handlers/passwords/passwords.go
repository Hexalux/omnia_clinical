package passwords

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/legal"
	"app/mails"
	"app/models"
	"app/security"
)

type ForgotPasswordInput struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *ForgotPasswordInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
	)
}

type ResetPasswordInput struct {
	Token    string `json:"token"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *ResetPasswordInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Token, rule.Required),
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

type ForcedChangeInput struct {
	CurrentPassword string            `json:"current_password"`
	Password        string            `json:"password"`
	AcceptTerms     security.FlexBool `json:"accept_terms"`
}

func (f *ForcedChangeInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

type ConfirmPasswordInput struct {
	Password string `json:"password"`
}

func (f *ConfirmPasswordInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Password, rule.Required),
	)
}

func ShowForgotPassword(*web.Request) *web.Response {
	return inertia.Render("Auth/ForgotPassword", inertia.Props{})
}

func SendResetLink(r *web.Request) *web.Response {
	form, err := r.Validate[ForgotPasswordInput]()
	if err != nil {
		return web.Fail(err)
	}

	err = auth.SendResetLinkWith(
		r,
		strings.TrimSpace(form.Email),
		func(ctx context.Context, user *models.User, link string) error {
			return mail.To(user).Queue(ctx, mails.ResetPasswordNotification{
				Name:    user.Name,
				URL:     link,
				Minutes: 60,
			})
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("password.request").
		With("status", "Si el correo está registrado, enviamos un enlace para restablecer tu contraseña.")
}

func ShowResetPassword(r *web.Request) *web.Response {
	token := r.PathValue("token")
	email := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("email")))
	tokenExpired := false

	if email != "" {
		user, err := auth.ValidateResetToken[models.User](r, email, token)
		if err != nil {
			return web.Fail(err)
		}
		if user == nil {
			tokenExpired = true
		}
	}

	return inertia.Render("Auth/ResetPassword", inertia.Props{
		"token":        token,
		"email":        email,
		"tokenExpired": tokenExpired,
	})
}

func ResetPassword(r *web.Request) *web.Response {
	form, err := r.Validate[ResetPasswordInput]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := auth.ResetPassword[models.User](r, form.Email, form.Token, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	if user != nil && user.PasswordChangeRequired {
		_ = model.Update(r, user, db.Values{"password_change_required": false})
	}
	if user != nil {
		_ = security.RecordAudit(r, "auth.password_reset", "users", user.ID, nil)
	}

	return web.RedirectRoute("login").With("status", "Tu contraseña ha sido restablecida. Ya puedes iniciar sesión.")
}

func EditForcedChange(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.RedirectRoute("login")
	}
	if !user.PasswordChangeRequired {
		return web.RedirectRoute("dashboard")
	}

	needsTerms, scope, _ := legal.NeedsAcceptance(r, user)
	return inertia.Render("Auth/ChangePassword", inertia.Props{
		"requiresTermsAcceptance": needsTerms,
		"termsScope":              scope,
		"termsVersion":            legal.TermsVersion,
	})
}

func UpdateForcedChange(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.RedirectRoute("login")
	}

	form, err := r.Validate[ForcedChangeInput]()
	if err != nil {
		return web.Fail(err)
	}

	if !hash.Check(form.CurrentPassword, user.Password) {
		return web.Invalid("current_password", "La contraseña actual no es correcta.")
	}
	if form.Password == form.CurrentPassword {
		return web.Invalid("password", "La nueva contraseña debe ser distinta de la temporal.")
	}

	needsTerms, _, _ := legal.NeedsAcceptance(r, user)
	if needsTerms && !bool(form.AcceptTerms) {
		return web.Invalid("accept_terms", "Debes aceptar los Términos y Condiciones y el Aviso de Privacidad para continuar.")
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, user, db.Values{
		"password":                 hashed,
		"password_change_required": false,
	}); err != nil {
		return web.Fail(err)
	}

	if needsTerms {
		_ = legal.RecordAcceptance(r, user, r.IP(), r.Header.Get("User-Agent"))
		_ = security.RecordAudit(r, "legal.terms_accepted", "users", user.ID, map[string]any{
			"terms_version": legal.TermsVersion,
		})
	}

	r.Session().Put(security.PasswordConfirmedAtSessionKey, time.Now().UTC().Unix())
	_ = security.RecordAudit(r, "password_changed_after_temporary", "users", user.ID, nil)

	return web.RedirectRoute("dashboard").With("status", "Contraseña actualizada correctamente.")
}

func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.RedirectRoute("login")
	}

	form, err := r.Validate[ForcedChangeInput]()
	if err != nil {
		return web.Fail(err)
	}

	if !hash.Check(form.CurrentPassword, user.Password) {
		return web.Invalid("current_password", "La contraseña actual no es correcta.")
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, user, db.Values{
		"password":                 hashed,
		"password_change_required": false,
	}); err != nil {
		return web.Fail(err)
	}

	r.Session().Put(security.PasswordConfirmedAtSessionKey, time.Now().UTC().Unix())
	_ = security.RecordAudit(r, "auth.password_updated", "users", user.ID, nil)

	return web.RedirectRoute("profile.edit").With("status", "Contraseña actualizada.")
}

func ShowConfirm(*web.Request) *web.Response {
	return inertia.Render("Auth/ConfirmPassword", inertia.Props{})
}

func StoreConfirm(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.RedirectRoute("login")
	}

	form, err := r.Validate[ConfirmPasswordInput]()
	if err != nil {
		return web.Fail(err)
	}

	if !hash.Check(form.Password, user.Password) {
		return web.Invalid("password", "La contraseña ingresada no es correcta.")
	}

	r.Session().Put(security.PasswordConfirmedAtSessionKey, time.Now().UTC().Unix())
	return auth.RedirectIntendedRoute("dashboard")
}
