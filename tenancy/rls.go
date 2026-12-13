package tenancy

import (
	"context"
	"errors"
	"strconv"

	"go.laravel.com/db"

	"app/support"
)

const (
	TenantSessionVar  = "app.current_tenant_id"
	UserSessionVar    = "app.current_user_id"
	SupportSessionVar = "app.support_session_id"
	SupportModeVar    = "app.support_mode"
)

var ErrInvalidTenant = errors.New("tenancy: tenant ID must be positive")

// RunInTenant runs fn inside a transaction with PostgreSQL SET LOCAL variables
// so pooled connections never leak tenant, user, or support context across requests.
func RunInTenant(ctx context.Context, tenantID int64, userID *int64, fn func(ctx context.Context) error) error {
	if tenantID <= 0 {
		return ErrInvalidTenant
	}

	return db.Transaction(ctx, func(txCtx context.Context) error {
		if _, err := db.Exec(txCtx, "select set_config(?, ?, true)", TenantSessionVar, strconv.FormatInt(tenantID, 10)); err != nil {
			return err
		}

		userVal := ""
		if userID != nil && *userID > 0 {
			userVal = strconv.FormatInt(*userID, 10)
		}
		if _, err := db.Exec(txCtx, "select set_config(?, ?, true)", UserSessionVar, userVal); err != nil {
			return err
		}

		if active, ok := support.FromContext(ctx); ok {
			_, _ = db.Exec(txCtx, "select set_config(?, ?, true)", SupportSessionVar, strconv.FormatInt(active.SessionID, 10))
			_, _ = db.Exec(txCtx, "select set_config(?, ?, true)", SupportModeVar, active.Mode)
		}

		return fn(txCtx)
	})
}
