package informedconsents

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/legacy"
	"app/models"
	"app/security"
	"app/support"
	"app/tenancy"
)

// flexInt64 unmarshals integer IDs from JSON numbers, JSON numeric strings, or form text.
type flexInt64 int64

func (f *flexInt64) UnmarshalJSON(b []byte) error {
	raw := strings.TrimSpace(string(b))
	if raw == "" || raw == "null" || raw == `""` {
		*f = 0
		return nil
	}
	if strings.HasPrefix(raw, `"`) {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		return f.UnmarshalText([]byte(s))
	}
	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return err
	}
	*f = flexInt64(v)
	return nil
}

func (f *flexInt64) UnmarshalText(text []byte) error {
	s := strings.TrimSpace(string(text))
	if s == "" {
		*f = 0
		return nil
	}
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return err
	}
	*f = flexInt64(v)
	return nil
}

type createConsentRequest struct {
	PacienteID                   flexInt64 `json:"paciente_id"`
	TemplateKey                  string    `json:"template_key"`
	CLUES                        string    `json:"clues"`
	LugarEmision                 string    `json:"lugar_emision"`
	MedicoNombre                 string    `json:"medico_nombre"`
	MedicoCedula                 string    `json:"medico_cedula"`
	ActoAutorizado               string    `json:"acto_autorizado"`
	RiesgosEsperados             string    `json:"riesgos_esperados"`
	BeneficiosEsperados          string    `json:"beneficios_esperados"`
	Alternativas                 string    `json:"alternativas"`
	ClausulaContingencias        string    `json:"clausula_contingencias"`
	NotasAdicionales             string    `json:"notas_adicionales"`
	RepresentanteLegalNombre     string    `json:"representante_legal_nombre"`
	RepresentanteLegalParentesco string    `json:"representante_legal_parentesco"`
	Testigo1Nombre               string    `json:"testigo_1_nombre"`
	Testigo2Nombre               string    `json:"testigo_2_nombre"`
	SignedByName                 string    `json:"signed_by_name"`
	SignatureDataURL             string    `json:"signature_data_url"`
}

type signConsentRequest struct {
	SignerName       string    `json:"signer_name"`
	SignatureDataURL string    `json:"signature_data_url"`
	FilterPacienteID flexInt64 `json:"filter_paciente_id"`
}

type completeConsentRequest struct {
	FilterPacienteID  flexInt64 `json:"filter_paciente_id"`
	FirmasConfirmadas flexBool  `json:"firmas_confirmadas"`
}

// flexBool reads a checkbox from JSON (true/false, "1", "on", "true") or form text.
type flexBool bool

func (f *flexBool) UnmarshalJSON(b []byte) error {
	raw := strings.TrimSpace(string(b))
	if strings.HasPrefix(raw, `"`) {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		return f.UnmarshalText([]byte(s))
	}
	return f.UnmarshalText([]byte(raw))
}

func (f *flexBool) UnmarshalText(text []byte) error {
	switch strings.ToLower(strings.TrimSpace(string(text))) {
	case "1", "true", "on", "yes", "si", "sí":
		*f = true
	default:
		*f = false
	}
	return nil
}

type revokeConsentRequest struct {
	RevocadoPorNombre string    `json:"revocado_por_nombre"`
	RevocacionMotivo  string    `json:"revocacion_motivo"`
	FilterPacienteID  flexInt64 `json:"filter_paciente_id"`
}

func consentRedirectURL(filterPacienteID int64) string {
	if filterPacienteID > 0 {
		return fmt.Sprintf("/consentimientos?paciente_id=%d", filterPacienteID)
	}
	return "/consentimientos"
}

func Index(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	user := models.CurrentUser(r)

	q := r.URL.Query()
	selectedPacienteID, _ := strconv.ParseInt(strings.TrimSpace(q.Get("paciente_id")), 10, 64)
	filterTemplate := strings.TrimSpace(q.Get("template_key"))
	searchQuery := strings.TrimSpace(q.Get("q"))
	patientSearch := strings.TrimSpace(q.Get("patient_q"))
	page, _ := strconv.Atoi(strings.TrimSpace(q.Get("page")))
	if page <= 0 {
		page = 1
	}
	perPage, _ := strconv.Atoi(strings.TrimSpace(q.Get("per_page")))
	if perPage <= 0 || perPage > 50 {
		perPage = 25
	}

	canSign, canWrite := false, false
	if user != nil {
		if allowed, err := security.HasPermission(r, user, "expediente.sign"); err == nil && allowed {
			canSign = true
		}
		// Same permission the create and revoke routes require.
		if allowed, err := security.HasPermission(r, user, "expediente.write"); err == nil && allowed {
			canWrite = true
		}
	}
	// Support sessions cannot open /imprimir (the tenant middleware blocks it), so the page hides the link.
	_, inSupportSession := support.FromContext(r)
	canPrint := !inSupportSession

	var patients []legacy.PatientSummary
	var consents []actions.InformedConsentRecord
	var totalConsents int64
	var listErr error
	supportRestricted := false

	if active, inSupport := support.FromContext(r); inSupport {
		if selectedPacienteID > 0 && support.HasPatientAccess(r, active.SessionID, selectedPacienteID) {
			if pat, err := legacy.GetPatientDetail(r, tenant.ID, selectedPacienteID); err == nil {
				patients = []legacy.PatientSummary{{
					ID:        pat.ID,
					TenantID:  pat.TenantID,
					Nombres:   pat.Nombres,
					Apellidos: pat.Apellidos,
					Sexo:      pat.Sexo,
					Telefono:  pat.Telefono,
				}}
			}
			consents, totalConsents, listErr = actions.ListTenantInformedConsents(r, tenant.ID, selectedPacienteID, filterTemplate, searchQuery, page, perPage)
		} else {
			supportRestricted = true
			patients = []legacy.PatientSummary{}
			consents = []actions.InformedConsentRecord{}
			totalConsents = 0
		}
	} else {
		patients, _ = legacy.ListPatients(r, tenant.ID, patientSearch, 100)
		if selectedPacienteID > 0 {
			found := false
			for _, p := range patients {
				if p.ID == selectedPacienteID {
					found = true
					break
				}
			}
			if !found {
				if pat, err := legacy.GetPatientDetail(r, tenant.ID, selectedPacienteID); err == nil {
					patients = append([]legacy.PatientSummary{{
						ID:        pat.ID,
						TenantID:  pat.TenantID,
						Nombres:   pat.Nombres,
						Apellidos: pat.Apellidos,
						Sexo:      pat.Sexo,
						Telefono:  pat.Telefono,
					}}, patients...)
				}
			}
		}
		consents, totalConsents, listErr = actions.ListTenantInformedConsents(r, tenant.ID, selectedPacienteID, filterTemplate, searchQuery, page, perPage)
	}

	consentsError := ""
	if listErr != nil {
		slog.ErrorContext(r, "no se pudieron consultar las cartas de consentimiento", "tenant_id", tenant.ID, "error", listErr)
		consents = []actions.InformedConsentRecord{}
		totalConsents = 0
		consentsError = "No se pudieron cargar las cartas de consentimiento. Intenta de nuevo; si sigue fallando, avisa a soporte."
	}

	sucursales, _ := legacy.ListTenantSucursales(r, tenant.ID)

	defaultCLUES := ""
	defaultLugar := ""
	for _, s := range sucursales {
		if s.IsActive {
			if defaultCLUES == "" && s.CLUES != nil && strings.TrimSpace(*s.CLUES) != "" {
				defaultCLUES = strings.TrimSpace(*s.CLUES)
			}
			if defaultLugar == "" && s.Direccion != nil && strings.TrimSpace(*s.Direccion) != "" {
				defaultLugar = strings.TrimSpace(*s.Direccion)
			}
		}
	}

	doctorName := ""
	if user != nil {
		doctorName = user.Name
	}

	patientOptions := consentPatientOptions(r, tenant.ID, patients)

	totalPages := int(math.Ceil(float64(totalConsents) / float64(perPage)))
	if totalPages < 1 {
		totalPages = 1
	}

	return inertia.Render("Clinical/InformedConsents", inertia.Props{
		"templates":            actions.ListInformedConsentTemplates(),
		"patients":             patientOptions,
		"consents":             consents,
		"selected_paciente_id": selectedPacienteID,
		"filter_template":      filterTemplate,
		"search_query":         searchQuery,
		"patient_search":       patientSearch,
		"page":                 page,
		"per_page":             perPage,
		"total_consents":       totalConsents,
		"consents_error":       consentsError,
		"total_pages":          totalPages,
		"can_sign":             canSign,
		"can_write":            canWrite,
		"can_print":            canPrint,
		"support_restricted":   supportRestricted,
		"clinic_name":          tenant.Name,
		"default_clues":        defaultCLUES,
		"default_lugar":        defaultLugar,
		"default_medico":       doctorName,
	})
}

// consentPatientOption is a patient in the consent picker, with the birth date the letter summary shows.
type consentPatientOption struct {
	legacy.PatientSummary
	FechaNacimiento *string `json:"fecha_nacimiento"`
}

func consentPatientOptions(ctx context.Context, tenantID int64, patients []legacy.PatientSummary) []consentPatientOption {
	out := make([]consentPatientOption, 0, len(patients))
	ids := make([]int64, 0, len(patients))
	for _, p := range patients {
		ids = append(ids, p.ID)
	}
	dates, err := legacy.PatientBirthDates(ctx, tenantID, ids)
	if err != nil {
		slog.WarnContext(ctx, "no se pudieron leer las fechas de nacimiento para consentimientos", "tenant_id", tenantID, "error", err)
	}
	for _, p := range patients {
		opt := consentPatientOption{PatientSummary: p}
		if d, ok := dates[p.ID]; ok {
			d := d
			opt.FechaNacimiento = &d
		}
		out = append(out, opt)
	}
	return out
}

func Store(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(http.StatusForbidden)
	}

	form, err := r.Bind[createConsentRequest]()
	if err != nil {
		return web.Invalid("paciente_id", "Solicitud inválida.")
	}

	pacienteID := int64(form.PacienteID)
	if pacienteID <= 0 {
		inertia.Flash(r, "toast", "Selecciona un paciente del expediente.")
		return web.Invalid("paciente_id", "Selecciona un paciente válido.")
	}

	if active, inSupport := support.FromContext(r); inSupport {
		if !support.HasPatientAccess(r, active.SessionID, pacienteID) {
			return web.Abort(http.StatusForbidden)
		}
	}

	if strings.TrimSpace(form.SignatureDataURL) != "" {
		allowed, perr := security.HasPermission(r, user, "expediente.sign")
		if perr != nil || !allowed {
			return web.Abort(http.StatusForbidden)
		}
	}

	pat, err := legacy.GetPatientDetail(r, tenant.ID, pacienteID)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	fullName := strings.TrimSpace(pat.Nombres)
	if pat.Apellidos != nil && strings.TrimSpace(*pat.Apellidos) != "" {
		fullName += " " + strings.TrimSpace(*pat.Apellidos)
	}
	dob := ""
	if pat.FechaNacimiento != nil {
		dob = *pat.FechaNacimiento
	}
	sexo := ""
	if pat.Sexo != nil {
		sexo = *pat.Sexo
	}

	medicoNombre := strings.TrimSpace(form.MedicoNombre)
	if medicoNombre == "" {
		medicoNombre = user.Name
	}

	rec, err := actions.CreateInformedConsent(r, actions.CreateInformedConsentInput{
		TenantID:                     tenant.ID,
		PacienteID:                   pacienteID,
		AuthorUserID:                 user.ID,
		TemplateKey:                  form.TemplateKey,
		ClinicaNombre:                tenant.Name,
		CLUES:                        form.CLUES,
		LugarEmision:                 form.LugarEmision,
		PacienteNombre:               fullName,
		PacienteFechaNacimiento:      dob,
		PacienteSexo:                 sexo,
		MedicoNombre:                 medicoNombre,
		MedicoCedula:                 form.MedicoCedula,
		ActoAutorizado:               form.ActoAutorizado,
		RiesgosEsperados:             form.RiesgosEsperados,
		BeneficiosEsperados:          form.BeneficiosEsperados,
		Alternativas:                 form.Alternativas,
		ClausulaContingencias:        form.ClausulaContingencias,
		NotasAdicionales:             form.NotasAdicionales,
		RepresentanteLegalNombre:     form.RepresentanteLegalNombre,
		RepresentanteLegalParentesco: form.RepresentanteLegalParentesco,
		Testigo1Nombre:               form.Testigo1Nombre,
		Testigo2Nombre:               form.Testigo2Nombre,
		SignedByName:                 form.SignedByName,
		SignatureDataURL:             form.SignatureDataURL,
		SignatureIP:                  r.IP(),
	})
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Invalid("template_key", err.Error())
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Carta de Consentimiento Informado %s creada (%s).", rec.Folio, rec.Estado))
	return web.Redirect(consentRedirectURL(pacienteID))
}

func Print(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	id, err := r.PathInt("id")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}

	rec, err := actions.FindInformedConsentForTenant(r, tenant.ID, id)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if active, inSupport := support.FromContext(r); inSupport {
		if !support.HasPatientAccess(r, active.SessionID, rec.PacienteID) {
			return web.Abort(http.StatusForbidden)
		}
	}

	htmlDoc, err := actions.RenderInformedConsentHTML(rec)
	if err != nil {
		return web.Fail(err)
	}
	return web.HTML(htmlDoc)
}

func Sign(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	id, err := r.PathInt("id")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Bind[signConsentRequest]()
	if err != nil {
		return web.Invalid("signature_data_url", "Solicitud de firma inválida.")
	}

	existing, err := actions.FindInformedConsentForTenant(r, tenant.ID, id)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if active, inSupport := support.FromContext(r); inSupport {
		if !support.HasPatientAccess(r, active.SessionID, existing.PacienteID) {
			return web.Abort(http.StatusForbidden)
		}
	}

	rec, err := actions.SignInformedConsentHandwritten(
		r, tenant.ID, id,
		form.SignerName,
		form.SignatureDataURL,
		r.IP(),
		"",
	)
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Invalid("signature_data_url", err.Error())
	}

	filterPacienteID := int64(form.FilterPacienteID)
	if filterPacienteID <= 0 {
		filterPacienteID, _ = strconv.ParseInt(strings.TrimSpace(r.URL.Query().Get("paciente_id")), 10, 64)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Firma del paciente registrada en carta %s con sello SHA-256 (pendiente firmas físicas de médico y testigos).", rec.Folio))
	return web.Redirect(consentRedirectURL(filterPacienteID))
}

func Complete(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(http.StatusForbidden)
	}
	id, err := r.PathInt("id")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}

	form, bindErr := r.Bind[completeConsentRequest]()
	if bindErr != nil {
		inertia.Flash(r, "toast", "No se pudo leer la confirmación de firmas; intenta de nuevo.")
		return web.Invalid("firmas_confirmadas", "No se pudo leer la confirmación de firmas.")
	}
	if !bool(form.FirmasConfirmadas) {
		msg := "Confirma que el paciente o su representante, el médico y los dos testigos firmaron la carta antes de marcarla como firmada."
		inertia.Flash(r, "toast", msg)
		return web.Invalid("firmas_confirmadas", msg)
	}

	existing, err := actions.FindInformedConsentForTenant(r, tenant.ID, id)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if active, inSupport := support.FromContext(r); inSupport {
		if !support.HasPatientAccess(r, active.SessionID, existing.PacienteID) {
			return web.Abort(http.StatusForbidden)
		}
	}

	rec, err := actions.CompleteInformedConsent(r, tenant.ID, id, user.Name)
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Invalid("estado", err.Error())
	}

	filterPacienteID := int64(form.FilterPacienteID)
	if filterPacienteID <= 0 {
		filterPacienteID, _ = strconv.ParseInt(strings.TrimSpace(r.URL.Query().Get("paciente_id")), 10, 64)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Carta %s marcada como firmada completa (paciente, médico y testigos).", rec.Folio))
	return web.Redirect(consentRedirectURL(filterPacienteID))
}

func Revoke(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	id, err := r.PathInt("id")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Bind[revokeConsentRequest]()
	if err != nil {
		return web.Invalid("revocacion_motivo", "Solicitud de revocación inválida.")
	}

	existing, err := actions.FindInformedConsentForTenant(r, tenant.ID, id)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if active, inSupport := support.FromContext(r); inSupport {
		if !support.HasPatientAccess(r, active.SessionID, existing.PacienteID) {
			return web.Abort(http.StatusForbidden)
		}
	}

	rec, err := actions.RevokeInformedConsent(
		r, tenant.ID, id,
		form.RevocadoPorNombre,
		form.RevocacionMotivo,
	)
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Invalid("revocacion_motivo", err.Error())
	}

	filterPacienteID := int64(form.FilterPacienteID)
	if filterPacienteID <= 0 {
		filterPacienteID, _ = strconv.ParseInt(strings.TrimSpace(r.URL.Query().Get("paciente_id")), 10, 64)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Revocación por escrito registrada en la carta %s.", rec.Folio))
	return web.Redirect(consentRedirectURL(filterPacienteID))
}
