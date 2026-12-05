package tenancy

import (
	"context"
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/log"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type tenantContextKey struct{}

var errRollbackResponse = errors.New("tenancy: rollback transaction for server error response")

// FromContext returns the active tenant resolved by RequireTenant.
func FromContext(ctx context.Context) (models.Tenant, bool) {
	t, ok := ctx.Value(tenantContextKey{}).(models.Tenant)
	return t, ok
}

// WithTenant attaches tenant to ctx for downstream handlers and middleware.
func WithTenant(ctx context.Context, tenant models.Tenant) context.Context {
	return context.WithValue(ctx, tenantContextKey{}, tenant)
}

// RequireTenant enforces an active tenant on authenticated requests and wraps
// downstream handlers in a PostgreSQL transaction with SET LOCAL RLS variables.
type RequireTenant struct{}

func (RequireTenant) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil || user.TenantID == nil || *user.TenantID <= 0 {
		return web.Abort(http.StatusForbidden)
	}

	tenant, err := model.Find[models.Tenant](r, *user.TenantID)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusForbidden)
		}
		return web.Fail(err)
	}
	if tenant.IsDisabled() {
		return web.Abort(http.StatusForbidden)
	}

	var res *web.Response
	txErr := RunInTenant(r, tenant.ID, &user.ID, func(txCtx context.Context) error {
		scoped := context.WithValue(txCtx, tenantContextKey{}, tenant)
		scoped = log.With(scoped, "tenant_id", tenant.ID)
		res = next(r.WithContext(scoped))
		if res != nil && res.Status >= http.StatusInternalServerError {
			return errRollbackResponse
		}
		return nil
	})
	if txErr != nil && !errors.Is(txErr, errRollbackResponse) {
		return web.Fail(txErr)
	}

	return res
}
