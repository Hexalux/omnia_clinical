package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createMercadoPagoConnectionsAndTerminals(ctx context.Context) error {
	stmts := []string{
		`create table if not exists public.tenant_mercadopago_connections (
			id bigserial primary key,
			tenant_id bigint not null unique references public.tenants(id) on delete cascade,
			external_account_id varchar(80),
			environment varchar(20) not null default 'sandbox',
			access_token_enc text,
			refresh_token_enc text,
			scope varchar(200),
			expires_at timestamptz,
			status varchar(24) not null default 'connected',
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now()
		)`,

		`create table if not exists public.tenant_payment_terminals (
			id bigserial primary key,
			tenant_id bigint not null references public.tenants(id) on delete cascade,
			device_id varchar(120) not null,
			label varchar(120) not null,
			operating_mode varchar(24) not null default 'PDV',
			is_active boolean not null default true,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now(),
			unique (tenant_id, device_id)
		)`,
		`create index if not exists idx_tpt_tenant on public.tenant_payment_terminals (tenant_id)`,

		`create table if not exists public.mercadopago_payment_orders (
			id bigserial primary key,
			tenant_id bigint not null references public.tenants(id) on delete cascade,
			kind varchar(30) not null,
			external_reference varchar(120) not null unique,
			mp_resource_id varchar(120),
			amount_mxn numeric(10,2) not null default 0,
			status varchar(24) not null default 'pending',
			init_point text,
			terminal_device_id varchar(120),
			suscripcion_id bigint,
			plan_id bigint,
			ciclo varchar(20),
			months integer not null default 1,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now()
		)`,
		`create index if not exists idx_mp_orders_tenant on public.mercadopago_payment_orders (tenant_id, created_at desc)`,

		`do $$
		declare t text; r record;
		begin
			foreach t in array array['tenant_mercadopago_connections', 'tenant_payment_terminals', 'mercadopago_payment_orders'] loop
				execute format('alter table public.%I enable row level security', t);
				execute format('drop policy if exists %I on public.%I', t || '_tenant_isolation', t);
				execute format(
					'create policy %I on public.%I for all using (coalesce(current_setting(''app.tenant_bypass'', true), '''') = ''on'' or tenant_id = nullif(current_setting(''app.current_tenant_id'', true), '''')::bigint) with check (coalesce(current_setting(''app.tenant_bypass'', true), '''') = ''on'' or tenant_id = nullif(current_setting(''app.current_tenant_id'', true), '''')::bigint)',
					t || '_tenant_isolation', t
				);
				for r in select rolname from pg_roles where rolname in ('omnia_app', 'omnia_clinical_app') loop
					execute format('grant select, insert, update, delete on table public.%I to %I', t, r.rolname);
					execute format('grant usage, select on sequence public.%I_id_seq to %I', t, r.rolname);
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
