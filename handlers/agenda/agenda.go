package agenda

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/gcal"
	"app/integrations"
	"app/legacy"
	"app/models"
	"app/security"
	"app/support"
	"app/tenancy"
)

var allowedStatuses = []string{
	"scheduled", "confirmed", "completed", "cancelled",
	"programada", "confirmada", "llego", "en_consulta", "fin_consulta", "completada",
	"reprogramada", "no_asistio", "cancelada",
}

var allowedPagoEstados = []string{"pendiente", "pagado", "incluido_paquete"}

type StoreAppointment struct {
	PatientID     security.FlexInt64 `json:"patient_id"`
	PatientName   string             `json:"patient_name"`
	PatientPhone  *string            `json:"patient_phone"`
	PatientEmail  *string            `json:"patient_email"`
	WhatsAppOptIn security.FlexBool  `json:"whatsapp_optin"`
	StartsAt      string             `json:"starts_at"`
	Timezone      *string            `json:"timezone"`
	DurationMin   int                `json:"duration_min"`
	Reason        *string            `json:"reason"`
	DoctorID      *int64             `json:"doctor_id"`
	ConsultorioID *int64             `json:"consultorio_id"`
	Tipo          *string            `json:"tipo"`
	ForceOverlap  bool               `json:"force_overlap"`
}

type PatientSearchItem struct {
	ID       int64  `json:"id"`
	FullName string `json:"full_name"`
	Telefono string `json:"telefono,omitempty"`
	Sexo     string `json:"sexo,omitempty"`
}

func (f *StoreAppointment) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PatientName, rule.Required, rule.Max(150)),
		rule.Field(&f.StartsAt, rule.Required),
		rule.Field(&f.DurationMin, rule.Required, rule.Min(10), rule.Max(240)),
	)
}

type UpdateAppointment struct {
	Status      *string `json:"status"`
	PagoEstado  *string `json:"pago_estado"`
	StartsAt    *string `json:"starts_at"`
	Timezone    *string `json:"timezone"`
	DurationMin *int    `json:"duration_min"`
}

func (f *UpdateAppointment) Rules() validation.Rules {
	return validation.For(f)
}

type ConvertProspectInput struct {
	Nombres          string            `json:"nombres"`
	Apellidos        *string           `json:"apellidos"`
	FechaNacimiento  string            `json:"fecha_nacimiento"`
	Sexo             *string           `json:"sexo"`
	Telefono         *string           `json:"telefono"`
	Email            *string           `json:"email"`
	OpenConsultation security.FlexBool `json:"open_consultation"`
}

func (f *ConvertProspectInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Nombres, rule.Required, rule.Max(120)),
		rule.Field(&f.FechaNacimiento, rule.Required),
	)
}

func Index(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	q := r.URL.Query()
	page := legacy.ParsePageParams(q)

	appointments, meta, err := legacy.ListAgendaPage(r, tenant.ID, page)
	if err != nil {
		return web.Fail(err)
	}

	view := strings.ToLower(strings.TrimSpace(q.Get("view")))
	if view != "month" && view != "week" && view != "day" && view != "list" {
		view = "month"
	}

	anchorDate := time.Now().UTC()
	if rawDate := strings.TrimSpace(q.Get("date")); rawDate != "" {
		if parsed, perr := time.Parse("2006-01-02", rawDate); perr == nil {
			anchorDate = parsed
		}
	}
	doctorID, _ := strconv.ParseInt(strings.TrimSpace(q.Get("doctor_id")), 10, 64)
	consultorioID, _ := strconv.ParseInt(strings.TrimSpace(q.Get("consultorio_id")), 10, 64)

	// Load full month +/- 7 days so month/week/day grids render seamlessly.
	monthStart := time.Date(anchorDate.Year(), anchorDate.Month(), 1, 0, 0, 0, 0, time.UTC)
	rangeFrom := monthStart.AddDate(0, 0, -7)
	rangeTo := monthStart.AddDate(0, 1, 7)

	calendarEvents, err := legacy.ListAgendaRange(r, tenant.ID, rangeFrom, rangeTo, doctorID, consultorioID)
	if err != nil {
		calendarEvents = appointments
	}

	if _, inSupport := support.FromContext(r); inSupport {
		maskedMotivo := "Protegido en modo soporte"
		for i := range appointments {
			if appointments[i].ProspectoNom != nil {
				m := support.MaskName(*appointments[i].ProspectoNom)
				appointments[i].ProspectoNom = &m
			}
			appointments[i].Motivo = &maskedMotivo
		}
		for i := range calendarEvents {
			if calendarEvents[i].ProspectoNom != nil {
				m := support.MaskName(*calendarEvents[i].ProspectoNom)
				calendarEvents[i].ProspectoNom = &m
			}
			calendarEvents[i].Motivo = &maskedMotivo
		}
	}

	busySlots, _ := gcal.ListBusySlots(r, tenant.ID, rangeFrom, rangeTo, doctorID)
	doctors, _ := legacy.ListAgendaDoctors(r, tenant.ID)
	consultorios, _ := legacy.ListConsultorios(r, tenant.ID)

	cfg := gcal.LoadConfigFromContext(r)
	conn, _ := gcal.GetConnection(r, tenant.ID, user.ID)
	var googleCalendars []gcal.CalendarListEntry
	if conn != nil && cfg.Enabled {
		googleCalendars, _ = gcal.ListUserCalendars(r, gcal.NewClient(cfg), conn)
	}

	return inertia.Render("Agenda/Index", inertia.Props{
		"appointments":     appointments,
		"pagination":       meta,
		"calendar_events":  calendarEvents,
		"busy_slots":       busySlots,
		"doctors":          doctors,
		"consultorios":     consultorios,
		"google_calendar":  conn.Public(cfg.Enabled),
		"google_calendars": googleCalendars,
		"filters": map[string]any{
			"view":           view,
			"date":           anchorDate.Format("2006-01-02"),
			"doctor_id":      doctorID,
			"consultorio_id": consultorioID,
		},
	})
}

func SearchPatients(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	rows, err := legacy.ListPatients(r, tenant.ID, q, 20)
	if err != nil {
		return web.Fail(err)
	}
	_, inSupport := support.FromContext(r)
	items := make([]PatientSearchItem, 0, len(rows))
	for _, p := range rows {
		fullName := formatPatientFullName(p.Nombres, p.Apellidos)
		tel := ""
		if p.Telefono != nil {
			tel = strings.TrimSpace(*p.Telefono)
		}
		sexo := ""
		if p.Sexo != nil {
			sexo = strings.TrimSpace(*p.Sexo)
		}
		if inSupport {
			fullName = support.MaskName(fullName)
			tel = ""
		}
		items = append(items, PatientSearchItem{
			ID:       p.ID,
			FullName: fullName,
			Telefono: tel,
			Sexo:     sexo,
		})
	}
	return web.JSON(map[string]any{"patients": items})
}

func formatPatientFullName(nombres string, apellidos *string) string {
	n := strings.TrimSpace(nombres)
	if apellidos != nil && strings.TrimSpace(*apellidos) != "" {
		return strings.TrimSpace(n + " " + strings.TrimSpace(*apellidos))
	}
	return n
}

func Store(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)

	form, err := r.Validate[StoreAppointment]()
	if err != nil {
		return web.Fail(err)
	}

	loc := resolveClinicLocation(form.Timezone)
	startsAt, err := parseFlexibleDateTime(form.StartsAt, loc)
	if err != nil {
		return web.Invalid("starts_at", "Fecha y hora inválidas.")
	}
	endsAt := startsAt.UTC().Add(time.Duration(form.DurationMin) * time.Minute)

	doctorID := user.ID
	if form.DoctorID != nil && *form.DoctorID > 0 {
		doctorID = *form.DoctorID
	}

	if !form.ForceOverlap {
		if busy, berr := gcal.HasExternalBusyOverlap(r, tenant.ID, doctorID, startsAt, endsAt); berr == nil && busy {
			return web.Invalid("starts_at", "El horario seleccionado está bloqueado como ocupado en Google Calendar.")
		}
	}

	motivo := ""
	if form.Reason != nil {
		motivo = *form.Reason
	}
	tipo := "consulta"
	if form.Tipo != nil && strings.TrimSpace(*form.Tipo) != "" {
		tipo = strings.TrimSpace(*form.Tipo)
	}

	patientPhone := ""
	if form.PatientPhone != nil {
		patientPhone = strings.TrimSpace(*form.PatientPhone)
	}
	patientEmail := ""
	if form.PatientEmail != nil {
		patientEmail = strings.ToLower(strings.TrimSpace(*form.PatientEmail))
	}
	if len(patientPhone) > 32 {
		return web.Invalid("patient_phone", "El teléfono no puede exceder 32 caracteres.")
	}
	if len(patientEmail) > 180 {
		return web.Invalid("patient_email", "El correo electrónico no puede exceder 180 caracteres.")
	}

	var pacienteID *int64
	if pid := int64(form.PatientID); pid > 0 {
		type idRow struct {
			ID int64 `db:"id"`
		}
		err := legacy.WithTenantTx(r, tenant.ID, func(txCtx context.Context) error {
			_, perr := db.SelectOne[idRow](txCtx,
				`select id from salud.pacientes where tenant_id = ? and id = ? and deleted_at is null limit 1`,
				tenant.ID, pid,
			)
			return perr
		})
		if err != nil {
			return web.Invalid("patient_name", "El paciente seleccionado no existe en esta clínica.")
		}
		pacienteID = &pid
	}

	cita, err := legacy.CreateAgendaCita(r, tenant.ID, user.ID, legacy.CreateCitaInput{
		PacienteID:      pacienteID,
		ProfesionalID:   doctorID,
		ConsultorioID:   form.ConsultorioID,
		Tipo:            tipo,
		IniciaEn:        startsAt.UTC().Format(time.RFC3339),
		TerminaEn:       endsAt.Format(time.RFC3339),
		Motivo:          motivo,
		ProspectoNombre: form.PatientName,
	})
	if err != nil {
		return web.Fail(err)
	}

	// Commit contact/opt-in fields in their own tenant tx so the outer request tx
	// never holds a row lock on salud.agenda_citas when PushCita updates google_event_id.
	if patientPhone != "" || patientEmail != "" || bool(form.WhatsAppOptIn) {
		_ = legacy.WithTenantTx(r, tenant.ID, func(txCtx context.Context) error {
			_, uerr := db.Exec(txCtx,
				`update salud.agenda_citas
				 set paciente_telefono = nullif(?, ''), paciente_email = nullif(?, ''), whatsapp_optin = ?, updated_at = now()
				 where tenant_id = ? and id = ?`,
				patientPhone, patientEmail, bool(form.WhatsAppOptIn), tenant.ID, cita.ID,
			)
			return uerr
		})
	}

	if bool(form.WhatsAppOptIn) && patientPhone != "" {
		uid := user.ID
		_, _ = actions.RecordWhatsAppOptIn(r, actions.RecordWhatsAppOptInInput{
			TenantID:         tenant.ID,
			PatientName:      form.PatientName,
			Phone:            patientPhone,
			Channel:          "web_checkbox",
			IPAddress:        r.IP(),
			CapturedByUserID: &uid,
			EvidenceRef:      "agenda_cita:" + strconv.FormatInt(cita.ID, 10),
		})
		if waClient := integrations.NewWhatsAppClientFromEnv(); waClient.Configured() {
			if _, werr := actions.SendAppointmentConfirmation(r, waClient, actions.AppointmentWhatsAppInput{
				TenantID:    tenant.ID,
				CitaID:      cita.ID,
				PatientName: form.PatientName,
				Phone:       patientPhone,
				ClinicName:  tenant.Name,
				DateLabel:   cita.IniciaEn.In(loc).Format("02/01/2006"),
				TimeLabel:   cita.IniciaEn.In(loc).Format("15:04"),
				Location:    tenant.Name,
			}); werr == nil {
				_ = legacy.WithTenantTx(r, tenant.ID, func(txCtx context.Context) error {
					_, uerr := db.Exec(txCtx,
						`update salud.agenda_citas set confirmation_sent_at = now(), updated_at = now() where tenant_id = ? and id = ?`,
						tenant.ID, cita.ID,
					)
					return uerr
				})
			}
		}
	}

	// Best-effort sync to Google Calendar with a bounded timeout so external latency never triggers a 503.
	if cfg := gcal.LoadConfigFromContext(r); cfg.Enabled {
		syncCtx, cancel := context.WithTimeout(r, 8*time.Second)
		defer cancel()
		_ = gcal.PushCita(syncCtx, gcal.NewClient(cfg), tenant.ID, doctorID, cita)
	}

	_ = security.RecordAudit(r, "appointment.created", "salud.agenda_citas", cita.ID, map[string]any{
		"prospecto_nombre": form.PatientName,
		"inicia_en":        cita.IniciaEn.Format(time.RFC3339),
	})

	return web.RedirectRoute("agenda.index").With("status", "Cita agendada correctamente.")
}

func Update(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)
	id, err := r.PathInt("appointment")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[UpdateAppointment]()
	if err != nil {
		return web.Fail(err)
	}

	hasStatus := form.Status != nil && strings.TrimSpace(*form.Status) != ""
	hasPago := form.PagoEstado != nil && strings.TrimSpace(*form.PagoEstado) != ""
	hasReschedule := form.StartsAt != nil && strings.TrimSpace(*form.StartsAt) != ""
	if !hasStatus && !hasPago && !hasReschedule {
		return web.Invalid("status", "Indica un estado, estatus de pago o una nueva fecha para actualizar la cita.")
	}

	var cita legacy.AgendaCita
	if hasStatus {
		st := strings.TrimSpace(*form.Status)
		if !slices.Contains(allowedStatuses, st) {
			return web.Invalid("status", "Estado de cita no válido.")
		}
		mapped := map[string]string{
			"scheduled": "programada",
			"confirmed": "confirmada",
			"completed": "completada",
			"cancelled": "cancelada",
		}[st]
		if mapped == "" {
			mapped = st
		}
		cita, err = legacy.UpdateAgendaCitaStatus(r, tenant.ID, id, mapped)
		if err != nil {
			if db.IsNotFound(err) {
				return web.Abort(http.StatusNotFound)
			}
			return web.Fail(err)
		}
	}

	if hasPago {
		ps := strings.ToLower(strings.TrimSpace(*form.PagoEstado))
		if !slices.Contains(allowedPagoEstados, ps) {
			return web.Invalid("pago_estado", "Estatus de pago no válido.")
		}
		cita, err = legacy.UpdateAgendaCitaPagoEstado(r, tenant.ID, id, ps)
		if err != nil {
			if db.IsNotFound(err) {
				return web.Abort(http.StatusNotFound)
			}
			return web.Fail(err)
		}
	}

	if hasReschedule {
		loc := resolveClinicLocation(form.Timezone)
		startsAt, perr := parseFlexibleDateTime(*form.StartsAt, loc)
		if perr != nil {
			return web.Invalid("starts_at", "Fecha y hora inválidas.")
		}
		dur := 30
		if form.DurationMin != nil && *form.DurationMin >= 10 && *form.DurationMin <= 240 {
			dur = *form.DurationMin
		}
		endsAt := startsAt.UTC().Add(time.Duration(dur) * time.Minute)
		cita, err = legacy.RescheduleAgendaCita(r, tenant.ID, id, startsAt, endsAt)
		if err != nil {
			if db.IsNotFound(err) {
				return web.Abort(http.StatusNotFound)
			}
			return web.Fail(err)
		}
	}

	targetDoctor := user.ID
	if cita.ProfesionalID != nil && *cita.ProfesionalID > 0 {
		targetDoctor = *cita.ProfesionalID
	}
	if cfg := gcal.LoadConfigFromContext(r); cfg.Enabled {
		syncCtx, cancel := context.WithTimeout(r, 8*time.Second)
		defer cancel()
		_ = gcal.PushCita(syncCtx, gcal.NewClient(cfg), tenant.ID, targetDoctor, cita)
	}

	_ = security.RecordAudit(r, "appointment.status_updated", "salud.agenda_citas", cita.ID, map[string]any{
		"estado":    cita.Estado,
		"inicia_en": cita.IniciaEn.Format(time.RFC3339),
	})

	return web.RedirectRoute("agenda.index").With("status", "Cita actualizada correctamente.")
}

func ConvertProspect(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	id, err := r.PathInt("appointment")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[ConvertProspectInput]()
	if err != nil {
		return web.Fail(err)
	}

	dob := strings.TrimSpace(form.FechaNacimiento)
	if _, perr := time.Parse("2006-01-02", dob); perr != nil {
		return web.Invalid("fecha_nacimiento", "Fecha de nacimiento inválida (usa AAAA-MM-DD).")
	}

	cita, err := legacy.FindAgendaCita(r, tenant.ID, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	if cita.PacienteID != nil && *cita.PacienteID > 0 {
		if bool(form.OpenConsultation) {
			return web.Redirect(fmt.Sprintf("/expediente/citas/%d/atender", id))
		}
		return web.RedirectRoute("agenda.index").With("status", "Esta cita ya está vinculada a un expediente.")
	}

	apellidos := ""
	if form.Apellidos != nil {
		apellidos = strings.TrimSpace(*form.Apellidos)
	}
	tel := ""
	if form.Telefono != nil {
		tel = strings.TrimSpace(*form.Telefono)
	}
	email := ""
	if form.Email != nil {
		email = strings.ToLower(strings.TrimSpace(*form.Email))
	}

	// Inherit phone/email stored on the appointment when not explicitly re-entered.
	if tel == "" || email == "" {
		type contactRow struct {
			Tel   *string `db:"paciente_telefono"`
			Email *string `db:"paciente_email"`
		}
		var contact contactRow
		_ = legacy.WithTenantTx(r, tenant.ID, func(txCtx context.Context) error {
			row, qerr := db.SelectOne[contactRow](txCtx,
				`select paciente_telefono, paciente_email from salud.agenda_citas where tenant_id = ? and id = ? limit 1`,
				tenant.ID, id,
			)
			if qerr == nil {
				contact = row
			}
			return qerr
		})
		if tel == "" && contact.Tel != nil {
			tel = strings.TrimSpace(*contact.Tel)
		}
		if email == "" && contact.Email != nil {
			email = strings.TrimSpace(*contact.Email)
		}
	}

	sexo := normalizeSexo(form.Sexo)
	patient, err := legacy.CreatePatient(r, tenant.ID, legacy.CreatePatientInput{
		Nombres:         strings.TrimSpace(form.Nombres),
		Apellidos:       apellidos,
		FechaNacimiento: dob,
		Sexo:            sexo,
		Telefono:        tel,
		Email:           email,
	})
	if err != nil {
		return web.Fail(err)
	}

	err = legacy.WithTenantTx(r, tenant.ID, func(txCtx context.Context) error {
		_, uerr := db.Exec(txCtx,
			`update salud.agenda_citas set paciente_id = ?, updated_at = now() where tenant_id = ? and id = ?`,
			patient.ID, tenant.ID, id,
		)
		return uerr
	})
	if err != nil {
		return web.Fail(err)
	}

	_ = security.RecordAudit(r, "appointment.prospect_converted", "salud.agenda_citas", id, map[string]any{
		"paciente_id": patient.ID,
		"nombres":     patient.Nombres,
	})

	if bool(form.OpenConsultation) {
		return web.Redirect(fmt.Sprintf("/expediente/citas/%d/atender", id))
	}
	return web.RedirectRoute("agenda.index").With("status", fmt.Sprintf("Prospecto convertido a paciente #%d y vinculado a la cita.", patient.ID))
}

func normalizeSexo(raw *string) string {
	if raw == nil {
		return "I"
	}
	switch strings.ToUpper(strings.TrimSpace(*raw)) {
	case "M", "F", "I":
		return strings.ToUpper(strings.TrimSpace(*raw))
	default:
		return "I"
	}
}

func resolveClinicLocation(tz *string) *time.Location {
	candidates := make([]string, 0, 4)
	if tz != nil && strings.TrimSpace(*tz) != "" {
		candidates = append(candidates, strings.TrimSpace(*tz))
	}
	if envTZ := strings.TrimSpace(os.Getenv("APP_TIMEZONE")); envTZ != "" {
		candidates = append(candidates, envTZ)
	}
	if envTZ := strings.TrimSpace(os.Getenv("TZ")); envTZ != "" {
		candidates = append(candidates, envTZ)
	}
	candidates = append(candidates, "America/Mexico_City")
	for _, name := range candidates {
		if loc, err := time.LoadLocation(name); err == nil {
			return loc
		}
	}
	return time.FixedZone("America/Mexico_City", -6*3600)
}

func parseFlexibleDateTime(raw string, loc *time.Location) (time.Time, error) {
	raw = strings.TrimSpace(raw)
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t, nil
	}
	if loc == nil {
		loc = resolveClinicLocation(nil)
	}
	for _, layout := range []string{"2006-01-02T15:04:05", "2006-01-02T15:04", "2006-01-02 15:04:05", "2006-01-02 15:04"} {
		if t, err := time.ParseInLocation(layout, raw, loc); err == nil {
			return t, nil
		}
	}
	return time.Time{}, http.ErrAbortHandler
}
