package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createSyncOutboxLog(ctx context.Context) error {
	stmts := []string{
		`create table if not exists public.sync_outbox_log (
			id bigserial primary key,
			tenant_id bigint not null,
			sede_id bigint null,
			device_id varchar(120) not null,
			user_id bigint not null,
			client_mutation_id uuid not null,
			entity_type varchar(40) not null,
			action varchar(24) not null,
			payload_json jsonb not null default '{}'::jsonb,
			created_at_client timestamptz not null,
			received_at timestamptz not null default now(),
			status varchar(24) not null default 'applied',
			server_entity_id bigint null,
			error_message text null,
			unique (tenant_id, client_mutation_id)
		)`,
		`create index if not exists idx_sync_outbox_tenant_cursor
			on public.sync_outbox_log (tenant_id, id asc)`,
		`create index if not exists idx_sync_outbox_tenant_status
			on public.sync_outbox_log (tenant_id, status, received_at desc)`,
		`alter table public.sync_outbox_log enable row level security`,
		`do $$
		begin
			if not exists (
				select 1 from pg_policies
				where schemaname = 'public' and tablename = 'sync_outbox_log' and policyname = 'sync_outbox_log_tenant_isolation'
			) then
				execute $pol$
					create policy sync_outbox_log_tenant_isolation
					on public.sync_outbox_log
					using (tenant_id = nullif(current_setting('app.current_tenant_id', true), '')::bigint)
					with check (tenant_id = nullif(current_setting('app.current_tenant_id', true), '')::bigint)
				$pol$;
			end if;
		end $$`,
	}
	for _, stmt := range stmts {
		if _, err := db.Exec(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}
