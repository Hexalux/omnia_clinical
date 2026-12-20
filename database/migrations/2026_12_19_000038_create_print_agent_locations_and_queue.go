package migrations

import (
	"context"

	"go.laravel.com/config"
	"go.laravel.com/db"
)

func createPrintAgentLocationsAndQueue(ctx context.Context) error {
	// Add public_code to legacy public.sucursales when present (SUC-0001).
	legacyCtx := ctx
	if cfg := config.From(ctx); cfg != nil {
		if _, ok := cfg.Database.Connections["legacy_omnia"]; ok {
			legacyCtx = db.Connection(ctx, "legacy_omnia")
		}
	}
	type regRow struct {
		Reg *string `db:"reg"`
	}
	if check, err := db.SelectOne[regRow](legacyCtx, `select to_regclass('public.sucursales')::text as reg`); err == nil && check.Reg != nil && *check.Reg != "" {
		_, _ = db.Exec(legacyCtx, `alter table public.sucursales add column if not exists public_code varchar(32)`)
		_, _ = db.Exec(legacyCtx, `update public.sucursales set public_code = 'SUC-' || lpad(id::text, 4, '0') where public_code is null or public_code = ''`)
		_, _ = db.Exec(legacyCtx, `create unique index if not exists idx_sucursales_public_code on public.sucursales (public_code) where public_code is not null`)
	}

	stmts := []string{
		`create table if not exists public.clinic_locations (
			id bigserial primary key,
			tenant_id bigint not null references public.tenants(id) on delete cascade,
			sucursal_id bigint not null default 0,
			consultorio_id bigint,
			location_code varchar(40) not null,
			kind varchar(40) not null default 'consultorio',
			name varchar(120) not null,
			floor varchar(40),
			is_active boolean not null default true,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now(),
			unique (tenant_id, location_code)
		)`,
		`create index if not exists idx_clinic_locations_tenant_sucursal on public.clinic_locations (tenant_id, sucursal_id, kind)`,

		`create table if not exists public.print_agent_keys (
			id bigserial primary key,
			tenant_id bigint not null references public.tenants(id) on delete cascade,
			sucursal_id bigint not null,
			key_hash varchar(64) not null unique,
			key_enc text not null,
			last_rotated_at timestamptz not null default now(),
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now(),
			unique (tenant_id, sucursal_id)
		)`,

		`create table if not exists public.print_station_agents (
			id bigserial primary key,
			tenant_id bigint not null references public.tenants(id) on delete cascade,
			sucursal_id bigint not null,
			installation_id varchar(80) not null,
			name varchar(120) not null,
			platform varchar(40) not null default 'windows',
			version varchar(40) not null default '0.0.0',
			install_type varchar(40) not null default 'windows-exe',
			capabilities_json text not null default '{}',
			last_seen_at timestamptz,
			last_job_at timestamptz,
			revoked_at timestamptz,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now(),
			unique (tenant_id, sucursal_id, installation_id)
		)`,
		`create index if not exists idx_print_station_agents_tenant_sucursal on public.print_station_agents (tenant_id, sucursal_id, last_seen_at desc)`,

		`create table if not exists public.printers (
			id bigserial primary key,
			tenant_id bigint not null references public.tenants(id) on delete cascade,
			sucursal_id bigint not null default 0,
			location_id bigint references public.clinic_locations(id) on delete set null,
			assigned_agent_id bigint references public.print_station_agents(id) on delete set null,
			printer_code varchar(40) not null,
			name varchar(120) not null,
			connection_type varchar(20) not null default 'network',
			target_address varchar(200) not null,
			paper_format varchar(20) not null default '80mm',
			role varchar(32) not null default 'ambos',
			is_active boolean not null default true,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now(),
			unique (tenant_id, printer_code)
		)`,
		`create index if not exists idx_printers_tenant_location on public.printers (tenant_id, sucursal_id, location_id)`,

		`create table if not exists public.print_queue_jobs (
			id bigserial primary key,
			tenant_id bigint not null references public.tenants(id) on delete cascade,
			sucursal_id bigint not null default 0,
			location_id bigint references public.clinic_locations(id) on delete set null,
			printer_id bigint references public.printers(id) on delete set null,
			document_type varchar(40) not null default 'test',
			document_ref varchar(120),
			title varchar(160) not null,
			payload_text text not null default '',
			status varchar(20) not null default 'queued',
			attempts integer not null default 0,
			max_attempts integer not null default 3,
			last_error text,
			claimed_by_agent_id bigint references public.print_station_agents(id) on delete set null,
			claimed_at timestamptz,
			printed_at timestamptz,
			cancelled_at timestamptz,
			created_by_user_id bigint,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now()
		)`,
		`create index if not exists idx_print_queue_jobs_tenant_status on public.print_queue_jobs (tenant_id, sucursal_id, status, id desc)`,

		// Enable RLS across all printing tables.
		`alter table public.clinic_locations enable row level security`,
		`alter table public.print_agent_keys enable row level security`,
		`alter table public.print_station_agents enable row level security`,
		`alter table public.printers enable row level security`,
		`alter table public.print_queue_jobs enable row level security`,

		`drop policy if exists clinic_locations_tenant_isolation on public.clinic_locations`,
		`create policy clinic_locations_tenant_isolation on public.clinic_locations for all
			using (coalesce(current_setting('app.tenant_bypass', true), '') = 'on' or tenant_id = nullif(current_setting('app.current_tenant_id', true), '')::bigint)
			with check (coalesce(current_setting('app.tenant_bypass', true), '') = 'on' or tenant_id = nullif(current_setting('app.current_tenant_id', true), '')::bigint)`,

		`drop policy if exists print_agent_keys_tenant_isolation on public.print_agent_keys`,
		`create policy print_agent_keys_tenant_isolation on public.print_agent_keys for all
			using (coalesce(current_setting('app.tenant_bypass', true), '') = 'on' or tenant_id = nullif(current_setting('app.current_tenant_id', true), '')::bigint)
			with check (coalesce(current_setting('app.tenant_bypass', true), '') = 'on' or tenant_id = nullif(current_setting('app.current_tenant_id', true), '')::bigint)`,

		`drop policy if exists print_station_agents_tenant_isolation on public.print_station_agents`,
		`create policy print_station_agents_tenant_isolation on public.print_station_agents for all
			using (coalesce(current_setting('app.tenant_bypass', true), '') = 'on' or tenant_id = nullif(current_setting('app.current_tenant_id', true), '')::bigint)
			with check (coalesce(current_setting('app.tenant_bypass', true), '') = 'on' or tenant_id = nullif(current_setting('app.current_tenant_id', true), '')::bigint)`,

		`drop policy if exists printers_tenant_isolation on public.printers`,
		`create policy printers_tenant_isolation on public.printers for all
			using (coalesce(current_setting('app.tenant_bypass', true), '') = 'on' or tenant_id = nullif(current_setting('app.current_tenant_id', true), '')::bigint)
			with check (coalesce(current_setting('app.tenant_bypass', true), '') = 'on' or tenant_id = nullif(current_setting('app.current_tenant_id', true), '')::bigint)`,

		`drop policy if exists print_queue_jobs_tenant_isolation on public.print_queue_jobs`,
		`create policy print_queue_jobs_tenant_isolation on public.print_queue_jobs for all
			using (coalesce(current_setting('app.tenant_bypass', true), '') = 'on' or tenant_id = nullif(current_setting('app.current_tenant_id', true), '')::bigint)
			with check (coalesce(current_setting('app.tenant_bypass', true), '') = 'on' or tenant_id = nullif(current_setting('app.current_tenant_id', true), '')::bigint)`,

		`do $$
		declare r record;
		declare tbl text;
		begin
			for r in select rolname from pg_roles where rolname in ('omnia_app', 'omnia_clinical_app') loop
				foreach tbl in array array['clinic_locations','print_agent_keys','print_station_agents','printers','print_queue_jobs'] loop
					execute format('grant select, insert, update, delete on table public.%I to %I', tbl, r.rolname);
					execute format('grant usage, select on sequence public.%I to %I', tbl || '_id_seq', r.rolname);
				end loop;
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
