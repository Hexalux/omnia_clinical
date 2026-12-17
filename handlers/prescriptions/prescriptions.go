package prescriptions

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/integrations"
	"app/legacy"
	"app/models"
	"app/tenancy"
)

func VerifyPublic(r *web.Request) *web.Response {
	folio := r.PathValue("folio")
	code := r.URL.Query().Get("v")
	verification := actions.VerifyPublicPrescription(r, folio, code)

	return inertia.Render("Public/VerifyPrescription", inertia.Props{
		"verification": verification,
	})
}

func Store(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	pacienteID, err := r.PathInt("paciente")
	if err != nil || pacienteID <= 0 {
		return web.Abort(http.StatusNotFound)
	}

	patient, err := legacy.GetPatientDetail(r, tenant.ID, pacienteID)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	patientName := strings.TrimSpace(patient.Nombres)
	if patient.Apellidos != nil && *patient.Apellidos != "" {
		patientName += " " + *patient.Apellidos
	}
	patientPhone := strings.TrimSpace(r.FormValue("patient_phone"))
	if patientPhone == "" && patient.Telefono != nil {
		patientPhone = strings.TrimSpace(*patient.Telefono)
	}

	// Support single quick item or newline-separated medications
	medRaw := strings.TrimSpace(r.FormValue("medicamentos"))
	items := make([]actions.PrescriptionItem, 0)
	for _, line := range strings.Split(medRaw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		items = append(items, actions.PrescriptionItem{
			Nombre:             line,
			Dosis:              strings.TrimSpace(r.FormValue("dosis")),
			Frecuencia:         strings.TrimSpace(r.FormValue("frecuencia")),
			Duracion:           strings.TrimSpace(r.FormValue("duracion")),
			Via:                strings.TrimSpace(r.FormValue("via")),
			FraccionControlada: strings.TrimSpace(r.FormValue("fraccion_controlada")),
		})
	}

	validDays, _ := strconv.Atoi(strings.TrimSpace(r.FormValue("valid_days")))
	rec, err := actions.CreateElectronicPrescription(r, actions.CreatePrescriptionInput{
		TenantID:              tenant.ID,
		PacienteID:            pacienteID,
		DoctorUserID:          user.ID,
		ClinicName:            tenant.Name,
		PatientName:           patientName,
		PatientPhone:          patientPhone,
		DoctorName:            user.Name,
		DoctorCedula:          strings.TrimSpace(r.FormValue("doctor_cedula")),
		DoctorInstitution:     strings.TrimSpace(r.FormValue("doctor_institution")),
		DiagnosticoCIE10:      strings.TrimSpace(r.FormValue("diagnostico_cie10")),
		Items:                 items,
		IndicacionesGenerales: strings.TrimSpace(r.FormValue("indicaciones_generales")),
		ValidDays:             validDays,
	})
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect(fmt.Sprintf("/expediente/pacientes/%d", pacienteID))
	}

	msg := "Receta electrónica emitida con folio " + rec.Folio + " y código QR verificable."
	if r.FormValue("send_whatsapp") == "true" || r.FormValue("send_whatsapp") == "1" {
		if _, werr := actions.SendPrescriptionByWhatsApp(r, integrations.NewWhatsAppClientFromEnv(), tenant.ID, rec.Folio, patientPhone); werr != nil {
			msg += " (Envío WhatsApp pendiente: " + werr.Error() + ")"
		} else {
			msg += " Enviada por WhatsApp al paciente."
		}
	}

	inertia.Flash(r, "toast", msg)
	return web.Redirect(fmt.Sprintf("/expediente/pacientes/%d", pacienteID))
}

func Print(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	folio := r.PathValue("folio")
	rec, err := actions.FindPrescriptionForTenant(r, tenant.ID, folio)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	out, mimeType, err := actions.RenderPrescriptionPDF(r, rec)
	if err != nil {
		return web.Fail(err)
	}

	if strings.Contains(mimeType, "html") {
		return web.HTML(string(out))
	}
	resp := web.Attachment(rec.Folio+".pdf", strings.NewReader(string(out)))
	resp.Header.Set("Content-Type", "application/pdf")
	resp.Header.Set("Content-Disposition", fmt.Sprintf("inline; filename=%q", rec.Folio+".pdf"))
	return resp
}

func SendWhatsApp(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	folio := r.PathValue("folio")
	pacienteID, _ := strconv.ParseInt(strings.TrimSpace(r.FormValue("paciente_id")), 10, 64)
	phone := strings.TrimSpace(r.FormValue("phone"))

	if _, err := actions.SendPrescriptionByWhatsApp(r, integrations.NewWhatsAppClientFromEnv(), tenant.ID, folio, phone); err != nil {
		inertia.Flash(r, "toast", "No se pudo enviar por WhatsApp: "+err.Error())
	} else {
		inertia.Flash(r, "toast", "Receta "+folio+" enviada por WhatsApp al paciente.")
	}

	if pacienteID > 0 {
		return web.Redirect(fmt.Sprintf("/expediente/pacientes/%d", pacienteID))
	}
	return web.Redirect("/expediente")
}
