package supportaccess

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/mails"
	"app/models"
	"app/security"
	"app/support"
)

type EnterSupportForm struct {
	Reason   string `json:"reason"`
	TOTPCode string `json:"totp_code"`
	Password string `json:"password"`
}

func (f *EnterSupportForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reason, rule.Required, rule.Min(4), rule.Max(300)),
	)
}

func EnterSupport(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil || !strings.EqualFold(user.Role, "superadmin") {
		return web.Abort(http.StatusForbidden)
	}
	tenantID, err := r.PathInt("tenant")
	if err != nil || tenantID <= 0 {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[EnterSupportForm]()
	if err != nil {
		return web.Fail(err)
	}

	// Re-confirm partner identity: TOTP if MFA is enabled, otherwise current password.
	mfaVerified := false
	if user.HasTOTP() {
		if strings.TrimSpace(form.TOTPCode) == "" {
			return web.Invalid("totp_code", "Ingresa tu código 2FA de 6 dígitos para confirmar tu identidad.")
		}
		secret, cerr := crypt.DecryptString(r, *user.TOTPSecret)
		if cerr != nil || !security.VerifyTOTP(secret, strings.TrimSpace(form.TOTPCode), time.Now().UTC()) {
			return web.Invalid("totp_code", "El código 2FA no es válido.")
		}
		mfaVerified = true
	} else {
		if strings.TrimSpace(form.Password) == "" || !hash.Check(form.Password, user.Password) {
			return web.Invalid("password", "Confirma tu contraseña actual para entrar en modo soporte.")
		}
	}

	sess, err := support.StartSession(r, tenantID, user.ID, form.Reason, mfaVerified, r.IP(), r.Header.Get("User-Agent"))
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/admin")
	}

	r.Session().Put(support.SessionKey, sess.ID)

	// Notify tenant owner/admin by email (best-effort, non-blocking).
	if tenant, terr := model.Find[models.Tenant](r, tenantID); terr == nil && tenant.Email != nil && strings.TrimSpace(*tenant.Email) != "" {
		modeLabel := "Solo lectura"
		if sess.Mode == support.ModeWrite {
			modeLabel = "Lectura y corrección (escritura controlada)"
		}
		baseURL := strings.TrimRight(config.From(r).App.URL, "/")
		mailable := mails.SupportSessionStarted{
			ClinicName:   tenant.Name,
			SupportAgent: user.Name + " (" + user.Email + ")",
			ModeLabel:    modeLabel,
			Reason:       sess.Reason,
			ExpiresAt:    sess.ExpiresAt.Format("2006-01-02 15:04 UTC"),
			SecurityURL:  baseURL + "/seguridad",
		}
		targetEmail := strings.TrimSpace(*tenant.Email)
		smtpCfg := mails.LoadSMTPConfig(r)
		if smtpCfg.Source == "database" && smtpCfg.IsActive && smtpCfg.Host != "" {
			if rendered, rerr := mail.Render(r, mailable); rerr == nil {
				rendered.To = []mail.Address{mail.Addr(targetEmail)}
				_ = (mails.DynamicSMTPTransport{}).Send(r, rendered)
			}
		} else {
			_ = mail.To(mail.Addr(targetEmail)).Queue(r, mailable)
		}
	}

	_ = security.RecordAudit(r, "support.session_started", "public.support_sessions", sess.ID, map[string]any{
		"target_tenant_id": tenantID,
		"mode":             sess.Mode,
		"reason":           sess.Reason,
		"mfa_verified":     mfaVerified,
	})

	inertia.Flash(r, "toast", fmt.Sprintf("Entraste en modo soporte en %s.", sess.TenantName))
	return web.Redirect("/dashboard")
}

func ExitSupport(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user != nil {
		if rawSID := r.Session().Get(support.SessionKey); rawSID != nil {
			var sid int64
			switch v := rawSID.(type) {
			case int64:
				sid = v
			case int:
				sid = int64(v)
			case float64:
				sid = int64(v)
			case string:
				sid, _ = strconv.ParseInt(v, 10, 64)
			}
			if sid > 0 {
				_ = support.EndSession(r, sid, user.ID, "manual")
			}
		}
	}
	r.Session().Forget(support.SessionKey)
	inertia.Flash(r, "toast", "Saliste del modo soporte.")
	return web.Redirect("/admin")
}

type UnlockPatientForm struct {
	PacienteID security.FlexInt `json:"paciente_id"`
	Reason     string           `json:"reason"`
}

func (f *UnlockPatientForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reason, rule.Required, rule.Min(8), rule.Max(400)),
	)
}

func UnlockPatientChart(r *web.Request) *web.Response {
	active, ok := support.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(http.StatusForbidden)
	}

	form, err := r.Validate[UnlockPatientForm]()
	if err != nil {
		return web.Fail(err)
	}
	pacienteID := int64(form.PacienteID)
	if pacienteID <= 0 {
		return web.Invalid("paciente_id", "Paciente inválido.")
	}

	if err := support.RecordPatientAccess(r, active.SessionID, active.TenantID, user.ID, pacienteID, form.Reason, r.IP()); err != nil {
		return web.Invalid("reason", err.Error())
	}

	_ = security.RecordAudit(r, "support.patient_chart_opened", "salud.pacientes", pacienteID, map[string]any{
		"reason":             strings.TrimSpace(form.Reason),
		"support_session_id": active.SessionID,
		"nom_compliance":     "NOM-004/NOM-024",
	})

	return web.Redirect(fmt.Sprintf("/expediente/pacientes/%d", pacienteID)).With("status", "Acceso al expediente registrado en bitácora NOM-004/NOM-024.")
}
