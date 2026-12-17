package expediente

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/clinicalpdf"
	"app/legacy"
	"app/models"
	"app/policies"
	"app/security"
	"app/support"
	"app/tenancy"
)

type AntecedentesInput struct {
	AHF      string `json:"ahf"`
	APP      string `json:"app"`
	APNP     string `json:"apnp"`
	AGO      string `json:"ago"`
	Alergias string `json:"alergias"`
}

func (f *AntecedentesInput) Rules() validation.Rules {
	return validation.For(f)
}

type DemografiaInput struct {
	PrimerApellido            string `json:"primer_apellido"`
	SegundoApellido           string `json:"segundo_apellido"`
	TipoSangre                string `json:"tipo_sangre"`
	EntidadNacimientoClave    string `json:"entidad_nacimiento_clave"`
	EntidadResidenciaClave    string `json:"entidad_residencia_clave"`
	MunicipioResidenciaCvegeo string `json:"municipio_residencia_cvegeo"`
	LocalidadResidenciaCvegeo string `json:"localidad_residencia_cvegeo"`
	CodigoPostal              string `json:"codigo_postal"`
	NacionalidadClave         string `json:"nacionalidad_clave"`
	DerechohabienciaClave     string `json:"derechohabiencia_clave"`
	ReligionClave             string `json:"religion_clave"`
	LenguaIndigenaClave       string `json:"lengua_indigena_clave"`
	FormacionAcademicaClave   string `json:"formacion_academica_clave"`
	HablaLenguaIndigena       bool   `json:"habla_lengua_indigena"`
	SeConsideraIndigena       bool   `json:"se_considera_indigena"`
}

func (f *DemografiaInput) Rules() validation.Rules {
	return validation.For(f)
}

type StoreEncuentroInput struct {
	Tipo string `json:"tipo"`
}

func (f *StoreEncuentroInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Tipo, rule.Required, rule.Max(40)))
}

type StoreConsentimientoInput struct {
	Tipo             string `json:"tipo"`
	Contenido        string `json:"contenido"`
	Firmar           bool   `json:"firmar"`
	SignerName       string `json:"signer_name"`
	SignatureDataURL string `json:"signature_data_url"`
}

func (f *StoreConsentimientoInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Tipo, rule.Required, rule.Max(80)),
		rule.Field(&f.Contenido, rule.Required),
	)
}

type StoreSignosInput struct {
	Peso                   *float64 `json:"peso"`
	Talla                  *float64 `json:"talla"`
	Temperatura            *float64 `json:"temperatura"`
	TensionArterial        string   `json:"tension_arterial"`
	FrecuenciaCardiaca     *int     `json:"frecuencia_cardiaca"`
	FrecuenciaRespiratoria *int     `json:"frecuencia_respiratoria"`
	SpO2                   *int     `json:"spo2"`
}

func (f *StoreSignosInput) Rules() validation.Rules {
	return validation.For(f)
}

type EnrollCertInput struct {
	CertificatePEM string `json:"certificate"`
	PrivateKeyPEM  string `json:"private_key"`
}

func (f *EnrollCertInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.CertificatePEM, rule.Required))
}

type SignAdvancedInput struct {
	CertificadoID int64 `json:"certificado_id"`
}

func (f *SignAdvancedInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.CertificadoID, rule.Required, rule.Min(1)))
}

type LegalReviewInput struct {
	Scope     string `json:"scope"`
	Decision  string `json:"decision"`
	Evidence  string `json:"evidence"`
	ValidDays int    `json:"valid_days"`
}

func (f *LegalReviewInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Scope, rule.Required, rule.Max(120)),
		rule.Field(&f.Evidence, rule.Required),
	)
}

func ShowPatient(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	id, err := r.PathInt("paciente")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}

	patient, err := legacy.GetPatientDetail(r, tenant.ID, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	if active, inSupport := support.FromContext(r); inSupport {
		if !support.HasPatientAccess(r, active.SessionID, id) {
			return inertia.Render("Clinical/SupportPatientGate", inertia.Props{
				"paciente_id": id,
				"masked_name": support.MaskName(patient.Nombres),
			})
		}
	}

	antecedentes, _ := legacy.GetAntecedentes(r, tenant.ID, id)
	encuentros, _ := legacy.ListPatientEncuentros(r, tenant.ID, id, 25)
	notes, _ := legacy.ListPatientNotes(r, tenant.ID, id, 25)
	consentimientos, _ := legacy.ListPatientConsentimientos(r, tenant.ID, id, 25)
	signos, _ := legacy.ListPatientSignosVitales(r, tenant.ID, id, 25)
	emergencyContact := actions.GetEmergencyContact(r, tenant.ID, id)
	medications, _ := actions.ListPatientMedications(r, tenant.ID, id)
	attachments, _ := actions.ListPatientAttachments(r, tenant.ID, id, 50)
	prescriptionsList, _ := actions.ListPatientPrescriptions(r, tenant.ID, id, 25)
	specialtyRecords, _ := actions.ListPatientSpecialtyRecords(r, tenant.ID, id, 30)
	hospSummary := actions.GetPatientHospitalSummary(r, tenant.ID, id)
	dischargeNotes, _ := actions.ListPatientDischargeNotes(r, tenant.ID, id, 20)
	storageQuota := actions.GetTenantStorageQuota(r, tenant.ID)

	return inertia.Render("Clinical/PatientShow", inertia.Props{
		"patient":             patient,
		"antecedentes":        antecedentes,
		"encuentros":          encuentros,
		"notes":               notes,
		"consentimientos":     consentimientos,
		"signos":              signos,
		"emergency_contact":   emergencyContact,
		"medications":         medications,
		"attachments":         attachments,
		"prescriptions":       prescriptionsList,
		"specialty_records":   specialtyRecords,
		"hospital_admissions": hospSummary.Admissions,
		"urgencias_episodes":  hospSummary.Urgencias,
		"discharge_notes":     dischargeNotes,
		"storage_used_bytes":  storageQuota.UsedBytes,
		"storage_quota":       storageQuota,
	})
}

func UpdateAntecedentes(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	id, err := r.PathInt("paciente")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[AntecedentesInput]()
	if err != nil {
		return web.Fail(err)
	}

	rec, err := legacy.UpsertAntecedentes(r, tenant.ID, id, legacy.UpsertAntecedentesInput{
		AHF:      form.AHF,
		APP:      form.APP,
		APNP:     form.APNP,
		AGO:      form.AGO,
		Alergias: form.Alergias,
	})
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	_ = security.RecordAudit(r, "expediente.antecedentes_updated", "salud.antecedentes", rec.ID, map[string]any{"paciente_id": id})
	return web.Redirect(fmt.Sprintf("/expediente/pacientes/%d", id)).With("status", "Antecedentes actualizados.")
}

func UpdateDemografia(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	id, err := r.PathInt("paciente")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[DemografiaInput]()
	if err != nil {
		return web.Fail(err)
	}

	_, err = legacy.UpdatePatientDemografiaNOM024(r, tenant.ID, id, legacy.UpdateDemografiaInput{
		PrimerApellido:            form.PrimerApellido,
		SegundoApellido:           form.SegundoApellido,
		TipoSangre:                form.TipoSangre,
		EntidadNacimientoClave:    form.EntidadNacimientoClave,
		EntidadResidenciaClave:    form.EntidadResidenciaClave,
		MunicipioResidenciaCvegeo: form.MunicipioResidenciaCvegeo,
		LocalidadResidenciaCvegeo: form.LocalidadResidenciaCvegeo,
		CodigoPostal:              form.CodigoPostal,
		NacionalidadClave:         form.NacionalidadClave,
		DerechohabienciaClave:     form.DerechohabienciaClave,
		ReligionClave:             form.ReligionClave,
		LenguaIndigenaClave:       form.LenguaIndigenaClave,
		FormacionAcademicaClave:   form.FormacionAcademicaClave,
		HablaLenguaIndigena:       form.HablaLenguaIndigena,
		SeConsideraIndigena:       form.SeConsideraIndigena,
	})
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	_ = security.RecordAudit(r, "expediente.demografia_updated", "salud.pacientes", id, nil)
	return web.Redirect(fmt.Sprintf("/expediente/pacientes/%d", id)).With("status", "Demografía NOM-024 actualizada.")
}

func StoreEncuentro(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	id, err := r.PathInt("paciente")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[StoreEncuentroInput]()
	if err != nil {
		return web.Fail(err)
	}

	enc, err := legacy.CreateEncuentro(r, tenant.ID, user.ID, id, form.Tipo, nil)
	if err != nil {
		return web.Fail(err)
	}

	_ = security.RecordAudit(r, "expediente.encuentro_created", "salud.encuentros_clinicos", enc.ID, map[string]any{"paciente_id": id})
	return web.Redirect(fmt.Sprintf("/expediente/pacientes/%d", id)).With("status", "Encuentro clínico registrado.")
}

func AtenderCita(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	citaID, err := r.PathInt("cita")
	if err != nil || citaID <= 0 {
		return web.Abort(http.StatusNotFound)
	}

	enc, err := legacy.AtenderAgendaCita(r, tenant.ID, citaID, user.ID)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.RedirectRoute("agenda.index").With("status", err.Error())
	}

	return web.Redirect(fmt.Sprintf("/expediente/pacientes/%d", enc.PacienteID)).With("status", "Cita abierta en expediente clínico.")
}

func StoreConsentimiento(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	id, err := r.PathInt("paciente")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[StoreConsentimientoInput]()
	if err != nil {
		return web.Fail(err)
	}

	hasHandwritten := strings.TrimSpace(form.SignatureDataURL) != ""
	if hasHandwritten {
		if _, err := actions.ValidateHandwrittenSignatureDataURL(form.SignatureDataURL); err != nil {
			inertia.Flash(r, "toast", err.Error())
			return web.Invalid("signature_data_url", err.Error())
		}
	}

	// If a handwritten signature is provided, create as draft first so the immutable trigger does not reject the signature write.
	rec, err := legacy.CreateConsentimiento(r, tenant.ID, user.ID, id, form.Tipo, form.Contenido, form.Firmar && !hasHandwritten)
	if err != nil {
		return web.Fail(err)
	}
	if hasHandwritten {
		if _, sigErr := actions.SaveConsentHandwrittenSignature(r, tenant.ID, rec.ID, id, form.SignerName, form.SignatureDataURL, r.IP(), ""); sigErr != nil {
			inertia.Flash(r, "toast", "Consentimiento guardado en borrador, pero falló la firma autógrafa: "+sigErr.Error())
			return web.Invalid("signature_data_url", sigErr.Error())
		}
	}

	_ = security.RecordAudit(r, "expediente.consentimiento_created", "salud.consentimientos", rec.ID, map[string]any{"paciente_id": id})
	return web.Redirect(fmt.Sprintf("/expediente/pacientes/%d", id)).With("status", "Consentimiento informado registrado.")
}

func StoreSignosVitales(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	id, err := r.PathInt("paciente")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[StoreSignosInput]()
	if err != nil {
		return web.Fail(err)
	}

	rec, err := legacy.CreateSignosVitales(r, tenant.ID, user.ID, legacy.CreateSignosVitalesInput{
		PacienteID:             id,
		Peso:                   form.Peso,
		Talla:                  form.Talla,
		Temperatura:            form.Temperatura,
		TensionArterial:        form.TensionArterial,
		FrecuenciaCardiaca:     form.FrecuenciaCardiaca,
		FrecuenciaRespiratoria: form.FrecuenciaRespiratoria,
	})
	if err != nil {
		return web.Fail(err)
	}
	if form.SpO2 != nil || (form.Peso != nil && form.Talla != nil && *form.Talla > 0) {
		var imc *float64
		if form.Peso != nil && form.Talla != nil && *form.Talla > 0 {
			h := *form.Talla
			if h > 3 {
				h = h / 100.0
			}
			val := *form.Peso / (h * h)
			imc = &val
		}
		_, _ = db.Exec(r, `update salud.signos_vitales set spo2 = coalesce(?, spo2), imc = coalesce(?, imc) where id = ?`, form.SpO2, imc, rec.ID)
	}

	_ = security.RecordAudit(r, "expediente.signos_recorded", "salud.signos_vitales", rec.ID, map[string]any{"paciente_id": id})
	return web.Redirect(fmt.Sprintf("/expediente/pacientes/%d", id)).With("status", "Signos vitales registrados.")
}

func SearchCIE10(r *web.Request) *web.Response {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	items, err := legacy.SearchCIE10Catalog(r, q, 25)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"count": len(items),
		"items": items,
	})
}

func PrintNote(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	id, err := r.PathInt("nota")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}

	note, err := legacy.GetClinicalNote(r, tenant.ID, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	pat, _ := legacy.GetPatientDetail(r, tenant.ID, note.PacienteID)
	patientName := strings.TrimSpace(pat.Nombres)
	if pat.Apellidos != nil && *pat.Apellidos != "" {
		patientName += " " + *pat.Apellidos
	}
	if patientName == "" {
		patientName = fmt.Sprintf("Paciente #%d", note.PacienteID)
	}
	firmaHash := ""
	if note.FirmaHash != nil {
		firmaHash = *note.FirmaHash
	}

	htmlDoc, err := clinicalpdf.RenderDocumentHTML(clinicalpdf.ClinicalDocument{
		Tipo:          note.TipoNota,
		ClinicaNombre: tenant.Name,
		Folio:         fmt.Sprintf("NOTA-%d-v%d", note.ID, note.Version),
		Fecha:         note.CreatedAt.Format("2006-01-02 15:04"),
		Paciente:      patientName,
		Medico:        user.Name,
		Contenido:     note.Contenido,
		FirmaHash:     firmaHash,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.HTML(htmlDoc)
}

func PrintPatient(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	id, err := r.PathInt("paciente")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}

	pat, err := legacy.GetPatientDetail(r, tenant.ID, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	notes, _ := legacy.ListPatientNotes(r, tenant.ID, id, 15)
	hospSummary := actions.GetPatientHospitalSummary(r, tenant.ID, id)
	dischargeNotes, _ := actions.ListPatientDischargeNotes(r, tenant.ID, id, 10)
	patientName := strings.TrimSpace(pat.Nombres)
	if pat.Apellidos != nil && *pat.Apellidos != "" {
		patientName += " " + *pat.Apellidos
	}
	var summary []string
	for _, n := range notes {
		summary = append(summary, fmt.Sprintf("[%s v%d · %s] %s", n.TipoNota, n.Version, n.Estado, n.Contenido))
	}
	for _, u := range hospSummary.Urgencias {
		motivo := ""
		if u.Motivo != nil {
			motivo = *u.Motivo
		}
		summary = append(summary, fmt.Sprintf("[Urgencias #%d · %s · %s] %s", u.ID, u.Prioridad, u.Estado, motivo))
	}
	for _, a := range hospSummary.Admissions {
		res := "En estancia"
		if a.ResumenAlta != nil && *a.ResumenAlta != "" {
			res = *a.ResumenAlta
		}
		summary = append(summary, fmt.Sprintf("[Hospitalización #%d · %s] %s", a.ID, a.Estado, res))
	}
	for _, d := range dischargeNotes {
		summary = append(summary, fmt.Sprintf("[Nota de Egreso NOM-004 %s · %s · CIE-10 %s] %s", d.Folio, d.MotivoEgreso, d.DiagnosticoFinalCIE10, d.ResumenEvolucion))
	}

	htmlDoc, err := clinicalpdf.RenderDocumentHTML(clinicalpdf.ClinicalDocument{
		Tipo:          "resumen_clinico",
		ClinicaNombre: tenant.Name,
		Folio:         fmt.Sprintf("EXP-%d", pat.ID),
		Fecha:         time.Now().UTC().Format("2006-01-02 15:04"),
		Paciente:      patientName,
		Medico:        user.Name,
		Contenido:     fmt.Sprintf("Resumen clínico del expediente #%d (%d notas recientes).", pat.ID, len(notes)),
		Indicaciones:  summary,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.HTML(htmlDoc)
}

func FirmaIndex(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	certs, _ := legacy.ListCertificadosSafe(r, tenant.ID, user.ID)
	firmas, _ := legacy.ListFirmasAvanzadas(r, tenant.ID, 25)
	revisiones, _ := legacy.ListRevisionesJuridicas(r, tenant.ID)

	return inertia.Render("Clinical/AdvancedSigning", inertia.Props{
		"certificados": certs,
		"firmas":       firmas,
		"revisiones":   revisiones,
	})
}

func EnrollCertificado(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	form, err := r.Validate[EnrollCertInput]()
	if err != nil {
		return web.Fail(err)
	}

	encKey := ""
	if strings.TrimSpace(form.PrivateKeyPEM) != "" {
		enc, err := security.EncryptVersioned(form.PrivateKeyPEM)
		if err != nil {
			return web.Fail(err)
		}
		encKey = enc
	}

	cert, err := legacy.EnrollCertificado(r, tenant.ID, user.ID, form.CertificatePEM, encKey)
	if err != nil {
		return web.Fail(err)
	}

	_ = security.RecordAudit(r, "expediente.certificado_enrolled", "salud.certificados_profesionales", cert.ID, map[string]any{"fingerprint": cert.Fingerprint})
	return web.RedirectRoute("expediente.firma.index").With("status", "Certificado profesional registrado.")
}

func DisableCertificado(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	certID, err := r.PathInt("certificado")
	if err != nil || certID <= 0 {
		return web.Abort(http.StatusNotFound)
	}

	cert, err := legacy.DisableCertificado(r, tenant.ID, user.ID, certID)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	_ = security.RecordAudit(r, "expediente.certificado_disabled", "salud.certificados_profesionales", cert.ID, nil)
	return web.RedirectRoute("expediente.firma.index").With("status", "Certificado deshabilitado.")
}

func SignNoteAdvanced(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	notaID, err := r.PathInt("nota")
	if err != nil || notaID <= 0 {
		return web.Abort(http.StatusNotFound)
	}

	note, err := legacy.GetClinicalNote(r, tenant.ID, notaID)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.SignClinicalNote(note)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[SignAdvancedInput]()
	if err != nil {
		return web.Fail(err)
	}

	firma, err := legacy.SignNoteAdvanced(r, tenant.ID, user.ID, notaID, form.CertificadoID)
	if err != nil {
		if errors.Is(err, legacy.ErrCertDisabled) {
			return web.JSON(map[string]string{"message": err.Error()}).WithStatus(http.StatusConflict)
		}
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	_, _ = legacy.SignClinicalNote(r, tenant.ID, notaID, user.ID)
	_ = security.RecordAudit(r, "expediente.note_signed_advanced", "salud.firmas_avanzadas", firma.ID, map[string]any{"nota_id": notaID})
	return web.RedirectRoute("expediente.firma.index").With("status", "Firma avanzada registrada (SHA-256/CMS).")
}

func StoreLegalReview(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	form, err := r.Validate[LegalReviewInput]()
	if err != nil {
		return web.Fail(err)
	}

	rev, err := legacy.CreateRevisionJuridica(r, tenant.ID, user.ID, form.Scope, form.Decision, form.Evidence, form.ValidDays)
	if err != nil {
		return web.Fail(err)
	}

	_ = security.RecordAudit(r, "expediente.legal_review_created", "salud.revisiones_juridicas", rev.ID, map[string]any{"scope": rev.Scope})
	return web.RedirectRoute("expediente.firma.index").With("status", "Revisión jurídica registrada.")
}
