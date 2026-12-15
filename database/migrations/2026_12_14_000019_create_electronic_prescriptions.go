package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createElectronicPrescriptions(ctx context.Context) error {
	if err := schema.Create(ctx, "electronic_prescriptions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.BigInteger("paciente_id")
		table.BigInteger("encuentro_id").Nullable()
		table.BigInteger("doctor_user_id")
		table.String("folio").Unique()
		table.String("verification_code")
		table.String("clinic_name")
		table.String("patient_name")
		table.String("patient_phone").Nullable()
		table.String("doctor_name")
		table.String("doctor_cedula").Nullable()
		table.String("doctor_institution").Nullable()
		table.String("diagnostico_cie10").Nullable()
		table.Text("medicamentos_json")
		table.Text("indicaciones_generales").Nullable()
		table.String("status").Default("vigente") // vigente | surtida | cancelada
		table.String("signature_hash")
		table.Timestamp("expires_at")
		table.Timestamp("whatsapp_sent_at").Nullable()
		table.String("whatsapp_message_id").Nullable()
		table.Timestamps()

		table.Index("tenant_id", "paciente_id")
		table.Index("folio")
	}); err != nil {
		return err
	}

	_, _ = db.Exec(ctx, `do $$
	declare r record;
	begin
		for r in select rolname from pg_roles where rolname in ('omnia_app', 'omnia_clinical_app') loop
			execute format('grant select, insert, update, delete on table public.electronic_prescriptions to %I', r.rolname);
			execute format('grant usage, select on sequence public.electronic_prescriptions_id_seq to %I', r.rolname);
		end loop;
	end $$;`)

	return nil
}
