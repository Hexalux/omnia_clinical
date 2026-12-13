package migrations

import (
	"context"

	"go.laravel.com/db"
)

func alignAuditLogsColumns(ctx context.Context) error {
	type regRow struct {
		Reg *string `db:"reg"`
	}
	check, err := db.SelectOne[regRow](ctx, `select to_regclass('public.audit_logs')::text as reg`)
	if err != nil || check.Reg == nil || *check.Reg == "" {
		return nil
	}

	stmts := []string{
		`alter table public.audit_logs add column if not exists entity_type varchar(120)`,
		`alter table public.audit_logs add column if not exists entity_id varchar(120)`,
		`alter table public.audit_logs add column if not exists metadata_json text`,
	}
	for _, q := range stmts {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
