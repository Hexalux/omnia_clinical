package clinicalops

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/legacy"
	"app/models"
	"app/tenancy"
)

func StoreHospitalBed(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	var in legacy.CreateHospitalBedInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return web.JSON(map[string]string{"error": "payload JSON inválido"}).WithStatus(http.StatusUnprocessableEntity)
	}
	if strings.TrimSpace(in.Area) == "" || strings.TrimSpace(in.Codigo) == "" {
		return web.JSON(map[string]string{"error": "area y codigo son obligatorios"}).WithStatus(http.StatusUnprocessableEntity)
	}
	capInfo := legacy.GetTenantCapacity(r, tenant.ID)
	if capInfo.CamasHospLimit >= 0 && capInfo.CamasHospUsed >= capInfo.CamasHospLimit {
		return web.JSON(map[string]string{"error": "límite de camas de hospitalización alcanzado; agrega un paquete add-on (3, 6 o 10)"}).WithStatus(http.StatusForbidden)
	}
	out, err := legacy.CreateHospitalBed(r, tenant.ID, in)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(out).WithStatus(http.StatusCreated)
}

func StoreHospitalAdmission(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	var in legacy.CreateHospitalAdmissionInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return web.JSON(map[string]string{"error": "payload JSON inválido"}).WithStatus(http.StatusUnprocessableEntity)
	}
	if in.PacienteID <= 0 || in.CamaID <= 0 {
		return web.JSON(map[string]string{"error": "paciente_id y cama_id son obligatorios"}).WithStatus(http.StatusUnprocessableEntity)
	}
	out, err := legacy.AdmitHospitalPatient(r, tenant.ID, in)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, legacy.ErrBedNotAvailable) {
			return web.JSON(map[string]string{"error": err.Error()}).WithStatus(http.StatusConflict)
		}
		return web.Fail(err)
	}
	return web.JSON(out).WithStatus(http.StatusCreated)
}

func DischargeHospitalAdmission(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	admID, err := r.PathInt("admision")
	if err != nil || admID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	var in legacy.DischargeAdmissionInput
	_ = json.NewDecoder(r.Body).Decode(&in)

	out, err := legacy.DischargeHospitalPatient(r, tenant.ID, admID, in.ResumenAlta)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, legacy.ErrAdmissionAlreadyDischarged) {
			return web.JSON(map[string]string{"error": err.Error()}).WithStatus(http.StatusConflict)
		}
		return web.Fail(err)
	}
	return web.JSON(out)
}

func StoreLabResult(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	ordenID, err := r.PathInt("orden")
	if err != nil || ordenID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	var in legacy.CreateLabResultInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return web.JSON(map[string]string{"error": "payload JSON inválido"}).WithStatus(http.StatusUnprocessableEntity)
	}
	if in.PartidaID <= 0 || in.MuestraID <= 0 || len(in.Valores) == 0 {
		return web.JSON(map[string]string{"error": "partida_id, muestra_id y valores son obligatorios"}).WithStatus(http.StatusUnprocessableEntity)
	}
	out, err := legacy.RecordLabResult(r, tenant.ID, ordenID, user.ID, in)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(out).WithStatus(http.StatusCreated)
}
