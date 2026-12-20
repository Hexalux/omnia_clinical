package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createPlatformIntegrationSettings(ctx context.Context) error {
	stmts := []string{
		`create table if not exists public.platform_integration_settings (
			setting_key varchar(80) primary key,
			value_text text,
			value_enc text,
			is_secret boolean not null default false,
			updated_by bigint,
			updated_at timestamptz not null default now()
		)`,
		`do $$
		declare r record;
		begin
			for r in select rolname from pg_roles where rolname in ('omnia_app', 'omnia_clinical_app') loop
				execute format('grant select, insert, update, delete on table public.platform_integration_settings to %I', r.rolname);
			end loop;
		end $$;`,
	}

	for _, q := range stmts {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
