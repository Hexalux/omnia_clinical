package whatsappoptin

import (
	"net/http"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/tenancy"
)

func Store(r *web.Request) *web.Response {
	u := models.CurrentUser(r)
	if u == nil {
		return web.Abort(http.StatusForbidden)
	}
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
	u := models.CurrentUser(r)
	if u == nil {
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
