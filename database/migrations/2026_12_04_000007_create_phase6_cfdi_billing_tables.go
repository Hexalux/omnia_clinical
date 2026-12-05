package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPhase6CfdiBillingTables(ctx context.Context) error {
	if err := schema.Create(ctx, "fiscal_profiles", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.String("rfc")
		table.String("legal_name")
		table.String("tax_regime")
		table.String("postal_code")
		table.String("csd_no_certificado").Nullable()
		table.Text("csd_key_encrypted").Nullable()
		table.Text("csd_cer_pem").Nullable()
		table.String("pac_mode").Default("simulation")
		table.Timestamps()

		table.Unique("tenant_id")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "cfdi_invoices", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.String("serie").Default("A")
		table.Integer("folio")
		table.String("receptor_rfc")
		table.String("receptor_name")
		table.String("receptor_zip")
		table.String("receptor_regime")
		table.String("uso_cfdi")
		table.String("forma_pago").Default("01")
		table.String("metodo_pago").Default("PUE")
		table.BigInteger("subtotal_cents").Default(0)
		table.BigInteger("tax_cents").Default(0)
		table.BigInteger("total_cents").Default(0)
		table.String("status").Default("draft")
		table.String("uuid_sat").Nullable()
		table.Text("cadena_original").Nullable()
		table.Text("xml_content").Nullable()
		table.Timestamp("stamped_at").Nullable()
		table.Timestamps()

		table.Unique("tenant_id", "serie", "folio")
	})
}
