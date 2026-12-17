package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createHospitalDischargeNotesNOM004(ctx context.Context) error {
	if err := schema.Create(ctx, "hospital_discharge_notes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.BigInteger("paciente_id")
		table.BigInteger("admision_id").Nullable()
		table.BigInteger("author_user_id").Nullable()

		table.String("folio").Unique()
		table.String("clinica_nombre")
		table.String("clues").Nullable()
		table.String("paciente_nombre")
		table.String("medico_nombre")
		table.String("medico_cedula").Nullable()

		table.Timestamp("fecha_ingreso")
		table.Timestamp("fecha_egreso")
		table.String("motivo_egreso") // mejoria | maximo_beneficio | traslado | alta_voluntaria | defuncion
		table.String("diagnostico_ingreso_cie10").Nullable()
		table.String("diagnostico_final_cie10")

		table.Text("resumen_evolucion")
		table.Text("manejo_intrahospitalario")
		table.Text("problemas_pendientes").Nullable()
		table.Text("plan_egreso_tratamiento")
		table.Text("recomendaciones_vigilancia").Nullable()
		table.Text("pronostico")
		table.String("signature_hash")
		table.Timestamps()

		table.Index("tenant_id", "paciente_id")
		table.Index("tenant_id", "admision_id")
	}); err != nil {
		return err
	}

	_, _ = db.Exec(ctx, `do $$
	declare r record;
	begin
		for r in select rolname from pg_roles where rolname in ('omnia_app', 'omnia_clinical_app') loop
			execute format('grant select, insert, update, delete on table public.hospital_discharge_notes to %I', r.rolname);
			execute format('grant usage, select on sequence public.hospital_discharge_notes_id_seq to %I', r.rolname);
		end loop;
	end $$;`)

	return nil
}
