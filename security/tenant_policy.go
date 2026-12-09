package security

import (
	"fmt"
	"net/http"
	"time"

	"go.laravel.com/rate"
	"go.laravel.com/web"

	"app/models"
	"app/tenancy"
)

// PatientQueryRateLimiter limits how many patient lookups a user can perform per minute
// to mitigate bulk clinical data exfiltration.
type PatientQueryRateLimiter struct {
	MaxPerMinute int
}

func (m PatientQueryRateLimiter) Handle(r *web.Request, next web.Next) *web.Response {
	max := m.MaxPerMinute
	if max <= 0 {
		max = 60
	}
	user := models.CurrentUser(r)
	actor := r.IP()
	if user != nil {
		actor = fmt.Sprintf("u:%d", user.ID)
	}
	key := "patient-query:" + actor
	limit := rate.PerMinute(max)
	if _, err := rate.Check(r, key, limit); err != nil {
		return web.JSON(map[string]string{
			"message": "Límite de consultas de expedientes alcanzado. Intenta en un minuto.",
		}).WithHeader("Retry-After", "60").WithStatus(http.StatusTooManyRequests)
	}
	_ = rate.Hit(r, key, limit)
	return next(r)
}

// EnforceTenantAccessPolicy verifies that the active tenant is enabled and not suspended.
type EnforceTenantAccessPolicy struct{}

func (EnforceTenantAccessPolicy) Handle(r *web.Request, next web.Next) *web.Response {
	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return next(r)
	}
	if !tenant.IsActive || tenant.Estado == "suspendido" || tenant.Estado == "cancelado" {
		if r.ExpectsJSON() {
			return web.JSON(map[string]string{
				"message": "Acceso restringido: la clínica se encuentra suspendida o inactiva.",
			}).WithStatus(http.StatusForbidden)
		}
		return web.Abort(http.StatusForbidden)
	}
	return next(r)
}

var _ = time.Minute
