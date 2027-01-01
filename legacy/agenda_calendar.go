package legacy

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.laravel.com/db"
)

type AgendaDoctorOption struct {
	ID    int64  `json:"id" db:"id"`
	Name  string `json:"name" db:"name"`
	Email string `json:"email" db:"email"`
	Role  string `json:"role" db:"role"`
}

func ListAgendaRange(ctx context.Context, tenantID int64, from, to time.Time, doctorID, consultorioID int64) ([]AgendaCita, error) {
	q := `select id, tenant_id, paciente_id, profesional_id, consultorio_id, tipo, estado, inicia_en, termina_en, motivo, prospecto_nombre,
	             llego_en, en_consulta_en, fin_consulta_en, coalesce(pago_estado, 'pendiente') as pago_estado,
	             google_event_id, google_calendar_id, google_meet_url, google_synced_at
	      from salud.agenda_citas
	      where tenant_id = ? and inicia_en >= ? and inicia_en <= ?`
	args := []any{tenantID, from.UTC(), to.UTC()}
	if doctorID > 0 {
		q += ` and profesional_id = ?`
		args = append(args, doctorID)
	}
	if consultorioID > 0 {
		q += ` and consultorio_id = ?`
		args = append(args, consultorioID)
	}
	q += ` order by inicia_en asc limit 500`
	return SelectInTenant[AgendaCita](ctx, tenantID, q, args...)
}

func FindAgendaCita(ctx context.Context, tenantID, citaID int64) (AgendaCita, error) {
	var out AgendaCita
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[AgendaCita](txCtx,
			`select id, tenant_id, paciente_id, profesional_id, consultorio_id, tipo, estado, inicia_en, termina_en, motivo, prospecto_nombre,
			        llego_en, en_consulta_en, fin_consulta_en, coalesce(pago_estado, 'pendiente') as pago_estado,
			        google_event_id, google_calendar_id, google_meet_url, google_synced_at
			 from salud.agenda_citas where tenant_id = ? and id = ?`,
			tenantID, citaID,
		)
		return qerr
	})
	return out, err
}

func FindAgendaCitaByGoogleEventID(ctx context.Context, tenantID int64, googleEventID string) (AgendaCita, error) {
	var out AgendaCita
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[AgendaCita](txCtx,
			`select id, tenant_id, paciente_id, profesional_id, consultorio_id, tipo, estado, inicia_en, termina_en, motivo, prospecto_nombre,
			        llego_en, en_consulta_en, fin_consulta_en, coalesce(pago_estado, 'pendiente') as pago_estado,
			        google_event_id, google_calendar_id, google_meet_url, google_synced_at
			 from salud.agenda_citas where tenant_id = ? and google_event_id = ? limit 1`,
			tenantID, strings.TrimSpace(googleEventID),
		)
		return qerr
	})
	return out, err
}

func RescheduleAgendaCita(ctx context.Context, tenantID, citaID int64, inicia, termina time.Time) (AgendaCita, error) {
	if !termina.After(inicia) {
		return AgendaCita{}, errors.New("la hora de fin debe ser posterior a la hora de inicio")
	}
	var out AgendaCita
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.SelectOne[AgendaCita](txCtx,
			`update salud.agenda_citas
			 set inicia_en = ?, termina_en = ?, estado = case when estado in ('programada','confirmada','no_asistio','llego') then 'reprogramada' else estado end,
			     reminder_24h_sent_at = null, updated_at = now()
			 where tenant_id = ? and id = ?
			 returning id, tenant_id, paciente_id, profesional_id, consultorio_id, tipo, estado, inicia_en, termina_en, motivo, prospecto_nombre,
			           llego_en, en_consulta_en, fin_consulta_en, coalesce(pago_estado, 'pendiente') as pago_estado,
			           google_event_id, google_calendar_id, google_meet_url, google_synced_at`,
			inicia.UTC(), termina.UTC(), tenantID, citaID,
		)
		return qerr
	})
	return out, err
}

func UpdateAgendaCitaGoogleMeta(ctx context.Context, tenantID, citaID int64, eventID, calendarID, meetURL string) error {
	return WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		_, err := db.Exec(txCtx,
			`update salud.agenda_citas
			 set google_event_id = ?, google_calendar_id = ?, google_meet_url = ?, google_synced_at = now(), updated_at = now()
			 where tenant_id = ? and id = ?`,
			nullableStr(eventID), nullableStr(calendarID), nullableStr(meetURL), tenantID, citaID,
		)
		return err
	})
}

func HasAgendaOverlap(ctx context.Context, tenantID, doctorID int64, inicia, termina time.Time, excludeCitaID int64) (bool, error) {
	q := `select count(*)::int as c
	      from salud.agenda_citas
	      where tenant_id = ?
	        and estado not in ('cancelada', 'cancelled')
	        and inicia_en < ?
	        and coalesce(termina_en, inicia_en + interval '30 minutes') > ?`
	args := []any{tenantID, termina.UTC(), inicia.UTC()}
	if doctorID > 0 {
		q += ` and profesional_id = ?`
		args = append(args, doctorID)
	}
	if excludeCitaID > 0 {
		q += ` and id <> ?`
		args = append(args, excludeCitaID)
	}
	c, err := countInTenant(ctx, tenantID, q, args...)
	if err != nil {
		return false, err
	}
	return c > 0, nil
}

func ListAgendaDoctors(ctx context.Context, tenantID int64) ([]AgendaDoctorOption, error) {
	return db.Select[AgendaDoctorOption](ctx,
		`select id, name, email, role
		 from public.users
		 where tenant_id = ? and coalesce(is_active, true) = true
		 order by name asc`,
		tenantID,
	)
}
