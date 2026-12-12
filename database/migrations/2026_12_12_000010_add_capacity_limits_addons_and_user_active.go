package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addCapacityLimitsAddonsAndUserActive(ctx context.Context) error {
	// Always add is_active to users (idempotent in PostgreSQL).
	_, _ = db.Exec(ctx, `alter table public.users add column if not exists is_active boolean not null default true`)

	type regRow struct {
		Reg *string `db:"reg"`
	}
	check, err := db.SelectOne[regRow](ctx, `select to_regclass('public.planes')::text as reg`)
	if err != nil || check.Reg == nil || *check.Reg == "" {
		return nil
	}

	stmts := []string{
		`alter table public.planes add column if not exists limite_camas integer`,
		`alter table public.planes add column if not exists limite_camas_urgencias integer`,
		`alter table public.planes add column if not exists limite_quirofanos integer`,
		`alter table public.planes add column if not exists deployment_mode varchar(24) not null default 'saas'`,
		`create table if not exists public.tenant_addons (
			id bigserial primary key,
			tenant_id bigint not null references public.tenants(id) on delete cascade,
			addon_type varchar(40) not null,
			quantity integer not null default 1,
			precio numeric(10,2) not null default 0,
			is_active boolean not null default true,
			expires_at date,
			created_at timestamp(0) without time zone default now(),
			updated_at timestamp(0) without time zone default now()
		)`,
		`create index if not exists idx_tenant_addons_tenant on public.tenant_addons (tenant_id, addon_type)`,
	}
	for _, q := range stmts {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}

	// Optional column on salud.camas for distinguishing Hospitalización vs Urgencias Adultos/Pediatría
	if camasCheck, err := db.SelectOne[regRow](ctx, `select to_regclass('salud.camas')::text as reg`); err == nil && camasCheck.Reg != nil && *camasCheck.Reg != "" {
		_, _ = db.Exec(ctx, `alter table salud.camas add column if not exists tipo_cama varchar(32) not null default 'hospitalizacion'`)
	}

	// Grant permissions on new table to RLS app role if present
	_, _ = db.Exec(ctx, `do $$
	declare r record;
	begin
		for r in select rolname from pg_roles where rolname in ('omnia_app', 'omnia_clinical_app') loop
			execute format('grant select, insert, update, delete on table public.tenant_addons to %I', r.rolname);
			execute format('grant usage, select on sequence public.tenant_addons_id_seq to %I', r.rolname);
		end loop;
	end $$;`)

	// Update preset commercial plans with approved capacity limits
	updates := []string{
		`update public.planes
		 set limite_usuarios = 3, limite_medicos = 2, limite_consultorios = 1,
		     limite_camas = 0, limite_camas_urgencias = 0, limite_quirofanos = 0,
		     deployment_mode = 'saas',
		     descripcion = 'Hasta 3 usuarios activos, 2 médicos, 1 consultorio, expediente clínico, agenda y caja.',
		     updated_at = now()
		 where slug = 'consultorio-esencial'`,
		`update public.planes
		 set limite_usuarios = 5, limite_medicos = 3, limite_consultorios = 1,
		     limite_camas = 0, limite_camas_urgencias = 0, limite_quirofanos = 0,
		     deployment_mode = 'saas',
		     descripcion = 'Hasta 5 usuarios activos, 3 médicos, 1 consultorio con expediente, agenda, caja, farmacia, CFDI 4.0 e interoperabilidad.',
		     updated_at = now()
		 where slug = 'consultorio-integral'`,
		`update public.planes
		 set limite_usuarios = 20, limite_medicos = null, limite_consultorios = 10,
		     limite_camas = 0, limite_camas_urgencias = 0, limite_quirofanos = 0,
		     deployment_mode = 'saas',
		     descripcion = 'Hasta 20 usuarios activos, 10 consultorios, laboratorio e imagenología, RRHH, nómina y respaldo. Compatible con add-ons de camas y quirófanos.',
		     updated_at = now()
		 where slug = 'clinica'`,
		`update public.planes
		 set limite_usuarios = 50, limite_medicos = null, limite_consultorios = 20,
		     limite_camas = 30, limite_camas_urgencias = 10, limite_quirofanos = 4,
		     deployment_mode = 'saas',
		     descripcion = 'Todos los 14 módulos: 50 usuarios, 20 consultorios, 30 camas de hospitalización, 10 camas de urgencias (adultos y pediatría) y 4 quirófanos.',
		     updated_at = now()
		 where slug = 'hospital-completo'`,
		`insert into public.planes
		 (slug, nombre, descripcion, precio, limite_medicos, limite_consultorios, limite_usuarios,
		  limite_camas, limite_camas_urgencias, limite_quirofanos, deployment_mode, is_active, created_at, updated_at)
		 select 'corporativo-on-premise', 'Corporativo On-Premise',
		        'Despliegue dedicado en servidores propios del hospital o nube privada. Usuarios, médicos, consultorios, camas, urgencias y quirófanos configurables por contrato.',
		        null, null, null, 0, null, null, null, 'on_premise', true, now(), now()
		 where not exists (select 1 from public.planes where slug = 'corporativo-on-premise')`,
		`insert into public.modulo_plan (plan_id, modulo_id, created_at, updated_at)
		 select p.id, m.id, now(), now()
		 from public.planes p
		 cross join public.modulos m
		 where p.slug = 'corporativo-on-premise'
		   and not exists (
		     select 1 from public.modulo_plan mp where mp.plan_id = p.id and mp.modulo_id = m.id
		   )`,
	}
	for _, q := range updates {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}

	return nil
}
