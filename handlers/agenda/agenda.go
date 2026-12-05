package agenda

import (
	"net/http"
	"slices"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/security"
	"app/tenancy"
)

var allowedStatuses = []string{"scheduled", "confirmed", "completed", "cancelled"}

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

	appointments, err := model.Query[models.Appointment]().
		WhereEq("tenant_id", tenant.ID).
		OrderBy("starts_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Agenda/Index", inertia.Props{
		"appointments": appointments,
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

	doctorID := user.ID
	appt := models.Appointment{
		TenantID:     tenant.ID,
		PatientName:  form.PatientName,
		PatientPhone: form.PatientPhone,
		DoctorUserID: &doctorID,
		StartsAt:     startsAt.UTC(),
		EndsAt:       startsAt.UTC().Add(time.Duration(form.DurationMin) * time.Minute),
		Status:       "scheduled",
		Reason:       form.Reason,
	}
	if err := model.Create(r, &appt); err != nil {
		return web.Fail(err)
	}

	_ = security.RecordAudit(r, "appointment.created", "appointments", appt.ID, map[string]any{
		"patient_name": appt.PatientName,
		"starts_at":    appt.StartsAt.Format(time.RFC3339),
	})

	return web.RedirectRoute("agenda.index").With("status", "Cita agendada correctamente.")
}

func Update(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	id, err := r.PathInt("appointment")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[UpdateStatus]()
	if err != nil {
		return web.Fail(err)
	}
	if !slices.Contains(allowedStatuses, form.Status) {
		return web.Invalid("status", "Estado de cita no válido.")
	}

	appt, err := model.Query[models.Appointment]().
		WhereEq("tenant_id", tenant.ID).
		WhereEq("id", id).
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	if err := model.Update(r, &appt, db.Values{"status": form.Status}); err != nil {
		return web.Fail(err)
	}

	_ = security.RecordAudit(r, "appointment.status_updated", "appointments", appt.ID, map[string]any{
		"status": form.Status,
	})

	return web.RedirectRoute("agenda.index").With("status", "Estado de cita actualizado.")
}
