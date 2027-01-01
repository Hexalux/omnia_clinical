package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addTenantRetentionFields(ctx context.Context) error {
	stmts := []string{
		`alter table public.tenants
			add column if not exists deshabilitado_en timestamptz null,
			add column if not exists purgar_despues_de timestamptz null`,
		`create index if not exists idx_tenants_purgar_despues_de
			on public.tenants (is_active, purgar_despues_de)
			where is_active = false and purgar_despues_de is not null`,
	}
	for _, stmt := range stmts {
		if _, err := db.Exec(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}
