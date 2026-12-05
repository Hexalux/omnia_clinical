package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPhase5PharmacyPosRrhhTables(ctx context.Context) error {
	if err := schema.Create(ctx, "pharmacy_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.String("sku")
		table.String("name")
		table.String("lot_number").Nullable()
		table.String("expires_on").Nullable()
		table.BigInteger("unit_price_cents").Default(0)
		table.Boolean("is_active").Default(true)
		table.Timestamps()

		table.Unique("tenant_id", "sku")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "pharmacy_ledgers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.BigInteger("item_id")
		table.BigInteger("user_id")
		table.String("movement_type")
		table.BigInteger("quantity_delta")
		table.BigInteger("balance_after")
		table.String("reference").Nullable()
		table.String("entry_hash")
		table.Timestamps()

		table.Index("tenant_id", "item_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "pos_sales", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.BigInteger("cashier_user_id")
		table.String("patient_name")
		table.String("payment_method")
		table.BigInteger("subtotal_cents").Default(0)
		table.BigInteger("tax_cents").Default(0)
		table.BigInteger("total_cents").Default(0)
		table.String("status").Default("paid")
		table.Timestamps()

		table.Index("tenant_id", "status")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "employees", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.String("full_name")
		table.String("role_title")
		table.Text("rfc_encrypted").Nullable()
		table.Text("nss_encrypted").Nullable()
		table.BigInteger("daily_salary_cents").Default(0)
		table.Boolean("is_active").Default(true)
		table.Timestamps()

		table.Index("tenant_id")
	})
}
