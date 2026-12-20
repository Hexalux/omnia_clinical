package vaccinations

import (
	"net/http"

	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/security"
	"app/tenancy"
)

type storeVaccinationRequest struct {
	VaccineCode    string `json:"vaccine_code"`
	VaccineName    string `json:"vaccine_name"`
	DoseLabel      string `json:"dose_label"`
	RecommendedAge string `json:"recommended_age"`
	AppliedAt      string `json:"applied_at"`
	LotNumber      string `json:"lot_number"`
	ExpiresOn      string `json:"expires_on"`
	Site           string `json:"site"`
	Route          string `json:"route"`
	NextDoseAt     string `json:"next_dose_at"`
	Status         string `json:"status"`
	ESAVINotes     string `json:"esavi_notes"`
	Notes          string `json:"notes"`
}

func Index(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	pacienteID, err := r.PathInt("paciente")
	if err != nil || pacienteID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	items, err := actions.ListPatientVaccinations(r, tenant.ID, pacienteID)
	if err != nil {
		return web.JSON(map[string]any{"error": err.Error()}).WithStatus(http.StatusInternalServerError)
	}
	return web.JSON(map[string]any{
		"vaccinations": items,
		"schedule":     actions.NationalVaccineSchedule,
	})
}

func Store(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	pacienteID, err := r.PathInt("paciente")
	if err != nil || pacienteID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[storeVaccinationRequest]()
	if err != nil {
		return web.JSON(map[string]any{"error": "Datos de vacunación inválidos."}).WithStatus(http.StatusUnprocessableEntity)
	}
	var actorID int64
	if u := models.CurrentUser(r); u != nil {
		actorID = u.ID
	}
	item, err := actions.RecordPatientVaccination(r, actions.RecordVaccinationInput{
		TenantID:             tenant.ID,
		PacienteID:           pacienteID,
		VaccineCode:          form.VaccineCode,
		VaccineName:          form.VaccineName,
		DoseLabel:            form.DoseLabel,
		RecommendedAge:       form.RecommendedAge,
		AppliedAt:            form.AppliedAt,
		LotNumber:            form.LotNumber,
		ExpiresOn:            form.ExpiresOn,
		Site:                 form.Site,
		Route:                form.Route,
		NextDoseAt:           form.NextDoseAt,
		Status:               form.Status,
		ESAVINotes:           form.ESAVINotes,
		AdministeredByUserID: actorID,
		Notes:                form.Notes,
	})
	if err != nil {
		return web.JSON(map[string]any{"error": err.Error()}).WithStatus(http.StatusUnprocessableEntity)
	}
	_ = security.RecordAudit(r, "vaccination.recorded", "public.patient_vaccinations", item.ID, map[string]any{
		"tenant_id":    tenant.ID,
		"paciente_id":  pacienteID,
		"vaccine_code": item.VaccineCode,
		"dose_label":   item.DoseLabel,
	})
	return web.JSON(map[string]any{"ok": true, "vaccination": item}).WithStatus(http.StatusCreated)
}

func Destroy(r *web.Request) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return web.Abort(http.StatusForbidden)
	}
	pacienteID, err := r.PathInt("paciente")
	if err != nil || pacienteID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	id, err := r.PathInt("id")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	if err := actions.DeletePatientVaccination(r, tenant.ID, pacienteID, id); err != nil {
		return web.JSON(map[string]any{"error": err.Error()}).WithStatus(http.StatusInternalServerError)
	}
	_ = security.RecordAudit(r, "vaccination.deleted", "public.patient_vaccinations", id, map[string]any{
		"tenant_id":   tenant.ID,
		"paciente_id": pacienteID,
	})
	return web.JSON(map[string]any{"ok": true})
}
