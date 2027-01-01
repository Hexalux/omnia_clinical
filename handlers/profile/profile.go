package profile

import (
	"io"
	"net/http"
	"strings"
	"time"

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

func UpdateProfessional(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.RedirectRoute("login")
	}

	r.Body = http.MaxBytesReader(nil, r.Body, 3*1024*1024)
	_ = r.ParseMultipartForm(4 << 20)

	var tenantID int64
	if tenant, ok := tenancy.FromContext(r); ok && tenant.ID > 0 {
		tenantID = tenant.ID
	} else if user.TenantID != nil && *user.TenantID > 0 {
		tenantID = *user.TenantID
	}

	specialty := strings.TrimSpace(r.FormValue("specialty"))
	subspecialty := strings.TrimSpace(r.FormValue("subspecialty"))
	cedula := strings.TrimSpace(r.FormValue("cedula_profesional"))
	cedulaEsp := strings.TrimSpace(r.FormValue("cedula_especialidad"))
	universidad := strings.TrimSpace(r.FormValue("universidad"))

	var photoURL any
	hasNewPhoto := false
	if file, _, ferr := r.FormFile("photo"); ferr == nil && file != nil {
		defer file.Close()
		data, rerr := io.ReadAll(io.LimitReader(file, (2*1024*1024)+1))
		if rerr != nil {
			inertia.Flash(r, "toast", "No se pudo leer la fotografía seleccionada.")
			return web.RedirectRoute("profile.edit")
		}
		savedURL, serr := actions.SaveDirectoryPhoto(tenantID, user.ID, data)
		if serr != nil {
			inertia.Flash(r, "toast", serr.Error())
			return web.RedirectRoute("profile.edit")
		}
		photoURL = savedURL
		hasNewPhoto = true
	}

	nullStr := func(s string) any {
		if s == "" {
			return nil
		}
		return s
	}

	values := db.Values{
		"specialty":           nullStr(specialty),
		"subspecialty":        nullStr(subspecialty),
		"cedula_profesional":  nullStr(cedula),
		"cedula_especialidad": nullStr(cedulaEsp),
		"universidad":         nullStr(universidad),
	}
	if hasNewPhoto {
		values["photo_url"] = photoURL
	}

	if err := model.Update(r, user, values); err != nil {
		return web.Fail(err)
	}

	// Keep any existing Medical Directory profile synced with updated credentials & photo.
	if tenantID > 0 {
		syncPhoto := ""
		if hasNewPhoto {
			syncPhoto, _ = photoURL.(string)
		} else if user.PhotoURL != nil {
			syncPhoto = strings.TrimSpace(*user.PhotoURL)
		}
		_, _ = db.Exec(r,
			`update public.medical_directory_profiles
			 set specialty = coalesce(nullif(?, ''), specialty),
			     subspecialty = nullif(?, ''),
			     cedula = nullif(?, ''),
			     photo_url = coalesce(nullif(?, ''), photo_url),
			     updated_at = ?
			 where tenant_id = ? and user_id = ?`,
			specialty, subspecialty, cedula, syncPhoto, time.Now().UTC(), tenantID, user.ID,
		)
	}

	_ = security.RecordAudit(r, "profile.professional_updated", "users", user.ID, map[string]any{
		"specialty":    specialty,
		"subspecialty": subspecialty,
		"has_photo":    hasNewPhoto,
	})

	inertia.Flash(r, "toast", "Datos profesionales y credenciales médicas guardados correctamente.")
	return web.RedirectRoute("profile.edit")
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
