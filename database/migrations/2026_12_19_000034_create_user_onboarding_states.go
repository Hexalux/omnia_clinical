package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createUserOnboardingStates(ctx context.Context) error {
	stmts := []string{
		`create table if not exists public.user_onboarding_states (
			id bigserial primary key,
			tenant_id bigint references public.tenants(id) on delete cascade,
			user_id bigint not null references public.users(id) on delete cascade,
			tour_key varchar(60) not null,
			current_step int not null default 0,
			completed_at timestamptz,
			dismissed_at timestamptz,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now(),
			unique (user_id, tour_key)
		)`,
		`create index if not exists idx_user_onboarding_states_tenant on public.user_onboarding_states (tenant_id)`,
		`alter table public.user_onboarding_states enable row level security`,
		`drop policy if exists user_onboarding_states_tenant_isolation on public.user_onboarding_states`,
		`create policy user_onboarding_states_tenant_isolation on public.user_onboarding_states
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
				execute format('grant select, insert, update, delete on table public.user_onboarding_states to %I', r.rolname);
				execute format('grant usage, select on sequence public.user_onboarding_states_id_seq to %I', r.rolname);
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
