package profile

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/security"
	"app/tenancy"
)

type UpdateProfileInput struct {
	Name  string `json:"name"`
	Email string `json:"email" transform:"lowercase"`
}

func (f *UpdateProfileInput) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email,
			rule.Required,
			rule.Email,
			model.Unique[models.User]().Ignore(models.CurrentUser(r)),
		),
	), nil
}

type DeleteAccountInput struct {
	Password string `json:"password"`
}

func (f *DeleteAccountInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Password, rule.Required),
	)
}

func Edit(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.RedirectRoute("login")
	}

	props := inertia.Props{
		"user":            user,
		"mustVerifyEmail": user.EmailVerifiedAt == nil,
		"totpEnabled":     user.HasTOTP(),
		"totpPending":     false,
	}

	var tenantID int64
	if tenant, ok := tenancy.FromContext(r); ok && tenant.ID > 0 {
		tenantID = tenant.ID
	} else if user.TenantID != nil && *user.TenantID > 0 {
		tenantID = *user.TenantID
	}
	if tenantID > 0 {
		eligible, planName := actions.IsTenantEligibleForDirectory(r, tenantID)
		props["directoryEligible"] = eligible
		props["directoryPlanName"] = planName
		if eligible {
			props["directoryProfile"] = actions.GetDoctorDirectoryProfile(r, tenantID, user.ID)
			props["directoryConsentText"] = actions.DirectoryLegalConsentText
		}
	}

	if user.TOTPSecret != nil && *user.TOTPSecret != "" && user.TOTPConfirmedAt == nil {
		if secret, err := crypt.DecryptString(r, *user.TOTPSecret); err == nil {
			props["totpPending"] = true
			props["pendingSecret"] = secret
			props["otpauthUri"] = security.BuildOTPAuthURI(config.From(r).App.Name, user.Email, secret)
		}
	}

	return inertia.Render("Profile/Edit", props)
}

func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.RedirectRoute("login")
	}

	form, err := r.Validate[UpdateProfileInput]()
	if err != nil {
		return web.Fail(err)
	}

	newEmail := strings.ToLower(strings.TrimSpace(form.Email))
	emailChanged := !strings.EqualFold(user.Email, newEmail)

	values := db.Values{
		"name":  strings.TrimSpace(form.Name),
		"email": newEmail,
	}
	if emailChanged {
		values["email_verified_at"] = nil
	}

	if err := model.Update(r, user, values); err != nil {
		return web.Fail(err)
	}

	if emailChanged {
		_ = auth.SendVerificationLink(r, user)
	}

	_ = security.RecordAudit(r, "profile.updated", "users", user.ID, map[string]any{"email_changed": emailChanged})

	return web.RedirectRoute("profile.edit").With("status", "Perfil actualizado.")
}

func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.RedirectRoute("login")
	}

	form, err := r.Validate[DeleteAccountInput]()
	if err != nil {
		return web.Fail(err)
	}

	if !hash.Check(form.Password, user.Password) {
		return web.Invalid("password", "La contraseña no es correcta.")
	}

	_ = security.RecordAudit(r, "profile.deleted", "users", user.ID, nil)

	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, user); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)
	return web.Redirect("/")
}
