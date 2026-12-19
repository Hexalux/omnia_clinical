package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createTenantAISettings(ctx context.Context) error {
	stmts := []string{
		`create table if not exists public.tenant_ai_settings (
			id bigserial primary key,
			tenant_id bigint not null unique references public.tenants(id) on delete cascade,
			provider varchar(20) not null default 'GEMINI',
			model varchar(80) not null default 'gemini-3.8-flash',
			key_source varchar(20) not null default 'byok',
			api_key_enc text,
			system_prompt text,
			enabled boolean not null default false,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now()
		)`,
		`alter table public.tenant_ai_settings enable row level security`,
		`drop policy if exists tenant_ai_settings_tenant_isolation on public.tenant_ai_settings`,
		`create policy tenant_ai_settings_tenant_isolation on public.tenant_ai_settings
			for all
			using (
				coalesce(current_setting('app.tenant_bypass', true), '') = 'on'
				or tenant_id = nullif(current_setting('app.current_tenant_id', true), '')::bigint
			)
			with check (
				coalesce(current_setting('app.tenant_bypass', true), '') = 'on'
				or tenant_id = nullif(current_setting('app.current_tenant_id', true), '')::bigint
			)`,
		`do $$
		declare r record;
		begin
			for r in select rolname from pg_roles where rolname in ('omnia_app', 'omnia_clinical_app') loop
				execute format('grant select, insert, update, delete on table public.tenant_ai_settings to %I', r.rolname);
				execute format('grant usage, select on sequence public.tenant_ai_settings_id_seq to %I', r.rolname);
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
