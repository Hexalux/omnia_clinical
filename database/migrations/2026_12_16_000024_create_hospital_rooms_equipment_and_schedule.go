package migrations

import (
	"context"
	"log/slog"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createHospitalRoomsEquipmentAndSchedule(ctx context.Context) error {
	if err := schema.Create(ctx, "hospital_rooms", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.String("codigo")
		table.String("nombre")
		table.String("piso_area").Default("Hospitalización")
		table.String("tipo").Default("individual") // individual | suite | compartida | uci | urgencias_observacion
		table.Integer("capacidad_camas").Default(1)
		table.Decimal("precio_habitacion_dia", 12, 2).Default(0)
		table.Decimal("precio_cama_dia", 12, 2).Default(0)
		table.Boolean("activo").Default(true)
		table.Timestamps()

		table.Index("tenant_id", "tipo")
		table.Unique("tenant_id", "codigo")
	}); err != nil {
		return err
	}

	type regRow struct {
		Reg *string `db:"reg"`
	}
	check, err := db.SelectOne[regRow](ctx, `select to_regclass('public.hospital_camas')::text as reg`)
	if err != nil {
		return err
	}
	if check.Reg == nil || *check.Reg == "" {
		slog.WarnContext(ctx, "migración 000024: public.hospital_camas no existe; se omiten room_id y precio_dia")
	} else {
		if _, err := db.Exec(ctx, `alter table public.hospital_camas add column if not exists room_id bigint`); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, `alter table public.hospital_camas add column if not exists precio_dia numeric(12,2) not null default 0`); err != nil {
			return err
		}
	}

	if err := schema.Create(ctx, "hospital_equipment", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.String("codigo")
		table.String("nombre")
		table.String("categoria").Default("monitoreo") // monitoreo | soporte_vital | infusion | oxigenoterapia | neonatal | diagnostico | otro
		table.Decimal("precio_hora", 12, 2).Default(0)
		table.Decimal("precio_dia", 12, 2).Default(0)
		table.String("estado").Default("disponible") // disponible | en_uso | mantenimiento | baja
		table.Boolean("activo").Default(true)
		table.Timestamps()

		table.Index("tenant_id", "estado")
		table.Unique("tenant_id", "codigo")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "hospital_admission_schedules", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.BigInteger("paciente_id")
		table.BigInteger("medico_user_id").Nullable()
		table.BigInteger("created_by_user_id").Nullable()
		table.BigInteger("room_id").Nullable()
		table.BigInteger("cama_id").Nullable()
		table.BigInteger("admision_id").Nullable()
		table.String("tipo_ingreso").Default("programado") // programado | imprevisto | urgencias
		table.Timestamp("fecha_programada")
		table.Text("diagnostico_ingreso")
		table.Text("notas_enfermeria").Nullable()
		table.String("estado").Default("programada") // programada | ingresada | cancelada
		table.Timestamps()

		table.Index("tenant_id", "fecha_programada")
		table.Index("tenant_id", "estado")
		table.Index("tenant_id", "paciente_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "hospital_admission_equipment_usages", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("tenant_id").Constrained().CascadeOnDelete()
		table.BigInteger("admision_id")
		table.BigInteger("paciente_id")
		table.BigInteger("equipment_id")
		table.BigInteger("registrado_por").Nullable()
		table.String("unidad_cobro").Default("dia") // hora | dia
		table.Decimal("cantidad", 10, 2).Default(1)
		table.Decimal("tarifa_unitaria", 12, 2).Default(0)
		table.Decimal("importe_total", 12, 2).Default(0)
		table.Timestamp("iniciado_en")
		table.Timestamp("finalizado_en").Nullable()
		table.Text("notas").Nullable()
		table.Boolean("cargado_en_cuenta").Default(false)
		table.Timestamps()

		table.Index("tenant_id", "admision_id")
		table.Index("tenant_id", "paciente_id")
	}); err != nil {
		return err
	}

	if _, err := db.Exec(ctx, `do $$
	declare r record;
	begin
		for r in select rolname from pg_roles where rolname in ('omnia_app', 'omnia_clinical_app') loop
			execute format('grant select, insert, update, delete on table public.hospital_rooms to %I', r.rolname);
			execute format('grant usage, select on sequence public.hospital_rooms_id_seq to %I', r.rolname);
			execute format('grant select, insert, update, delete on table public.hospital_equipment to %I', r.rolname);
			execute format('grant usage, select on sequence public.hospital_equipment_id_seq to %I', r.rolname);
			execute format('grant select, insert, update, delete on table public.hospital_admission_schedules to %I', r.rolname);
			execute format('grant usage, select on sequence public.hospital_admission_schedules_id_seq to %I', r.rolname);
			execute format('grant select, insert, update, delete on table public.hospital_admission_equipment_usages to %I', r.rolname);
			execute format('grant usage, select on sequence public.hospital_admission_equipment_usages_id_seq to %I', r.rolname);
		end loop;
	end $$;`); err != nil {
		return err
	}

	return nil
}
