package commands

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/mail"

	"app/actions"
	"app/integrations"
	"app/mails"
	"app/models"
)

type SendAppointmentReminders struct{}

func (*SendAppointmentReminders) Name() string { return "omnia:send-appointment-reminders" }
func (*SendAppointmentReminders) Description() string {
	return "Envía recordatorios automáticos 24h antes de cada cita por WhatsApp (con opt-in) y correo electrónico"
}

func (*SendAppointmentReminders) Run(ctx context.Context, c *console.Console) error {
	type regRow struct {
		Reg *string `db:"reg"`
	}
	check, err := db.SelectOne[regRow](ctx, `select to_regclass('salud.agenda_citas')::text as reg`)
	if err != nil || check.Reg == nil || *check.Reg == "" {
		return nil
	}

	type dueRow struct {
		CitaID           int64     `db:"cita_id"`
		TenantID         int64     `db:"tenant_id"`
		TenantName       string    `db:"tenant_name"`
		PacienteID       *int64    `db:"paciente_id"`
		PatientName      *string   `db:"patient_name"`
		PacienteTelefono *string   `db:"paciente_telefono"`
		PacienteEmail    *string   `db:"paciente_email"`
		IniciaEn         time.Time `db:"inicia_en"`
	}

	rows, err := db.Select[dueRow](ctx,
		`select c.id as cita_id, c.tenant_id, t.name as tenant_name, c.paciente_id,
		        coalesce(nullif(c.prospecto_nombre,''), 'Paciente') as patient_name,
		        c.paciente_telefono, c.paciente_email, c.inicia_en
		 from salud.agenda_citas c
		 join public.tenants t on t.id = c.tenant_id
		 where c.reminder_24h_sent_at is null
		   and c.estado in ('programada', 'confirmada', 'scheduled', 'confirmed')
		   and c.inicia_en between now() + interval '22 hours' and now() + interval '25 hours'
		   and (coalesce(nullif(trim(c.paciente_telefono), ''), '') <> '' or coalesce(nullif(trim(c.paciente_email), ''), '') <> '')
		 order by c.inicia_en asc
		 limit 200`,
	)
	if err != nil {
		return err
	}

	waClient := integrations.NewWhatsAppClientFromEnv()
	sentWA, sentMail := 0, 0
	now := time.Now().UTC()

	for _, r := range rows {
		name := "Paciente"
		if r.PatientName != nil && strings.TrimSpace(*r.PatientName) != "" {
			name = strings.TrimSpace(*r.PatientName)
		}
		dateLabel := r.IniciaEn.Format("02/01/2006")
		timeLabel := r.IniciaEn.Format("15:04")
		deliveredAny := false

		if r.PacienteTelefono != nil && strings.TrimSpace(*r.PacienteTelefono) != "" && waClient.Configured() {
			if _, werr := actions.SendAppointmentReminder24h(ctx, waClient, actions.AppointmentWhatsAppInput{
				TenantID:    r.TenantID,
				CitaID:      r.CitaID,
				PacienteID:  r.PacienteID,
				PatientName: name,
				Phone:       *r.PacienteTelefono,
				ClinicName:  r.TenantName,
				DateLabel:   dateLabel,
				TimeLabel:   timeLabel,
			}); werr == nil {
				sentWA++
				deliveredAny = true
			}
		}

		if r.PacienteEmail != nil && strings.TrimSpace(*r.PacienteEmail) != "" {
			recipient := models.User{Name: name, Email: strings.TrimSpace(*r.PacienteEmail)}
			if merr := mail.To(recipient).Queue(ctx, mails.AppointmentReminder24h{
				PatientName: name,
				ClinicName:  r.TenantName,
				DateLabel:   dateLabel,
				TimeLabel:   timeLabel,
			}); merr == nil {
				sentMail++
				deliveredAny = true
			}
		}

		if deliveredAny {
			_, _ = db.Exec(ctx, `update salud.agenda_citas set reminder_24h_sent_at = ?, updated_at = ? where id = ?`, now, now, r.CitaID)
		}
	}

	c.Infof("Recordatorios 24h procesados: %d evaluadas, %d WhatsApp, %d correos.", len(rows), sentWA, sentMail)
	return nil
}
