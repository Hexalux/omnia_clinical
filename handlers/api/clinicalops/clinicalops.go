package clinicalops

import (
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/legacy"
	"app/models"
	"app/tenancy"
)

func Patients(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	q := r.URL.Query().Get("q")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := legacy.ListPatients(r, tenant.ID, q, limit)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"count": len(items), "items": items})
}

func Notes(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	patientID, _ := strconv.ParseInt(r.URL.Query().Get("paciente_id"), 10, 64)
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := legacy.ListClinicalNotes(r, tenant.ID, patientID, limit)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"count": len(items), "items": items})
}

type AmendInput struct {
	Motivo    string `json:"motivo"`
	Contenido string `json:"contenido"`
}

func (f *AmendInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Motivo, rule.Required, rule.Max(200)),
		rule.Field(&f.Contenido, rule.Required),
	)
}

func AmendNote(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	noteID, err := r.PathInt("note")
	if err != nil || noteID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[AmendInput]()
	if err != nil {
		return web.Fail(err)
	}
	am, err := legacy.AmendSignedNote(r, tenant.ID, noteID, user.ID, form.Motivo, form.Contenido)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, legacy.ErrNoteNotSigned) {
			return web.JSON(map[string]string{"error": err.Error()}).WithStatus(http.StatusConflict)
		}
		return web.Fail(err)
	}
	return web.JSON(am).WithStatus(http.StatusCreated)
}

func Agenda(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	estado := r.URL.Query().Get("estado")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := legacy.ListAgenda(r, tenant.ID, estado, limit)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"count": len(items), "items": items})
}

func Consultorios(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	items, err := legacy.ListConsultorios(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"count": len(items), "items": items})
}

func HospitalBeds(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	items, err := legacy.ListHospitalBeds(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"count": len(items), "items": items})
}

func HospitalAdmissions(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	estado := r.URL.Query().Get("estado")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := legacy.ListHospitalAdmissions(r, tenant.ID, estado, limit)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"count": len(items), "items": items})
}

func Urgencias(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := legacy.ListUrgencias(r, tenant.ID, limit)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"count": len(items), "items": items})
}

func LabOrders(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	estado := r.URL.Query().Get("estado")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := legacy.ListLabOrders(r, tenant.ID, estado, limit)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"count": len(items), "items": items})
}

func LabResults(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	ordenID, err := r.PathInt("orden")
	if err != nil || ordenID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	items, err := legacy.ListLabResults(r, tenant.ID, ordenID)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"count": len(items), "items": items})
}
