package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createLabLoincCatalogAndResults(ctx context.Context) error {
	stmts := []string{
		`create table if not exists public.lab_analitos (
			id bigserial primary key,
			codigo_loinc varchar(32) not null unique,
			nombre_estandar varchar(180) not null,
			tipo_muestra varchar(80) not null default 'Suero',
			unidad_medida varchar(40) not null default '',
			tipo_resultado varchar(24) not null default 'NUMERICO',
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now()
		)`,
		`create table if not exists public.lab_analito_rangos (
			id bigserial primary key,
			analito_id bigint not null references public.lab_analitos(id) on delete cascade,
			tenant_id bigint null,
			sexo varchar(1) not null default 'A',
			edad_min_dias integer not null default 0,
			edad_max_dias integer not null default 36500,
			rango_min double precision not null,
			rango_max double precision not null,
			metodo varchar(160) not null default '',
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now()
		)`,
		`create unique index if not exists idx_lab_analito_rangos_global_uniq
			on public.lab_analito_rangos (analito_id, sexo, edad_min_dias, edad_max_dias)
			where tenant_id is null`,
		`create index if not exists idx_lab_analito_rangos_tenant
			on public.lab_analito_rangos (tenant_id, analito_id, sexo)`,
		`create table if not exists public.lab_estudios_catalogo (
			id bigserial primary key,
			tenant_id bigint null,
			codigo_interno varchar(40) not null,
			nombre_comercial varchar(180) not null,
			es_perfil boolean not null default false,
			indicaciones_paciente text not null default '',
			activo boolean not null default true,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now()
		)`,
		`create unique index if not exists idx_lab_estudios_catalogo_global_uniq
			on public.lab_estudios_catalogo (codigo_interno)
			where tenant_id is null`,
		`create index if not exists idx_lab_estudios_catalogo_tenant
			on public.lab_estudios_catalogo (tenant_id, codigo_interno)`,
		`create table if not exists public.lab_estudio_analitos (
			estudio_id bigint not null references public.lab_estudios_catalogo(id) on delete cascade,
			analito_id bigint not null references public.lab_analitos(id) on delete cascade,
			primary key (estudio_id, analito_id)
		)`,
		`create table if not exists public.lab_resultados_analitos (
			id bigserial primary key,
			tenant_id bigint not null,
			orden_id bigint not null,
			paciente_id bigint not null,
			analito_id bigint not null references public.lab_analitos(id),
			codigo_loinc varchar(32) not null,
			nombre_estandar varchar(180) not null,
			tipo_muestra varchar(80) not null default 'Suero',
			rango_min_aplicado double precision null,
			rango_max_aplicado double precision null,
			unidad_aplicada varchar(40) not null default '',
			metodo_utilizado varchar(160) not null default '',
			valor_numerico double precision null,
			valor_texto text null,
			fuera_de_rango varchar(16) not null default 'PENDIENTE',
			capturado_por bigint null,
			capturado_en timestamptz null,
			validado_por bigint null,
			validado_en timestamptz null,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now()
		)`,
		`create unique index if not exists idx_lab_resultados_orden_analito_uniq
			on public.lab_resultados_analitos (tenant_id, orden_id, analito_id)`,
		`create index if not exists idx_lab_resultados_paciente_loinc
			on public.lab_resultados_analitos (tenant_id, paciente_id, codigo_loinc, capturado_en desc)`,
	}

	for _, stmt := range stmts {
		if _, err := db.Exec(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}
