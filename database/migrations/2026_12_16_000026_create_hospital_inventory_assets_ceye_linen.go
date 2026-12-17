package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createHospitalInventoryAssetsCEYELinen(ctx context.Context) error {
	if err := schema.Create(ctx, "hospital_assets", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.String("codigo_activo")
		table.String("numero_serie").Nullable()
		table.String("nombre")
		table.String("categoria").Default("equipo_biomedico") // equipo_biomedico | maquina | cama | camilla | colchon | instrumental_menor | mobiliario
		table.String("marca").Nullable()
		table.String("modelo").Nullable()
		table.String("ubicacion").Default("Almacén Central")
		table.String("resguardo_persona").Nullable()
		table.String("estado").Default("disponible") // disponible | en_uso | mantenimiento | sanitizacion | baja
		table.Decimal("tarifa_hora", 12, 2).Default(0)
		table.Decimal("tarifa_dia", 12, 2).Default(0)
		table.String("ultimo_mantenimiento").Nullable()
		table.String("proximo_mantenimiento").Nullable()
		table.String("vida_util_hasta").Nullable()
		table.Text("notas").Nullable()
		table.Timestamps()

		table.Unique("tenant_id", "codigo_activo")
		table.Index("tenant_id", "categoria")
		table.Index("tenant_id", "estado")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "ceye_instrument_trays", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.String("codigo")
		table.String("nombre")
		table.String("especialidad").Default("Cirugía General")
		table.Integer("piezas_totales").Default(1)
		table.Integer("piezas_verificadas").Default(1)
		table.String("estado").Default("esteril_disponible") // esteril_disponible | en_quirofano | sucio_recepcion | en_esterilizacion | incompleto
		table.String("lote_autoclave").Nullable()
		table.Timestamp("esterilizado_en").Nullable()
		table.String("vigencia_esterilidad").Nullable()
		table.String("ubicacion_actual").Default("CEyE")
		table.Text("notas").Nullable()
		table.Timestamps()

		table.Unique("tenant_id", "codigo")
		table.Index("tenant_id", "estado")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "hospital_linen_stocks", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.String("codigo")
		table.String("nombre")
		table.String("tipo").Default("sabana") // sabana | funda | cobertor | bata_paciente | campo_quirurgico | toalla | otro
		table.Integer("qty_limpio_almacen").Default(0)
		table.Integer("qty_en_habitaciones").Default(0)
		table.Integer("qty_sucio_lavanderia").Default(0)
		table.Integer("qty_merma_baja").Default(0)
		table.Integer("stock_minimo").Default(10)
		table.Text("notas").Nullable()
		table.Timestamps()

		table.Unique("tenant_id", "codigo")
		table.Index("tenant_id", "tipo")
	}); err != nil {
		return err
	}

	_, _ = db.Exec(ctx, `do $$
	declare r record;
		t text;
	begin
		foreach t in array array['hospital_assets', 'ceye_instrument_trays', 'hospital_linen_stocks'] loop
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
			execute format('grant select, insert, update, delete on table public.hospital_assets to %I', r.rolname);
			execute format('grant usage, select on sequence public.hospital_assets_id_seq to %I', r.rolname);
			execute format('grant select, insert, update, delete on table public.ceye_instrument_trays to %I', r.rolname);
			execute format('grant usage, select on sequence public.ceye_instrument_trays_id_seq to %I', r.rolname);
			execute format('grant select, insert, update, delete on table public.hospital_linen_stocks to %I', r.rolname);
			execute format('grant usage, select on sequence public.hospital_linen_stocks_id_seq to %I', r.rolname);
		end loop;
	end $$;`)

	return nil
}
