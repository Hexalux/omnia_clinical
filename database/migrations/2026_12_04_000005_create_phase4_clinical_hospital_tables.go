package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPhase4ClinicalHospitalTables(ctx context.Context) error {
	if err := schema.Create(ctx, "patients", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.String("full_name")
		table.Text("curp_encrypted").Nullable()
		table.String("birth_date").Nullable()
		table.String("sex").Nullable()
		table.String("phone").Nullable()
		table.Text("allergies").Nullable()
		table.Timestamps()

		table.Index("tenant_id", "full_name")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "clinical_notes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.ForeignID("patient_id").Constrained().CascadeOnDelete()
		table.BigInteger("author_user_id")
		table.String("note_type")
		table.Text("content")
		table.Integer("version").Default(1)
		table.BigInteger("amendment_of_id").Nullable()
		table.Timestamp("signed_at").Nullable()
		table.String("signature_hash").Nullable()
		table.Timestamps()

		table.Index("tenant_id", "patient_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "lab_orders", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.ForeignID("patient_id").Constrained().CascadeOnDelete()
		table.String("study_code")
		table.String("study_name")
		table.String("status").Default("ordered")
		table.Text("result_text").Nullable()
		table.Timestamp("validated_at").Nullable()
		table.Timestamps()

		table.Index("tenant_id", "patient_id")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "hospital_admissions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.ForeignID("patient_id").Constrained().CascadeOnDelete()
		table.String("bed_code")
		table.String("status").Default("admitted")
		table.Timestamp("admitted_at")
		table.Timestamp("discharged_at").Nullable()
		table.Text("diagnosis").Nullable()
		table.Timestamps()

		table.Index("tenant_id", "status")
	})
}
