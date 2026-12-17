package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createNOM004InformedConsents(ctx context.Context) error {
	if err := schema.Create(ctx, "informed_consents", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.BigInteger("paciente_id")
		table.BigInteger("author_user_id").Nullable()

		table.String("folio").Unique()
		table.String("template_key") // ingreso_hospitalario | cirugia_mayor | anestesia | salpingoclasia_vasectomia | donacion_trasplantes | investigacion_clinica | necropsia_hospitalaria | alto_riesgo | mutilacion | universal
		table.String("titulo")
		table.String("norma_ref").Default("NOM-004-SSA3-2012 (Numeral 10.1)")

		table.String("clinica_nombre")
		table.String("clues").Nullable()
		table.String("lugar_emision")

		table.String("paciente_nombre")
		table.String("paciente_fecha_nacimiento").Nullable()
		table.String("paciente_sexo").Nullable()

		table.String("medico_nombre")
		table.String("medico_cedula").Nullable()

		table.Text("acto_autorizado")
		table.Text("riesgos_esperados")
		table.Text("beneficios_esperados")
		table.Text("alternativas").Nullable()
		table.Text("clausula_contingencias")
		table.Text("notas_adicionales").Nullable()

		table.String("representante_legal_nombre").Nullable()
		table.String("representante_legal_parentesco").Nullable()
		table.String("testigo_1_nombre")
		table.String("testigo_2_nombre")

		table.String("estado").Default("borrador") // borrador | firma_paciente | firmado | revocado
		table.String("signed_by_name").Nullable()
		table.Text("signature_image_path").Nullable()
		table.String("signature_ip").Nullable()
		table.String("signature_hash").Nullable()
		table.Timestamp("firmado_en").Nullable()

		table.Timestamp("revocado_en").Nullable()
		table.String("revocado_por_nombre").Nullable()
		table.Text("revocacion_motivo").Nullable()
		table.String("revocacion_hash").Nullable()

		table.Timestamps()

		table.Index("tenant_id", "paciente_id")
		table.Index("tenant_id", "template_key")
		table.Index("tenant_id", "created_at")
	}); err != nil {
		return err
	}

	if _, err := db.Exec(ctx, `do $$
	declare r record;
	begin
		alter table public.informed_consents enable row level security;
		drop policy if exists informed_consents_tenant_isolation on public.informed_consents;
		create policy informed_consents_tenant_isolation on public.informed_consents
			for all
			using (
				coalesce(current_setting('app.tenant_bypass', true), '') = 'on'
				or tenant_id = nullif(current_setting('app.current_tenant_id', true), '')::bigint
			)
			with check (
				coalesce(current_setting('app.tenant_bypass', true), '') = 'on'
				or tenant_id = nullif(current_setting('app.current_tenant_id', true), '')::bigint
			);
		for r in select rolname from pg_roles where rolname in ('omnia_app', 'omnia_clinical_app') loop
			execute format('grant select, insert, update, delete on table public.informed_consents to %I', r.rolname);
			execute format('grant usage, select on sequence public.informed_consents_id_seq to %I', r.rolname);
		end loop;
	end $$;`); err != nil {
		return err
	}

	return nil
}
