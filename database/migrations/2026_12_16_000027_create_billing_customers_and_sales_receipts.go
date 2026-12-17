package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createBillingCustomersAndSalesReceipts(ctx context.Context) error {
	if err := schema.Create(ctx, "billing_customers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.BigInteger("paciente_id").Nullable()
		table.String("razon_social")
		table.String("rfc")
		table.String("regimen_fiscal").Nullable()
		table.String("codigo_postal").Nullable()
		table.String("uso_cfdi").Default("G03")
		table.String("email").Nullable()
		table.String("telefono").Nullable()
		table.Timestamps()

		table.Index("tenant_id", "rfc")
		table.Index("tenant_id", "paciente_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "tenant_social_profiles", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Unique().Constrained().CascadeOnDelete()
		table.String("facebook").Nullable()
		table.String("instagram").Nullable()
		table.String("tiktok").Nullable()
		table.String("whatsapp").Nullable()
		table.String("website").Nullable()
		table.String("mensaje_pie").Default("¡Gracias por su compra!")
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "sales_receipts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.BigInteger("sucursal_id").Nullable()
		table.BigInteger("paciente_id").Nullable()
		table.BigInteger("billing_customer_id").Nullable()
		table.BigInteger("created_by_user_id").Nullable()

		table.String("folio").Unique()
		table.String("clinica_nombre")
		table.String("sucursal_direccion").Nullable()
		table.String("sucursal_telefono").Nullable()
		table.String("cliente_nombre").Default("Público en General")
		table.Boolean("requiere_factura").Default(false)
		table.String("metodo_pago").Default("efectivo")
		table.String("estado").Default("pagada")
		table.Decimal("subtotal", 12, 2).Default(0)
		table.Decimal("iva", 12, 2).Default(0)
		table.Decimal("total", 12, 2).Default(0)
		table.Text("items_json")
		table.Text("redes_sociales_json").Nullable()
		table.Text("notas").Nullable()
		table.Timestamps()

		table.Index("tenant_id", "paciente_id")
		table.Index("tenant_id", "created_at")
	}); err != nil {
		return err
	}

	_, _ = db.Exec(ctx, `do $$
	declare r record;
		t text;
	begin
		foreach t in array array['billing_customers', 'tenant_social_profiles', 'sales_receipts'] loop
			execute format('alter table public.%I enable row level security', t);
			execute format('drop policy if exists %I on public.%I', t || '_tenant_isolation', t);
			execute format($p$create policy %I on public.%I
				for all
				using (
					coalesce(current_setting('app.tenant_bypass', true), '') = 'on'
					or tenant_id = nullif(current_setting('app.current_tenant_id', true), '')::bigint
				)
				with check (
					coalesce(current_setting('app.tenant_bypass', true), '') = 'on'
					or tenant_id = nullif(current_setting('app.current_tenant_id', true), '')::bigint
				)$p$, t || '_tenant_isolation', t);
		end loop;
		for r in select rolname from pg_roles where rolname in ('omnia_app', 'omnia_clinical_app') loop
			execute format('grant select, insert, update, delete on table public.billing_customers to %I', r.rolname);
			execute format('grant usage, select on sequence public.billing_customers_id_seq to %I', r.rolname);
			execute format('grant select, insert, update, delete on table public.tenant_social_profiles to %I', r.rolname);
			execute format('grant usage, select on sequence public.tenant_social_profiles_id_seq to %I', r.rolname);
			execute format('grant select, insert, update, delete on table public.sales_receipts to %I', r.rolname);
			execute format('grant usage, select on sequence public.sales_receipts_id_seq to %I', r.rolname);
		end loop;
	end $$;`)

	return nil
}
