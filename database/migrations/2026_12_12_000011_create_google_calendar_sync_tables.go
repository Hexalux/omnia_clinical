package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createGoogleCalendarSyncTables(ctx context.Context) error {
	if err := schema.Create(ctx, "google_calendar_connections", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("google_email")
		table.String("calendar_id").Default("primary")
		table.Text("access_token_enc")
		table.Text("refresh_token_enc")
		table.Timestamp("token_expires_at").Nullable()
		table.Text("sync_token").Nullable()
		table.String("webhook_channel_id").Nullable()
		table.String("webhook_resource_id").Nullable()
		table.Timestamp("webhook_expires_at").Nullable()
		table.String("privacy_mode").Default("discreet")
		table.Boolean("sync_enabled").Default(true)
		table.Boolean("create_meet_links").Default(false)
		table.Timestamp("last_synced_at").Nullable()
		table.Text("last_sync_error").Nullable()
		table.Timestamps()

		table.Unique("tenant_id", "user_id")
		table.Index("webhook_channel_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "google_calendar_busy_slots", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("google_event_id")
		table.String("summary").Nullable()
		table.Timestamp("starts_at")
		table.Timestamp("ends_at")
		table.Boolean("all_day").Default(false)
		table.Timestamps()

		table.Unique("tenant_id", "user_id", "google_event_id")
		table.Index("tenant_id", "starts_at")
	}); err != nil {
		return err
	}

	// PostgreSQL-only: add Google Calendar tracking columns to salud.agenda_citas and grant to RLS app role.
	type regRow struct {
		Reg *string `db:"reg"`
	}
	check, err := db.SelectOne[regRow](ctx, `select to_regclass('salud.agenda_citas')::text as reg`)
	if err != nil || check.Reg == nil || *check.Reg == "" {
		return nil
	}

	stmts := []string{
		`alter table salud.agenda_citas add column if not exists google_event_id varchar(255)`,
		`alter table salud.agenda_citas add column if not exists google_calendar_id varchar(255)`,
		`alter table salud.agenda_citas add column if not exists google_meet_url text`,
		`alter table salud.agenda_citas add column if not exists google_synced_at timestamptz`,
		`create index if not exists idx_agenda_citas_google_event on salud.agenda_citas (tenant_id, google_event_id)`,
	}
	for _, q := range stmts {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}

	_, _ = db.Exec(ctx, `do $$
	declare r record;
	begin
		for r in select rolname from pg_roles where rolname in ('omnia_app', 'omnia_clinical_app') loop
			execute format('grant select, insert, update, delete on table public.google_calendar_connections to %I', r.rolname);
			execute format('grant usage, select on sequence public.google_calendar_connections_id_seq to %I', r.rolname);
			execute format('grant select, insert, update, delete on table public.google_calendar_busy_slots to %I', r.rolname);
			execute format('grant usage, select on sequence public.google_calendar_busy_slots_id_seq to %I', r.rolname);
		end loop;
	end $$;`)

	return nil
}
