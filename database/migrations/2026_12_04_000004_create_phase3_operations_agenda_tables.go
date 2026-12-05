package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPhase3OperationsAgendaTables(ctx context.Context) error {
	if err := schema.Create(ctx, "branches", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("code")
		table.String("address").Nullable()
		table.String("phone").Nullable()
		table.Boolean("is_active").Default(true)
		table.Timestamps()

		table.Unique("tenant_id", "code")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "catalog_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.String("category")
		table.String("code")
		table.String("name")
		table.BigInteger("price_cents").Default(0)
		table.Boolean("is_active").Default(true)
		table.Timestamps()

		table.Unique("tenant_id", "code")
		table.Index("tenant_id", "category")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "appointments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.ForeignID("branch_id").Nullable().Constrained().NullOnDelete()
		table.String("patient_name")
		table.String("patient_phone").Nullable()
		table.BigInteger("doctor_user_id").Nullable()
		table.Timestamp("starts_at")
		table.Timestamp("ends_at")
		table.String("status").Default("scheduled")
		table.Text("reason").Nullable()
		table.Timestamps()

		table.Index("tenant_id", "starts_at")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "audit_logs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.BigInteger("user_id").Nullable()
		table.String("action")
		table.String("entity_type")
		table.String("entity_id").Nullable()
		table.Text("metadata_json").Nullable()
		table.String("ip_address").Nullable()
		table.Timestamps()

		table.Index("tenant_id", "action")
	})
}
