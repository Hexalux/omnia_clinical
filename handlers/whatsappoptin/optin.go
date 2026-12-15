package whatsappoptin

import (
	"net/http"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/security"
	"app/tenancy"
)

func canManageOptIn(r *web.Request) bool {
	u := models.CurrentUser(r)
	if u == nil {
		return false
	}
	role := strings.ToLower(strings.TrimSpace(u.Role))
	if role == "superadmin" || role == "super_admin" || role == "tenant_admin" {
		return true
	}
	if ok, _ := security.HasPermission(r, u, "seguridad.manage"); ok {
		return true
	}
	ok, _ := security.HasPermission(r, u, "agenda.write")
	return ok
}

func Store(r *web.Request) *web.Response {
	if !canManageOptIn(r) {
		return web.Abort(http.StatusForbidden)
	}
	u := models.CurrentUser(r)
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}

	phone := strings.TrimSpace(r.FormValue("phone"))
	patientName := strings.TrimSpace(r.FormValue("patient_name"))
	channel := strings.TrimSpace(r.FormValue("channel"))
	if channel == "" {
		channel = "reception_staff_logged"
	}
	evidence := strings.TrimSpace(r.FormValue("evidence_ref"))
	if evidence == "" {
		evidence = "recepcion:" + u.Email
	}

	uid := u.ID
	rec, err := actions.RecordWhatsAppOptIn(r, actions.RecordWhatsAppOptInInput{
		TenantID:         tenant.ID,
		PatientName:      patientName,
		Phone:            phone,
		Channel:          channel,
		IPAddress:        r.IP(),
		CapturedByUserID: &uid,
		EvidenceRef:      evidence,
	})
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/administracion")
	}

	inertia.Flash(r, "toast", "Opt-in de WhatsApp registrado para "+rec.PhoneE164+" ("+rec.Channel+").")
	return web.Redirect("/administracion")
}

func Destroy(r *web.Request) *web.Response {
	if !canManageOptIn(r) {
		return web.Abort(http.StatusForbidden)
	}
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}

	phone := strings.TrimSpace(r.FormValue("phone"))
	reason := strings.TrimSpace(r.FormValue("reason"))
	if reason == "" {
		reason = "revocado_en_recepcion"
	}
	if err := actions.RevokeWhatsAppOptIn(r, tenant.ID, phone, reason); err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/administracion")
	}

	inertia.Flash(r, "toast", "Consentimiento de WhatsApp revocado para "+phone+".")
	return web.Redirect("/administracion")
}
