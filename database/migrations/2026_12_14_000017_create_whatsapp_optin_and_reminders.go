package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createWhatsAppOptInAndReminders(ctx context.Context) error {
	if err := schema.Create(ctx, "patient_whatsapp_consents", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.BigInteger("paciente_id").Nullable()
		table.String("patient_name").Nullable()
		table.String("phone_e164")
		table.String("scope").Default("appointments,prescriptions,lab_results")
		table.String("channel").Default("web_checkbox") // web_checkbox | reception_qr_inbound | reception_tablet_signature | reception_staff_logged
		table.String("consent_text_version").Default("wa-optin-v1")
		table.Timestamp("accepted_at")
		table.String("ip_address").Nullable()
		table.BigInteger("captured_by_user_id").Nullable()
		table.String("evidence_ref").Nullable() // wa_message_id, signature hash, or paper form ref
		table.Timestamp("revoked_at").Nullable()
		table.String("revoked_reason").Nullable()
		table.Timestamps()

		table.Unique("tenant_id", "phone_e164")
		table.Index("tenant_id", "revoked_at")
		table.Index("phone_e164")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "whatsapp_message_logs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.BigInteger("paciente_id").Nullable()
		table.BigInteger("cita_id").Nullable()
		table.String("direction").Default("outbound") // outbound | inbound
		table.String("template_name").Nullable()
		table.String("phone_e164")
		table.String("wa_message_id").Nullable()
		table.String("status").Default("queued") // queued | sent | delivered | read | failed | received
		table.Text("payload_json").Nullable()
		table.Text("error_message").Nullable()
		table.Timestamps()

		table.Index("tenant_id", "created_at")
		table.Index("wa_message_id")
		table.Index("cita_id")
	}); err != nil {
		return err
	}

	// Track WhatsApp confirmation & 24h reminders on salud.agenda_citas when schema exists.
	type regRow struct {
		Reg *string `db:"reg"`
	}
	if check, err := db.SelectOne[regRow](ctx, `select to_regclass('salud.agenda_citas')::text as reg`); err == nil && check.Reg != nil && *check.Reg != "" {
		_, _ = db.Exec(ctx, `alter table salud.agenda_citas add column if not exists paciente_telefono varchar(32)`)
		_, _ = db.Exec(ctx, `alter table salud.agenda_citas add column if not exists paciente_email varchar(180)`)
		_, _ = db.Exec(ctx, `alter table salud.agenda_citas add column if not exists whatsapp_optin boolean not null default false`)
		_, _ = db.Exec(ctx, `alter table salud.agenda_citas add column if not exists confirmation_sent_at timestamptz`)
		_, _ = db.Exec(ctx, `alter table salud.agenda_citas add column if not exists reminder_24h_sent_at timestamptz`)
		_, _ = db.Exec(ctx, `alter table salud.agenda_citas add column if not exists patient_confirmed_at timestamptz`)
		_, _ = db.Exec(ctx, `create index if not exists idx_agenda_citas_reminder_24h on salud.agenda_citas (inicia_en) where reminder_24h_sent_at is null`)
	}

	_, _ = db.Exec(ctx, `do $$
	declare r record;
	begin
		for r in select rolname from pg_roles where rolname in ('omnia_app', 'omnia_clinical_app') loop
			execute format('grant select, insert, update, delete on table public.patient_whatsapp_consents to %I', r.rolname);
			execute format('grant usage, select on sequence public.patient_whatsapp_consents_id_seq to %I', r.rolname);
			execute format('grant select, insert, update, delete on table public.whatsapp_message_logs to %I', r.rolname);
			execute format('grant usage, select on sequence public.whatsapp_message_logs_id_seq to %I', r.rolname);
		end loop;
	end $$;`)

	return nil
}
