package agenda

import (
	"net/http"
	"slices"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/legacy"
	"app/models"
	"app/security"
	"app/tenancy"
)

var allowedStatuses = []string{"scheduled", "confirmed", "completed", "cancelled", "programada", "confirmada", "completada", "cancelada"}

type StoreAppointment struct {
	PatientName  string  `json:"patient_name"`
	PatientPhone *string `json:"patient_phone"`
	StartsAt     string  `json:"starts_at"`
	DurationMin  int     `json:"duration_min"`
	Reason       *string `json:"reason"`
}

func (f *StoreAppointment) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PatientName, rule.Required, rule.Max(150)),
		rule.Field(&f.StartsAt, rule.Required),
		rule.Field(&f.DurationMin, rule.Required, rule.Min(10), rule.Max(240)),
	)
}

type UpdateStatus struct {
	Status string `json:"status"`
}

func (f *UpdateStatus) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required),
	)
}

func Index(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	page := legacy.ParsePageParams(r.URL.Query())

	appointments, meta, err := legacy.ListAgendaPage(r, tenant.ID, page)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Agenda/Index", inertia.Props{
		"appointments": appointments,
		"pagination":   meta,
	})
}

func Store(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)

	form, err := r.Validate[StoreAppointment]()
	if err != nil {
		return web.Fail(err)
	}

	startsAt, err := time.Parse("2006-01-02T15:04", form.StartsAt)
	if err != nil {
		startsAt, err = time.Parse(time.RFC3339, form.StartsAt)
		if err != nil {
			return web.Invalid("starts_at", "Fecha y hora inválidas.")
		}
	}
	endsAt := startsAt.UTC().Add(time.Duration(form.DurationMin) * time.Minute)
	motivo := ""
	if form.Reason != nil {
		motivo = *form.Reason
	}

	cita, err := legacy.CreateAgendaCita(r, tenant.ID, user.ID, legacy.CreateCitaInput{
		ProfesionalID:   user.ID,
		IniciaEn:        startsAt.UTC().Format(time.RFC3339),
		TerminaEn:       endsAt.Format(time.RFC3339),
		Motivo:          motivo,
		ProspectoNombre: form.PatientName,
	})
	if err != nil {
		return web.Fail(err)
	}

	_ = security.RecordAudit(r, "appointment.created", "salud.agenda_citas", cita.ID, map[string]any{
		"prospecto_nombre": form.PatientName,
		"inicia_en":        cita.IniciaEn.Format(time.RFC3339),
	})

	return web.RedirectRoute("agenda.index").With("status", "Cita agendada en omnia_medical.")
}

func Update(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	id, err := r.PathInt("appointment")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[UpdateStatus]()
	if err != nil {
		return web.Fail(err)
	}
	if !slices.Contains(allowedStatuses, form.Status) {
		return web.Invalid("status", "Estado de cita no válido.")
	}

	mapped := map[string]string{
		"scheduled": "programada",
		"confirmed": "confirmada",
		"completed": "completada",
		"cancelled": "cancelada",
	}[form.Status]
	if mapped == "" {
		mapped = form.Status
	}

	cita, err := legacy.UpdateAgendaCitaStatus(r, tenant.ID, id, mapped)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	_ = security.RecordAudit(r, "appointment.status_updated", "salud.agenda_citas", cita.ID, map[string]any{
		"estado": mapped,
	})

	return web.RedirectRoute("agenda.index").With("status", "Estado de cita actualizado.")
}
