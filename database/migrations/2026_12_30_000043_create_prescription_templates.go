package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createPrescriptionTemplates(ctx context.Context) error {
	stmts := []string{
		`create table if not exists public.prescription_templates (
			id bigserial primary key,
			tenant_id bigint not null,
			name varchar(120) not null,
			paper_size varchar(24) not null default 'media_carta',
			preset_key varchar(32) not null default 'clasica',
			logo_url varchar(255) null,
			accent_color varchar(16) not null default '#0f766e',
			layout_json jsonb not null default '{}'::jsonb,
			is_default boolean not null default false,
			created_by bigint null,
			created_at timestamptz not null default now(),
			updated_at timestamptz not null default now()
		)`,
		`create index if not exists idx_prescription_templates_tenant
			on public.prescription_templates (tenant_id, is_default desc, id desc)`,
	}
	for _, stmt := range stmts {
		if _, err := db.Exec(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}
