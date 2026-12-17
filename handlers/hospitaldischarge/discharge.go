package hospitaldischarge

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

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

func Store(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(http.StatusForbidden)
	}
	pacienteID, err := r.PathInt("paciente")
	if err != nil || pacienteID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	if active, inSupport := support.FromContext(r); inSupport {
		if !support.HasPatientAccess(r, active.SessionID, pacienteID) {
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

	var admID *int64
	if rawAdm, err := strconv.ParseInt(strings.TrimSpace(r.FormValue("admision_id")), 10, 64); err == nil && rawAdm > 0 {
		admID = &rawAdm
	}

	parseDT := func(raw string) time.Time {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			return time.Time{}
		}
		loc, locErr := time.LoadLocation("America/Mexico_City")
		if locErr != nil {
			loc = time.FixedZone("CST", -6*3600)
		}
		if t, err := time.Parse(time.RFC3339, raw); err == nil {
			return t.UTC()
		}
		for _, layout := range []string{"2006-01-02T15:04", "2006-01-02 15:04", "2006-01-02"} {
			if t, err := time.ParseInLocation(layout, raw, loc); err == nil {
				return t.UTC()
			}
		}
		return time.Time{}
	}

	cerrar := r.FormValue("cerrar_admision") == "1" || r.FormValue("cerrar_admision") == "true" || r.FormValue("cerrar_admision") == "on"
	if cerrar {
		// Cerrar la admisión es un alta hospitalaria: exige el mismo permiso que la ruta de alta.
		allowed, permErr := security.HasPermission(r, user, "hospital.discharge")
		if permErr != nil {
			return web.Fail(permErr)
		}
		if !allowed {
			return web.Invalid("cerrar_admision", "No tienes permiso para dar de alta la admisión; guarda la nota sin cerrarla o pide a quien tenga ese permiso que lo haga.")
		}
	}
	rec, err := actions.CreateHospitalDischargeNote(r, actions.CreateHospitalDischargeInput{
		TenantID:                  tenant.ID,
		PacienteID:                pacienteID,
		AdmisionID:                admID,
		AuthorUserID:              user.ID,
		ClinicaNombre:             tenant.Name,
		CLUES:                     r.FormValue("clues"),
		PacienteNombre:            fullName,
		MedicoNombre:              user.Name,
		MedicoCedula:              r.FormValue("medico_cedula"),
		FechaIngreso:              parseDT(r.FormValue("fecha_ingreso")),
		FechaEgreso:               parseDT(r.FormValue("fecha_egreso")),
		MotivoEgreso:              r.FormValue("motivo_egreso"),
		DiagnosticoIngresoCIE10:   r.FormValue("diagnostico_ingreso_cie10"),
		DiagnosticoFinalCIE10:     r.FormValue("diagnostico_final_cie10"),
		ResumenEvolucion:          r.FormValue("resumen_evolucion"),
		ManejoIntrahospitalario:   r.FormValue("manejo_intrahospitalario"),
		ProblemasPendientes:       r.FormValue("problemas_pendientes"),
		PlanEgresoTratamiento:     r.FormValue("plan_egreso_tratamiento"),
		RecomendacionesVigilancia: r.FormValue("recomendaciones_vigilancia"),
		Pronostico:                r.FormValue("pronostico"),
		CerrarAdmision:            cerrar,
	})
	if err != nil && rec.ID > 0 {
		// La nota quedó sellada; solo falló el cierre de la admisión.
		inertia.Flash(r, "toast", err.Error())
		return web.Redirect(fmt.Sprintf("/expediente/pacientes/%d", pacienteID))
	}
	if err != nil {
		inertia.Flash(r, "toast", err.Error())
		return web.Invalid("diagnostico_final_cie10", err.Error())
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Nota de Egreso / Alta NOM-004 %s registrada y sellada.", rec.Folio))
	return web.Redirect(fmt.Sprintf("/expediente/pacientes/%d", pacienteID))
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
	rec, err := actions.FindDischargeNoteForTenant(r, tenant.ID, id)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if active, inSupport := support.FromContext(r); inSupport {
		if !support.HasPatientAccess(r, active.SessionID, rec.PacienteID) {
			return web.Abort(http.StatusForbidden)
		}
	}
	htmlDoc, err := actions.RenderDischargeNoteHTML(rec)
	if err != nil {
		return web.Fail(err)
	}
	return web.HTML(htmlDoc)
}
