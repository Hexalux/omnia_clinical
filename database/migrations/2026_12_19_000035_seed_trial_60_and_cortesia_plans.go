package migrations

import (
	"context"
	"fmt"

	"go.laravel.com/config"
	"go.laravel.com/db"
)

func seedTrial60AndCortesiaPlans(ctx context.Context) error {
	targetCtx := ctx
	if cfg := config.From(ctx); cfg != nil {
		if _, ok := cfg.Database.Connections["legacy_omnia"]; ok {
			targetCtx = db.Connection(ctx, "legacy_omnia")
		}
	}
	return SeedTrial60AndCortesiaPlans(targetCtx)
}

// SeedTrial60AndCortesiaPlans idempotently seeds the 60-day free trial and
// internal courtesy ($0 MXN) plans along with their modulo_plan mappings.
func SeedTrial60AndCortesiaPlans(targetCtx context.Context) error {
	type regRow struct {
		Reg *string `db:"reg"`
	}
	check, err := db.SelectOne[regRow](targetCtx, `select to_regclass('public.planes')::text as reg`)
	if err != nil {
		return fmt.Errorf("probe public.planes: %w", err)
	}
	if check.Reg == nil || *check.Reg == "" {
		return nil
	}

	stmts := []string{
		`insert into public.planes (
			nombre, slug, descripcion, precio,
			limite_usuarios, limite_medicos, limite_consultorios,
			limite_camas, limite_camas_urgencias, limite_quirofanos,
			limite_storage_mb, deployment_mode, is_active, created_at, updated_at
		) values (
			'Prueba Gratuita 60 días',
			'prueba-gratuita-60',
			'Evaluación sin costo durante 60 días con experiencia Consultorio Integral: hasta 5 usuarios activos, médicos ilimitados, 1 consultorio, 5 GB adjuntos, ECE NOM-004/024, agenda, farmacia FEFO, CFDI 4.0, WhatsApp y Mercado Pago.',
			0.00,
			5, null, 1,
			0, 0, 0,
			5120, 'saas', true, now(), now()
		)
		on conflict (slug) do update set
			nombre = excluded.nombre,
			precio = excluded.precio,
			limite_storage_mb = excluded.limite_storage_mb,
			is_active = true,
			updated_at = now()`,

		`insert into public.planes (
			nombre, slug, descripcion, precio,
			limite_usuarios, limite_medicos, limite_consultorios,
			limite_camas, limite_camas_urgencias, limite_quirofanos,
			limite_storage_mb, deployment_mode, is_active, created_at, updated_at
		) values (
			'Cortesía',
			'cortesia',
			'Plan interno de cortesía ($0 MXN) con todos los módulos clínicos y administrativos habilitados, médicos ilimitados y vigencia controlada manualmente por Super-Admin.',
			0.00,
			50, null, 20,
			30, 10, 4,
			102400, 'saas', true, now(), now()
		)
		on conflict (slug) do update set
			nombre = excluded.nombre,
			precio = excluded.precio,
			limite_storage_mb = excluded.limite_storage_mb,
			is_active = true,
			updated_at = now()`,

		// Prueba Gratuita 60 días: full Consultorio Integral modules.
		`insert into public.modulo_plan (plan_id, modulo_id, created_at, updated_at)
		 select p.id, m.id, now(), now()
		 from public.planes p
		 join public.modulos m on m.slug in ('agenda', 'salud', 'diagnostico', 'farmacia', 'facturacion', 'integracion', 'gobierno')
		 where p.slug = 'prueba-gratuita-60'
		   and not exists (
		     select 1 from public.modulo_plan mp where mp.plan_id = p.id and mp.modulo_id = m.id
		   )`,

		// Cortesía: all available modules.
		`insert into public.modulo_plan (plan_id, modulo_id, created_at, updated_at)
		 select p.id, m.id, now(), now()
		 from public.planes p
		 cross join public.modulos m
		 where p.slug = 'cortesia'
		   and not exists (
		     select 1 from public.modulo_plan mp where mp.plan_id = p.id and mp.modulo_id = m.id
		   )`,
	}

	for _, q := range stmts {
		if _, err := db.Exec(targetCtx, q); err != nil {
			return err
		}
	}
	return nil
}
