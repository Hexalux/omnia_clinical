package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createMedicalDirectoryProfiles(ctx context.Context) error {
	if err := schema.Create(ctx, "medical_directory_profiles", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.BigInteger("user_id")
		table.String("public_code").Unique()
		table.String("display_name")
		table.String("specialty")
		table.String("cedula").Nullable()
		table.String("city").Nullable()
		table.String("address").Nullable()
		table.String("consultation_price").Nullable()
		table.Text("bio").Nullable()
		table.Boolean("is_published").Default(false)
		table.String("consent_version").Default("dir-consent-v1")
		table.Timestamp("consent_accepted_at").Nullable()
		table.String("consent_ip").Nullable()
		table.Timestamp("consent_revoked_at").Nullable()
		table.Timestamps()

		table.Unique("tenant_id", "user_id")
		table.Index("is_published", "specialty")
		table.Index("city")
	}); err != nil {
		return err
	}

	_, _ = db.Exec(ctx, `do $$
	declare r record;
	begin
		for r in select rolname from pg_roles where rolname in ('omnia_app', 'omnia_clinical_app') loop
			execute format('grant select, insert, update, delete on table public.medical_directory_profiles to %I', r.rolname);
			execute format('grant usage, select on sequence public.medical_directory_profiles_id_seq to %I', r.rolname);
		end loop;
	end $$;`)

	return nil
}
