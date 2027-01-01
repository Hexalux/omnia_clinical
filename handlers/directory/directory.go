package directory

import (
	"fmt"
	"io"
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

func PublicPhoto(r *web.Request) *web.Response {
	filename := r.PathValue("filename")
	fullPath, mime, err := actions.ResolveDirectoryPhotoPath(filename)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	resp := web.File(fullPath)
	resp.Header.Set("Content-Type", mime)
	resp.Header.Set("X-Content-Type-Options", "nosniff")
	resp.Header.Set("Cache-Control", "public, max-age=604800")
	return resp
}

func safeDirectoryRedirect(raw string) string {
	if strings.TrimSpace(raw) == "/profile" {
		return "/profile"
	}
	return "/administracion"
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

	r.Body = http.MaxBytesReader(nil, r.Body, 3*1024*1024)
	_ = r.ParseMultipartForm(4 << 20)
	redirectTarget := safeDirectoryRedirect(r.FormValue("redirect_to"))

	photoURL := ""
	if file, _, ferr := r.FormFile("photo"); ferr == nil && file != nil {
		defer file.Close()
		data, rerr := io.ReadAll(io.LimitReader(file, (2*1024*1024)+1))
		if rerr != nil {
			inertia.Flash(r, "toast", "No se pudo leer la fotografía seleccionada.")
			return web.Redirect(redirectTarget)
		}
		savedURL, serr := actions.SaveDirectoryPhoto(tenant.ID, user.ID, data)
		if serr != nil {
			inertia.Flash(r, "toast", serr.Error())
			return web.Redirect(redirectTarget)
		}
		photoURL = savedURL
	}

	displayName := strings.TrimSpace(r.FormValue("display_name"))
	if displayName == "" {
		displayName = strings.TrimSpace(user.Name)
	}
	specialty := strings.TrimSpace(r.FormValue("specialty"))
	if specialty == "" && user.Specialty != nil {
		specialty = strings.TrimSpace(*user.Specialty)
	}
	subspecialty := strings.TrimSpace(r.FormValue("subspecialty"))
	if subspecialty == "" && user.Subspecialty != nil {
		subspecialty = strings.TrimSpace(*user.Subspecialty)
	}
	cedula := strings.TrimSpace(r.FormValue("cedula"))
	if cedula == "" && user.CedulaProfesional != nil {
		cedula = strings.TrimSpace(*user.CedulaProfesional)
	}
	if photoURL == "" && user.PhotoURL != nil {
		photoURL = strings.TrimSpace(*user.PhotoURL)
	}

	accept := r.FormValue("accept_legal_consent") == "true" || r.FormValue("accept_legal_consent") == "1" || r.FormValue("accept_legal_consent") == "on"
	rec, err := actions.PublishDoctorDirectoryProfile(r, actions.PublishDirectoryInput{
		TenantID:           tenant.ID,
		UserID:             user.ID,
		DisplayName:        displayName,
		Specialty:          specialty,
		Subspecialty:       subspecialty,
		Cedula:             cedula,
		City:               r.FormValue("city"),
		Address:            r.FormValue("address"),
		ConsultationPrice:  r.FormValue("consultation_price"),
		Bio:                r.FormValue("bio"),
		PhotoURL:           photoURL,
		AcceptLegalConsent: accept,
		IPAddress:          r.IP(),
	})
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect(redirectTarget)
	}

	inertia.Flash(r, "toast", "Perfil publicado en el Directorio Médico con código "+rec.PublicCode+".")
	return web.Redirect(redirectTarget)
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
	redirectTarget := safeDirectoryRedirect(r.FormValue("redirect_to"))

	if err := actions.RevokeDoctorDirectoryConsent(r, tenant.ID, user.ID); err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect(redirectTarget)
	}

	inertia.Flash(r, "toast", "Consentimiento revocado: tu perfil fue retirado del Directorio Médico de inmediato.")
	return web.Redirect(redirectTarget)
}
