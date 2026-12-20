package migrations

import (
	"context"
	"fmt"

	"go.laravel.com/config"
	"go.laravel.com/db"
)

func createSuscripcionPagosAndGraceDays(ctx context.Context) error {
	targetCtx := ctx
	if cfg := config.From(ctx); cfg != nil {
		if _, ok := cfg.Database.Connections["legacy_omnia"]; ok {
			targetCtx = db.Connection(ctx, "legacy_omnia")
		}
	}

	type regRow struct {
		Reg *string `db:"reg"`
	}
	check, err := db.SelectOne[regRow](targetCtx, `select to_regclass('public.suscripciones')::text as reg`)
	if err != nil {
		return fmt.Errorf("probe public.suscripciones: %w", err)
	}
	if check.Reg == nil || *check.Reg == "" {
		return nil
	}

	stmts := []string{
		`alter table public.suscripciones add column if not exists dias_gracia integer not null default 10`,
		`create table if not exists public.suscripcion_pagos (
			id bigserial primary key,
			tenant_id bigint not null references public.tenants(id) on delete cascade,
			suscripcion_id bigint not null references public.suscripciones(id) on delete cascade,
			monto_mxn numeric(10,2) not null default 0,
			meses integer not null default 1,
			fecha_fin_antes date,
			fecha_fin_despues date not null,
			metodo varchar(30) not null default 'transferencia',
			referencia varchar(120),
			notas text,
			registrado_por bigint,
			created_at timestamptz not null default now()
		)`,
		`create index if not exists idx_suscripcion_pagos_tenant_created on public.suscripcion_pagos (tenant_id, created_at desc)`,
		`create index if not exists idx_suscripcion_pagos_sub_created on public.suscripcion_pagos (suscripcion_id, created_at desc)`,
		`do $$
		declare r record;
		begin
			for r in select rolname from pg_roles where rolname in ('omnia_app', 'omnia_clinical_app') loop
				execute format('grant select, insert, update, delete on table public.suscripcion_pagos to %I', r.rolname);
				execute format('grant usage, select on sequence public.suscripcion_pagos_id_seq to %I', r.rolname);
			end loop;
		end $$;`,
	}

	for _, q := range stmts {
		if _, err := db.Exec(targetCtx, q); err != nil {
			return err
		}
	}
	return nil
}
