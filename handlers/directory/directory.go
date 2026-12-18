package directory

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/tenancy"
)

func PublicIndex(r *web.Request) *web.Response {
	q := r.URL.Query()
	query := strings.TrimSpace(q.Get("q"))
	specialty := strings.TrimSpace(q.Get("specialty"))
	city := strings.TrimSpace(q.Get("city"))

	profiles, _ := actions.ListPublicDirectoryProfiles(r, query, specialty, city)

	head.Merge(r, head.Head{Title: "Directorio Médico | Omnia Clinical", TitleTemplate: "%s"})
	return inertia.Render("Public/DirectoryIndex", inertia.Props{
		"profiles": profiles,
		"filters": map[string]string{
			"q":         query,
			"specialty": specialty,
			"city":      city,
		},
	})
}

func PublicShow(r *web.Request) *web.Response {
	code := r.PathValue("code")
	prof, err := actions.FindPublicDirectoryProfileByCode(r, code)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	head.Merge(r, head.Head{
		Title:         fmt.Sprintf("%s — %s | Directorio Omnia Clinical", prof.DisplayName, prof.Specialty),
		TitleTemplate: "%s",
	})
	return inertia.Render("Public/DirectoryDoctorShow", inertia.Props{
		"profile": prof,
	})
}

func PublicBook(r *web.Request) *web.Response {
	code := r.PathValue("code")
	startsRaw := strings.TrimSpace(r.FormValue("starts_at"))
	clinicLoc, locErr := time.LoadLocation("America/Mexico_City")
	if locErr != nil {
		clinicLoc = time.FixedZone("CST", -6*3600)
	}
	var startsAt time.Time
	if t, err := time.Parse(time.RFC3339, startsRaw); err == nil {
		startsAt = t.UTC()
	} else {
		for _, layout := range []string{"2006-01-02T15:04", "2006-01-02 15:04"} {
			if t, err := time.ParseInLocation(layout, startsRaw, clinicLoc); err == nil {
				startsAt = t.UTC()
				break
			}
		}
	}
	if startsAt.IsZero() {
		inertia.Flash(r, "toast", "Selecciona una fecha y hora válida para tu cita.")
		return web.Redirect("/directorio/" + code)
	}

	optIn := r.FormValue("whatsapp_optin") == "true" || r.FormValue("whatsapp_optin") == "1" || r.FormValue("whatsapp_optin") == "on"
	if _, err := actions.BookPublicDirectoryAppointment(r, actions.BookDirectoryAppointmentInput{
		PublicCode:    code,
		PatientName:   r.FormValue("patient_name"),
		PatientPhone:  r.FormValue("patient_phone"),
		PatientEmail:  r.FormValue("patient_email"),
		StartsAt:      startsAt,
		Reason:        r.FormValue("reason"),
		WhatsAppOptIn: optIn,
		IPAddress:     r.IP(),
	}); err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/directorio/" + code)
	}

	inertia.Flash(r, "toast", "Tu cita fue agendada correctamente. Si autorizaste WhatsApp, recibirás confirmación y recordatorio 24h antes.")
	return web.Redirect("/directorio/" + code)
}

func Publish(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(http.StatusForbidden)
	}
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}

	accept := r.FormValue("accept_legal_consent") == "true" || r.FormValue("accept_legal_consent") == "1" || r.FormValue("accept_legal_consent") == "on"
	rec, err := actions.PublishDoctorDirectoryProfile(r, actions.PublishDirectoryInput{
		TenantID:           tenant.ID,
		UserID:             user.ID,
		DisplayName:        r.FormValue("display_name"),
		Specialty:          r.FormValue("specialty"),
		Cedula:             r.FormValue("cedula"),
		City:               r.FormValue("city"),
		Address:            r.FormValue("address"),
		ConsultationPrice:  r.FormValue("consultation_price"),
		Bio:                r.FormValue("bio"),
		AcceptLegalConsent: accept,
		IPAddress:          r.IP(),
	})
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/administracion")
	}

	inertia.Flash(r, "toast", "Perfil publicado en el Directorio Médico con código "+rec.PublicCode+".")
	return web.Redirect("/administracion")
}

func Revoke(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(http.StatusForbidden)
	}
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}

	if err := actions.RevokeDoctorDirectoryConsent(r, tenant.ID, user.ID); err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/administracion")
	}

	inertia.Flash(r, "toast", "Consentimiento revocado: tu perfil fue retirado del Directorio Médico de inmediato.")
	return web.Redirect("/administracion")
}
