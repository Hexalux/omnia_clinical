package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createSupportAccessTables(ctx context.Context) error {
	if err := schema.Create(ctx, "support_grants", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.BigInteger("granted_by_user_id")
		table.String("mode").Default("support_read") // support_read | support_write
		table.Integer("duration_hours").Default(4)
		table.String("ticket_ref").Nullable()
		table.Text("note").Nullable()
		table.Timestamp("expires_at")
		table.Timestamp("revoked_at").Nullable()
		table.BigInteger("revoked_by_user_id").Nullable()
		table.Timestamps()

		table.Index("tenant_id", "expires_at")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "support_sessions", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("grant_id")
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.BigInteger("support_user_id")
		table.String("mode").Default("support_read")
		table.Text("reason")
		table.Boolean("mfa_verified").Default(false)
		table.String("ip_address").Nullable()
		table.Text("user_agent").Nullable()
		table.Timestamp("started_at")
		table.Timestamp("last_activity_at")
		table.Timestamp("expires_at")
		table.Timestamp("ended_at").Nullable()
		table.String("end_reason").Nullable() // manual | revoked | expired | inactivity
		table.Timestamps()

		table.Index("tenant_id", "started_at")
		table.Index("support_user_id", "ended_at")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "support_patient_accesses", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("support_session_id").Constrained().CascadeOnDelete()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.BigInteger("support_user_id")
		table.BigInteger("paciente_id")
		table.Text("reason")
		table.String("ip_address").Nullable()
		table.Timestamp("accessed_at")
		table.Timestamps()

		table.Index("support_session_id", "paciente_id")
		table.Index("tenant_id", "accessed_at")
	}); err != nil {
		return err
	}

	// PostgreSQL-specific: add support_session_id to audit_logs, RLS verification helper, and grants.
	type regRow struct {
		Reg *string `db:"reg"`
	}
	if check, err := db.SelectOne[regRow](ctx, `select to_regclass('public.audit_logs')::text as reg`); err == nil && check.Reg != nil && *check.Reg != "" {
		_, _ = db.Exec(ctx, `alter table public.audit_logs add column if not exists support_session_id bigint`)
		_, _ = db.Exec(ctx, `create index if not exists idx_audit_logs_support_session on public.audit_logs (support_session_id)`)
	}

	// Double-barrier PostgreSQL helper function verifying active, unrevoked support consent.
	_, _ = db.Exec(ctx, `create or replace function public.omnia_has_active_support_grant(p_tenant_id bigint)
	returns boolean
	language sql
	stable
	as $$
		select exists (
			select 1
			from public.support_grants sg
			where sg.tenant_id = p_tenant_id
			  and sg.revoked_at is null
			  and sg.expires_at > now()
		);
	$$`)

	_, _ = db.Exec(ctx, `do $$
	declare r record;
	begin
		for r in select rolname from pg_roles where rolname in ('omnia_app', 'omnia_clinical_app') loop
			execute format('grant select, insert, update, delete on table public.support_grants to %I', r.rolname);
			execute format('grant usage, select on sequence public.support_grants_id_seq to %I', r.rolname);
			execute format('grant select, insert, update, delete on table public.support_sessions to %I', r.rolname);
			execute format('grant usage, select on sequence public.support_sessions_id_seq to %I', r.rolname);
			execute format('grant select, insert, update, delete on table public.support_patient_accesses to %I', r.rolname);
			execute format('grant usage, select on sequence public.support_patient_accesses_id_seq to %I', r.rolname);
			execute format('grant execute on function public.omnia_has_active_support_grant(bigint) to %I', r.rolname);
		end loop;
	end $$;`)

	return nil
}
