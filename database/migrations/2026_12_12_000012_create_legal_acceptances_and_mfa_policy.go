package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createLegalAcceptancesAndMfaPolicy(ctx context.Context) error {
	if err := schema.Create(ctx, "legal_acceptances", func(table *schema.Blueprint) {
		table.ID()
		table.String("scope").Default("tenant") // "tenant" (multi-tenant) | "platform" (on-premise)
		table.BigInteger("tenant_id").Nullable()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("terms_version")
		table.String("privacy_version")
		table.String("deployment_mode").Default("saas")
		table.String("ip_address").Nullable()
		table.Text("user_agent").Nullable()
		table.Timestamp("accepted_at")
		table.Timestamps()

		table.Index("scope", "tenant_id")
		table.Index("user_id", "terms_version")
	}); err != nil {
		return err
	}

	// PostgreSQL-safe idempotent columns on tenants + RLS app role grants.
	type regRow struct {
		Reg *string `db:"reg"`
	}
	if check, err := db.SelectOne[regRow](ctx, `select to_regclass('public.tenants')::text as reg`); err == nil && check.Reg != nil && *check.Reg != "" {
		stmts := []string{
			`alter table public.tenants add column if not exists terms_accepted_at timestamptz`,
			`alter table public.tenants add column if not exists terms_version varchar(32)`,
			`alter table public.tenants add column if not exists require_2fa boolean not null default false`,
		}
		for _, q := range stmts {
			_, _ = db.Exec(ctx, q)
		}
		_, _ = db.Exec(ctx, `do $$
		declare r record;
		begin
			for r in select rolname from pg_roles where rolname in ('omnia_app', 'omnia_clinical_app') loop
				execute format('grant select, insert, update, delete on table public.legal_acceptances to %I', r.rolname);
				execute format('grant usage, select on sequence public.legal_acceptances_id_seq to %I', r.rolname);
			end loop;
		end $$;`)
	}

	return nil
}
