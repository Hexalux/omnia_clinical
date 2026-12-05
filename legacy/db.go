package legacy

import (
	"context"
	"strconv"

	"go.laravel.com/config"
	"go.laravel.com/db"

	"app/tenancy"
)

// Conn returns the platform/admin connection (`legacy_omnia`, owner role)
// used for cross-tenant Super-Admin views, backups, and DGIS catalog imports.
func Conn(ctx context.Context) context.Context {
	cfg := config.From(ctx)
	if _, ok := cfg.Database.Connections["legacy_omnia"]; ok {
		return db.Connection(ctx, "legacy_omnia")
	}
	return ctx
}

// TenantConn returns the strict non-superuser RLS connection (`legacy_omnia_rls`, role `omnia_app`)
// when configured, falling back to `legacy_omnia` only in environments without a separate RLS DSN.
func TenantConn(ctx context.Context) context.Context {
	cfg := config.From(ctx)
	if _, ok := cfg.Database.Connections["legacy_omnia_rls"]; ok {
		return db.Connection(ctx, "legacy_omnia_rls")
	}
	return Conn(ctx)
}

// WithTenantTx runs fn inside a PostgreSQL transaction on the strict RLS connection
// with SET LOCAL app.current_tenant_id (and app.tenant_bypass = 'off') so PostgreSQL
// enforces tenant isolation at the database engine level.
func WithTenantTx(ctx context.Context, tenantID int64, fn func(txCtx context.Context) error) error {
	if tenantID <= 0 {
		return tenancy.ErrInvalidTenant
	}
	return db.Transaction(TenantConn(ctx), func(txCtx context.Context) error {
		if _, err := db.Exec(txCtx, "select set_config('app.tenant_bypass', 'off', true)"); err != nil {
			return err
		}
		if _, err := db.Exec(txCtx, "select set_config(?, ?, true)", tenancy.TenantSessionVar, strconv.FormatInt(tenantID, 10)); err != nil {
			return err
		}
		return fn(txCtx)
	})
}

// SelectInTenant executes a read query strictly inside a tenant-scoped RLS transaction.
func SelectInTenant[T any](ctx context.Context, tenantID int64, query string, args ...any) ([]T, error) {
	var out []T
	err := WithTenantTx(ctx, tenantID, func(txCtx context.Context) error {
		var qerr error
		out, qerr = db.Select[T](txCtx, query, args...)
		return qerr
	})
	return out, err
}
