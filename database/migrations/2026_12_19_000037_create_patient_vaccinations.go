package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createPatientVaccinations(ctx context.Context) error {
	stmts := []string{
		`create table if not exists public.patient_vaccinations (
			id bigserial primary key,
			tenant_id bigint not null references public.tenants(id) on delete cascade,
			paciente_id bigint not null,
			vaccine_code varchar(40) not null,
			vaccine_name varchar(120) not null,
			dose_label varchar(40) not null,
			recommended_age varchar(60),
			applied_at date,
			lot_number varchar(80),
			expires_on date,
			site varchar(80),
			route varchar(40),
			next_dose_at date,
			status varchar(20) not null default 'applied',
			esavi_notes text,
			administered_by_user_id bigint,
			notes text,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now()
		)`,
		`create index if not exists idx_patient_vaccinations_tenant_paciente on public.patient_vaccinations (tenant_id, paciente_id, applied_at desc, id desc)`,
		`alter table public.patient_vaccinations enable row level security`,
		`drop policy if exists patient_vaccinations_tenant_isolation on public.patient_vaccinations`,
		`create policy patient_vaccinations_tenant_isolation on public.patient_vaccinations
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
				execute format('grant select, insert, update, delete on table public.patient_vaccinations to %I', r.rolname);
				execute format('grant usage, select on sequence public.patient_vaccinations_id_seq to %I', r.rolname);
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
