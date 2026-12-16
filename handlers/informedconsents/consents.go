package informedconsents

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/legacy"
	"app/models"
	"app/support"
	"app/tenancy"
)

func Index(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	user := models.CurrentUser(r)

	q := r.URL.Query()
	selectedPacienteID, _ := strconv.ParseInt(strings.TrimSpace(q.Get("paciente_id")), 10, 64)
	filterTemplate := strings.TrimSpace(q.Get("template_key"))

	patients, _ := legacy.ListPatients(r, tenant.ID, "", 100)
	consents, _ := actions.ListTenantInformedConsents(r, tenant.ID, selectedPacienteID, filterTemplate, 50)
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

	return inertia.Render("Clinical/InformedConsents", inertia.Props{
		"templates":            actions.ListInformedConsentTemplates(),
		"patients":             patients,
		"consents":             consents,
		"selected_paciente_id": selectedPacienteID,
		"filter_template":      filterTemplate,
		"clinic_name":          tenant.Name,
		"default_clues":        defaultCLUES,
		"default_lugar":        defaultLugar,
		"default_medico":       doctorName,
	})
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

	pacienteID, err := strconv.ParseInt(strings.TrimSpace(r.FormValue("paciente_id")), 10, 64)
	if err != nil || pacienteID <= 0 {
		inertia.Flash(r, "toast", "Selecciona un paciente del expediente.")
		return web.Invalid("paciente_id", "Selecciona un paciente válido.")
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

	medicoNombre := strings.TrimSpace(r.FormValue("medico_nombre"))
	if medicoNombre == "" {
		medicoNombre = user.Name
	}

	rec, err := actions.CreateInformedConsent(r, actions.CreateInformedConsentInput{
		TenantID:                     tenant.ID,
		PacienteID:                   pacienteID,
		AuthorUserID:                 user.ID,
		TemplateKey:                  r.FormValue("template_key"),
		ClinicaNombre:                tenant.Name,
		CLUES:                        r.FormValue("clues"),
		LugarEmision:                 r.FormValue("lugar_emision"),
		PacienteNombre:               fullName,
		PacienteFechaNacimiento:      dob,
		PacienteSexo:                 sexo,
		MedicoNombre:                 medicoNombre,
		MedicoCedula:                 r.FormValue("medico_cedula"),
		ActoAutorizado:               r.FormValue("acto_autorizado"),
		RiesgosEsperados:             r.FormValue("riesgos_esperados"),
		BeneficiosEsperados:          r.FormValue("beneficios_esperados"),
		Alternativas:                 r.FormValue("alternativas"),
		ClausulaContingencias:        r.FormValue("clausula_contingencias"),
		NotasAdicionales:             r.FormValue("notas_adicionales"),
		RepresentanteLegalNombre:     r.FormValue("representante_legal_nombre"),
		RepresentanteLegalParentesco: r.FormValue("representante_legal_parentesco"),
		Testigo1Nombre:               r.FormValue("testigo_1_nombre"),
		Testigo2Nombre:               r.FormValue("testigo_2_nombre"),
		SignedByName:                 r.FormValue("signed_by_name"),
		SignatureDataURL:             r.FormValue("signature_data_url"),
		SignatureIP:                  r.IP(),
	})
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Invalid("template_key", err.Error())
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Carta de Consentimiento Informado %s creada (%s).", rec.Folio, rec.Estado))
	return web.Redirect(fmt.Sprintf("/consentimientos?paciente_id=%d", pacienteID))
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

	rec, err := actions.SignInformedConsentHandwritten(
		r, tenant.ID, id,
		r.FormValue("signer_name"),
		r.FormValue("signature_data_url"),
		r.IP(),
		"",
	)
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Invalid("signature_data_url", err.Error())
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Carta %s firmada y sellada con SHA-256.", rec.Folio))
	return web.Redirect("/consentimientos")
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

	rec, err := actions.RevokeInformedConsent(
		r, tenant.ID, id,
		r.FormValue("revocado_por_nombre"),
		r.FormValue("revocacion_motivo"),
	)
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Invalid("revocacion_motivo", err.Error())
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Revocación por escrito registrada en la carta %s.", rec.Folio))
	return web.Redirect("/consentimientos")
}
