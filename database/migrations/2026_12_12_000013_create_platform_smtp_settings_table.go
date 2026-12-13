package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createPlatformSmtpSettingsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "platform_smtp_settings", func(table *schema.Blueprint) {
		table.ID()
		table.String("host").Default("")
		table.Integer("port").Default(587)
		table.String("encryption").Default("tls") // tls (STARTTLS) | ssl (TLS implícito) | none
		table.String("username").Nullable()
		table.Text("password_enc").Nullable()
		table.String("from_address").Nullable()
		table.String("from_name").Nullable()
		table.Boolean("is_active").Default(false)
		table.Timestamp("last_verified_at").Nullable()
		table.String("last_verify_status").Nullable()
		table.Text("last_verify_message").Nullable()
		table.BigInteger("updated_by").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	_, _ = db.Exec(ctx, `do $$
	declare r record;
	begin
		for r in select rolname from pg_roles where rolname in ('omnia_app', 'omnia_clinical_app') loop
			execute format('grant select, insert, update, delete on table public.platform_smtp_settings to %I', r.rolname);
			execute format('grant usage, select on sequence public.platform_smtp_settings_id_seq to %I', r.rolname);
		end loop;
	end $$;`)

	return nil
}
