package clinicalattachments

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/security"
	"app/support"
	"app/tenancy"
)

func Store(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	pacienteID, err := r.PathInt("paciente")
	if err != nil || pacienteID <= 0 {
		return web.Abort(http.StatusNotFound)
	}

	r.Body = http.MaxBytesReader(nil, r.Body, actions.MaxClinicalAttachmentBytes+(2<<20))
	if err := r.ParseMultipartForm(actions.MaxClinicalAttachmentBytes + (1 << 20)); err != nil {
		inertia.Flash(r, "toast", "No se pudo leer el archivo enviado (máximo 15 MB).")
		return web.Redirect(fmt.Sprintf("/expediente/pacientes/%d", pacienteID))
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		inertia.Flash(r, "toast", "Selecciona una imagen (JPG/PNG/WEBP) o documento PDF.")
		return web.Redirect(fmt.Sprintf("/expediente/pacientes/%d", pacienteID))
	}
	defer file.Close()

	content, err := io.ReadAll(io.LimitReader(file, actions.MaxClinicalAttachmentBytes+1))
	if err != nil {
		return web.Fail(err)
	}

	var labOrderID, consentID *int64
	if raw := strings.TrimSpace(r.FormValue("lab_order_id")); raw != "" {
		if id, perr := strconv.ParseInt(raw, 10, 64); perr == nil && id > 0 {
			labOrderID = &id
		}
	}
	if raw := strings.TrimSpace(r.FormValue("consentimiento_id")); raw != "" {
		if id, perr := strconv.ParseInt(raw, 10, 64); perr == nil && id > 0 {
			consentID = &id
		}
	}

	var uid *int64
	if user != nil {
		id := user.ID
		uid = &id
	}

	rec, err := actions.SaveClinicalAttachment(r, actions.SaveAttachmentInput{
		TenantID:         tenant.ID,
		PacienteID:       pacienteID,
		LabOrderID:       labOrderID,
		ConsentimientoID: consentID,
		Category:         r.FormValue("category"),
		Title:            r.FormValue("title"),
		OriginalFilename: header.Filename,
		Content:          content,
		Notes:            r.FormValue("notes"),
		UploadedByUserID: uid,
	})
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect(fmt.Sprintf("/expediente/pacientes/%d", pacienteID))
	}

	inertia.Flash(r, "toast", "Archivo clínico guardado ("+rec.Title+") con hash de integridad SHA-256.")
	return web.Redirect(fmt.Sprintf("/expediente/pacientes/%d", pacienteID))
}

func StoreLabOrderAttachment(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	ordenID, err := r.PathInt("orden")
	if err != nil || ordenID <= 0 {
		return web.Abort(http.StatusNotFound)
	}

	type orderRow struct {
		PacienteID int64 `db:"paciente_id"`
	}
	ord, err := db.SelectOne[orderRow](r,
		`select paciente_id from salud.lab_ordenes where tenant_id = ? and id = ? limit 1`,
		tenant.ID, ordenID,
	)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	r.Body = http.MaxBytesReader(nil, r.Body, actions.MaxClinicalAttachmentBytes+(2<<20))
	if err := r.ParseMultipartForm(actions.MaxClinicalAttachmentBytes + (1 << 20)); err != nil {
		inertia.Flash(r, "toast", "No se pudo leer el archivo de resultado (máximo 15 MB).")
		return web.Redirect("/laboratorio")
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		inertia.Flash(r, "toast", "Selecciona un PDF o imagen de resultado.")
		return web.Redirect("/laboratorio")
	}
	defer file.Close()

	content, err := io.ReadAll(io.LimitReader(file, actions.MaxClinicalAttachmentBytes+1))
	if err != nil {
		return web.Fail(err)
	}

	cat := strings.TrimSpace(r.FormValue("category"))
	if cat == "" {
		cat = "lab_own"
	}
	var uid *int64
	if user != nil {
		id := user.ID
		uid = &id
	}
	oid := ordenID
	if _, err := actions.SaveClinicalAttachment(r, actions.SaveAttachmentInput{
		TenantID:         tenant.ID,
		PacienteID:       ord.PacienteID,
		LabOrderID:       &oid,
		Category:         cat,
		Title:            r.FormValue("title"),
		OriginalFilename: header.Filename,
		Content:          content,
		Notes:            r.FormValue("notes"),
		UploadedByUserID: uid,
	}); err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect("/laboratorio")
	}

	inertia.Flash(r, "toast", "Resultado adjuntado correctamente a la orden de laboratorio.")
	return web.Redirect("/laboratorio")
}

func Show(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	id, err := r.PathInt("adjunto")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}

	att, err := actions.FindAttachmentForTenant(r, tenant.ID, id)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if active, inSupport := support.FromContext(r); inSupport {
		if !support.HasPatientAccess(r, active.SessionID, att.PacienteID) {
			return web.Abort(http.StatusForbidden)
		}
	}

	if _, err := os.Stat(att.StoragePath); err != nil {
		return web.Abort(http.StatusNotFound)
	}

	_ = security.RecordAudit(r, "expediente.attachment_viewed", "public.clinical_attachments", att.ID, map[string]any{
		"paciente_id": att.PacienteID,
		"category":    att.Category,
	})

	resp := web.File(att.StoragePath)
	resp.Header.Set("Content-Type", att.MimeType)
	resp.Header.Set("X-Content-Type-Options", "nosniff")
	resp.Header.Set("Content-Disposition", fmt.Sprintf("inline; filename=%q", att.OriginalFilename))
	return resp
}

func UpdateEmergencyContact(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	pacienteID, err := r.PathInt("paciente")
	if err != nil || pacienteID <= 0 {
		return web.Abort(http.StatusNotFound)
	}

	if err := actions.UpdateEmergencyContact(r, tenant.ID, pacienteID, actions.EmergencyContact{
		Nombre:     r.FormValue("contacto_emergencia_nombre"),
		Telefono:   r.FormValue("contacto_emergencia_telefono"),
		Parentesco: r.FormValue("contacto_emergencia_parentesco"),
	}); err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect(fmt.Sprintf("/expediente/pacientes/%d", pacienteID))
	}

	inertia.Flash(r, "toast", "Contacto de emergencia actualizado.")
	return web.Redirect(fmt.Sprintf("/expediente/pacientes/%d", pacienteID))
}

func StoreMedication(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	pacienteID, err := r.PathInt("paciente")
	if err != nil || pacienteID <= 0 {
		return web.Abort(http.StatusNotFound)
	}

	var uid *int64
	if user != nil {
		id := user.ID
		uid = &id
	}
	if _, err := actions.CreatePatientMedication(
		r, tenant.ID, pacienteID, uid,
		r.FormValue("nombre"),
		r.FormValue("dosis"),
		r.FormValue("frecuencia"),
		r.FormValue("via"),
		r.FormValue("indicado_por"),
		r.FormValue("notas"),
	); err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Invalid("signature_data_url", err.Error())
	}

	inertia.Flash(r, "toast", "Medicamento activo registrado en el expediente.")
	return web.Redirect(fmt.Sprintf("/expediente/pacientes/%d", pacienteID))
}

func ToggleMedication(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	medID, err := r.PathInt("med")
	if err != nil || medID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	pacienteID, _ := strconv.ParseInt(strings.TrimSpace(r.FormValue("paciente_id")), 10, 64)
	active := r.FormValue("activo") == "true" || r.FormValue("activo") == "1"
	_ = actions.TogglePatientMedication(r, tenant.ID, medID, active)

	if pacienteID > 0 {
		return web.Redirect(fmt.Sprintf("/expediente/pacientes/%d", pacienteID))
	}
	return web.Redirect("/expediente")
}

func SignConsentHandwritten(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	pacienteID, err := r.PathInt("paciente")
	if err != nil || pacienteID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	consentID, err := r.PathInt("consent")
	if err != nil || consentID <= 0 {
		return web.Abort(http.StatusNotFound)
	}

	if _, err := actions.SaveConsentHandwrittenSignature(
		r, tenant.ID, consentID, pacienteID,
		r.FormValue("signer_name"),
		r.FormValue("signature_data_url"),
		r.IP(),
		"",
	); err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Invalid("signature_data_url", err.Error())
	}

	inertia.Flash(r, "toast", "Firma autógrafa digitalizada guardada y sellada con SHA-256.")
	return web.Redirect(fmt.Sprintf("/expediente/pacientes/%d", pacienteID))
}
