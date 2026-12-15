package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createSpecialtyRecords(ctx context.Context) error {
	if err := schema.Create(ctx, "specialty_clinical_records", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.BigInteger("paciente_id")
		table.BigInteger("encuentro_id").Nullable()
		table.BigInteger("author_user_id")
		table.String("specialty_key") // nutricion | odontologia | medicina_interna | fisioterapia
		table.String("norma_ref")
		table.String("diagnostico_cie10").Nullable()
		table.Text("payload_json")
		table.Text("summary").Nullable()
		table.String("signature_hash")
		table.Timestamps()

		table.Index("tenant_id", "paciente_id")
		table.Index("tenant_id", "specialty_key")
		table.Index("tenant_id", "created_at")
	}); err != nil {
		return err
	}

	_, _ = db.Exec(ctx, `do $$
	declare r record;
	begin
		for r in select rolname from pg_roles where rolname in ('omnia_app', 'omnia_clinical_app') loop
			execute format('grant select, insert, update, delete on table public.specialty_clinical_records to %I', r.rolname);
			execute format('grant usage, select on sequence public.specialty_clinical_records_id_seq to %I', r.rolname);
		end loop;
	end $$;`)

	return nil
}
