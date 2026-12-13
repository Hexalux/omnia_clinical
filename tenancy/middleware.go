package tenancy

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/log"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/support"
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
	if user == nil {
		return web.Abort(http.StatusForbidden)
	}

	var activeSupport *support.ActiveContext
	var targetTenantID int64
	if user.TenantID != nil {
		targetTenantID = *user.TenantID
	}

	// Check for an active customer-authorized support session on EVERY request.
	if rawSID := r.Session().Get(support.SessionKey); rawSID != nil {
		var sid int64
		switch v := rawSID.(type) {
		case int64:
			sid = v
		case int:
			sid = int64(v)
		case float64:
			sid = int64(v)
		case string:
			sid, _ = strconv.ParseInt(v, 10, 64)
		}
		if sid > 0 {
			act, serr := support.ValidateActiveSession(r, sid, user.ID)
			if serr != nil || act == nil {
				r.Session().Forget(support.SessionKey)
				inertia.Flash(r, "toast", "La sesión de soporte finalizó (revocada, expirada o inactiva).")
				return web.Redirect("/admin")
			}
			if blocked, reason := support.IsBlockedRoute(r.Method, r.URL.Path, act.Mode); blocked {
				if r.Header.Get("X-Inertia") != "" {
					inertia.Flash(r, "toast", reason)
					return web.Redirect("/dashboard")
				}
				return web.Abort(http.StatusForbidden)
			}
			activeSupport = act
			targetTenantID = act.TenantID
		}
	}

	if targetTenantID <= 0 {
		return web.Abort(http.StatusForbidden)
	}

	tenant, err := model.Find[models.Tenant](r, targetTenantID)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusForbidden)
		}
		return web.Fail(err)
	}
	if tenant.IsDisabled() {
		return web.Abort(http.StatusForbidden)
	}

	baseCtx := r.Context()
	if activeSupport != nil {
		baseCtx = support.WithContext(baseCtx, activeSupport)
	}

	var res *web.Response
	txErr := RunInTenant(baseCtx, tenant.ID, &user.ID, func(txCtx context.Context) error {
		scoped := context.WithValue(txCtx, tenantContextKey{}, tenant)
		if activeSupport != nil {
			scoped = support.WithContext(scoped, activeSupport)
			scoped = log.With(scoped, "support_session_id", activeSupport.SessionID, "support_mode", activeSupport.Mode)
		}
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
