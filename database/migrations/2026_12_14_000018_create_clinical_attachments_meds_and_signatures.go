package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createClinicalAttachmentsMedsAndSignatures(ctx context.Context) error {
	if err := schema.Create(ctx, "patient_medications", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.BigInteger("paciente_id")
		table.String("nombre")
		table.String("dosis").Nullable()
		table.String("frecuencia").Nullable()
		table.String("via").Nullable()
		table.String("indicado_por").Nullable()
		table.Text("notas").Nullable()
		table.Boolean("activo").Default(true)
		table.BigInteger("created_by_user_id").Nullable()
		table.Timestamps()

		table.Index("tenant_id", "paciente_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "clinical_attachments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.BigInteger("paciente_id")
		table.BigInteger("encuentro_id").Nullable()
		table.BigInteger("lab_order_id").Nullable()
		table.BigInteger("consentimiento_id").Nullable()
		table.String("category").Default("clinical_photo") // clinical_photo | lab_own | lab_external | radiology_imaging | consent_scan | other
		table.String("title")
		table.String("original_filename")
		table.String("mime_type")
		table.BigInteger("size_bytes").Default(0)
		table.Text("storage_path")
		table.String("sha256")
		table.Text("notes").Nullable()
		table.BigInteger("uploaded_by_user_id").Nullable()
		table.Timestamps()

		table.Index("tenant_id", "paciente_id")
		table.Index("tenant_id", "lab_order_id")
		table.Index("tenant_id", "category")
	}); err != nil {
		return err
	}

	type regRow struct {
		Reg *string `db:"reg"`
	}
	if check, err := db.SelectOne[regRow](ctx, `select to_regclass('salud.pacientes')::text as reg`); err == nil && check.Reg != nil && *check.Reg != "" {
		_, _ = db.Exec(ctx, `alter table salud.pacientes add column if not exists contacto_emergencia_nombre varchar(160)`)
		_, _ = db.Exec(ctx, `alter table salud.pacientes add column if not exists contacto_emergencia_telefono varchar(32)`)
		_, _ = db.Exec(ctx, `alter table salud.pacientes add column if not exists contacto_emergencia_parentesco varchar(80)`)
	}
	if check, err := db.SelectOne[regRow](ctx, `select to_regclass('salud.signos_vitales')::text as reg`); err == nil && check.Reg != nil && *check.Reg != "" {
		_, _ = db.Exec(ctx, `alter table salud.signos_vitales add column if not exists spo2 integer`)
		_, _ = db.Exec(ctx, `alter table salud.signos_vitales add column if not exists imc numeric(5,2)`)
	}
	if check, err := db.SelectOne[regRow](ctx, `select to_regclass('salud.consentimientos')::text as reg`); err == nil && check.Reg != nil && *check.Reg != "" {
		_, _ = db.Exec(ctx, `alter table salud.consentimientos add column if not exists signature_type varchar(32) not null default 'electronic_hash'`)
		_, _ = db.Exec(ctx, `alter table salud.consentimientos add column if not exists signed_by_patient_name varchar(160)`)
		_, _ = db.Exec(ctx, `alter table salud.consentimientos add column if not exists signature_image_path text`)
		_, _ = db.Exec(ctx, `alter table salud.consentimientos add column if not exists signature_ip varchar(64)`)
	}

	_, _ = db.Exec(ctx, `do $$
	declare r record;
	begin
		for r in select rolname from pg_roles where rolname in ('omnia_app', 'omnia_clinical_app') loop
			execute format('grant select, insert, update, delete on table public.patient_medications to %I', r.rolname);
			execute format('grant usage, select on sequence public.patient_medications_id_seq to %I', r.rolname);
			execute format('grant select, insert, update, delete on table public.clinical_attachments to %I', r.rolname);
			execute format('grant usage, select on sequence public.clinical_attachments_id_seq to %I', r.rolname);
		end loop;
	end $$;`)

	return nil
}
