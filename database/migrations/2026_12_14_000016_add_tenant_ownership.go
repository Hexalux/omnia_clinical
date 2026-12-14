package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func addTenantOwnership(ctx context.Context) error {
	if _, err := db.Exec(ctx, `alter table public.tenants add column if not exists owner_user_id bigint references public.users(id) on delete restrict`); err != nil {
		return err
	}
	if _, err := db.Exec(ctx, `create index if not exists idx_tenants_owner_user_id on public.tenants (owner_user_id)`); err != nil {
		return err
	}

	// Backfill owner_user_id for existing tenants: prefer oldest active tenant_admin, fallback to oldest user in tenant.
	_, _ = db.Exec(ctx, `
		update public.tenants t
		set owner_user_id = sub.user_id,
		    updated_at = now()
		from (
			select distinct on (u.tenant_id)
				u.tenant_id,
				u.id as user_id
			from public.users u
			where u.tenant_id is not null
			order by
				u.tenant_id,
				case when lower(coalesce(u.role, '')) in ('tenant_admin', 'admin') then 0 else 1 end asc,
				coalesce(u.is_active, true) desc,
				u.id asc
		) sub
		where t.id = sub.tenant_id
		  and t.owner_user_id is null
	`)

	if err := schema.Create(ctx, "tenant_ownership_transfers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.BigInteger("from_user_id").Nullable()
		table.BigInteger("to_user_id")
		table.BigInteger("actor_user_id").Nullable()
		table.String("actor_type").Default("superadmin") // superadmin | owner | cli_recovery
		table.String("previous_owner_new_role").Default("medico")
		table.Text("reason")
		table.String("ip_address").Nullable()
		table.Timestamp("created_at")

		table.Index("tenant_id", "created_at")
	}); err != nil {
		return err
	}

	_, _ = db.Exec(ctx, `do $$
	declare r record;
	begin
		for r in select rolname from pg_roles where rolname in ('omnia_app', 'omnia_clinical_app') loop
			execute format('grant select, insert, update, delete on table public.tenant_ownership_transfers to %I', r.rolname);
			execute format('grant usage, select on sequence public.tenant_ownership_transfers_id_seq to %I', r.rolname);
		end loop;
	end $$;`)

	return nil
}
