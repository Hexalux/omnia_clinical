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

func StorePatient(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	var in legacy.CreatePatientInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return web.JSON(map[string]string{"error": "payload JSON inválido"}).WithStatus(http.StatusUnprocessableEntity)
	}
	if strings.TrimSpace(in.Nombres) == "" || strings.TrimSpace(in.Apellidos) == "" || strings.TrimSpace(in.FechaNacimiento) == "" || strings.TrimSpace(in.Sexo) == "" {
		return web.JSON(map[string]string{"error": "nombres, apellidos, fecha_nacimiento y sexo son obligatorios"}).WithStatus(http.StatusUnprocessableEntity)
	}
	out, err := legacy.CreatePatient(r, tenant.ID, in)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(out).WithStatus(http.StatusCreated)
}

func StoreNote(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	var in legacy.CreateNoteInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return web.JSON(map[string]string{"error": "payload JSON inválido"}).WithStatus(http.StatusUnprocessableEntity)
	}
	if in.PacienteID <= 0 || strings.TrimSpace(in.TipoNota) == "" || strings.TrimSpace(in.Contenido) == "" {
		return web.JSON(map[string]string{"error": "paciente_id, tipo_nota y contenido son obligatorios"}).WithStatus(http.StatusUnprocessableEntity)
	}
	out, err := legacy.CreateClinicalNote(r, tenant.ID, user.ID, in)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(out).WithStatus(http.StatusCreated)
}

func SignNote(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	noteID, err := r.PathInt("note")
	if err != nil || noteID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	out, err := legacy.SignClinicalNote(r, tenant.ID, noteID, user.ID)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, legacy.ErrNoteAlreadySigned) {
			return web.JSON(map[string]string{"error": err.Error()}).WithStatus(http.StatusConflict)
		}
		return web.Fail(err)
	}
	return web.JSON(out)
}

func StoreCita(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	var in legacy.CreateCitaInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return web.JSON(map[string]string{"error": "payload JSON inválido"}).WithStatus(http.StatusUnprocessableEntity)
	}
	if in.ProfesionalID <= 0 {
		in.ProfesionalID = user.ID
	}
	out, err := legacy.CreateAgendaCita(r, tenant.ID, user.ID, in)
	if err != nil {
		return web.JSON(map[string]string{"error": err.Error()}).WithStatus(http.StatusUnprocessableEntity)
	}
	return web.JSON(out).WithStatus(http.StatusCreated)
}

func StoreUrgencias(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	var in legacy.CreateUrgenciasInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return web.JSON(map[string]string{"error": "payload JSON inválido"}).WithStatus(http.StatusUnprocessableEntity)
	}
	if in.PacienteID <= 0 || strings.TrimSpace(in.Motivo) == "" {
		return web.JSON(map[string]string{"error": "paciente_id y motivo son obligatorios"}).WithStatus(http.StatusUnprocessableEntity)
	}
	out, err := legacy.CreateUrgenciasEpisode(r, tenant.ID, user.ID, in)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(out).WithStatus(http.StatusCreated)
}

func StoreLabOrder(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	var in legacy.CreateLabOrderInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return web.JSON(map[string]string{"error": "payload JSON inválido"}).WithStatus(http.StatusUnprocessableEntity)
	}
	if in.PacienteID <= 0 {
		return web.JSON(map[string]string{"error": "paciente_id es obligatorio"}).WithStatus(http.StatusUnprocessableEntity)
	}
	out, err := legacy.CreateLabOrder(r, tenant.ID, user.ID, in)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(out).WithStatus(http.StatusCreated)
}
