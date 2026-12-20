package security

import (
	"net/http"
	"strings"

	"go.laravel.com/web"

	"app/legacy"
	"app/models"
	"app/tenancy"
)

// RequireSubscriptionWritable enforces read-only mode when a tenant's subscription
// has passed its grace period (mirroring Mozzarella Cloud's SubscriptionReadOnlyGuard).
// GET/HEAD/OPTIONS, superadmins, and support-exit/security paths are always allowed.
type RequireSubscriptionWritable struct{}

func isMutatingGetPath(p string) bool {
	return strings.HasPrefix(p, "/expediente/citas/") && strings.HasSuffix(p, "/atender")
}

func (RequireSubscriptionWritable) Handle(r *web.Request, next web.Next) *web.Response {
	p := r.URL.Path
	switch r.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		if !isMutatingGetPath(p) {
			return next(r)
		}
	}

	user := models.CurrentUser(r)
	if user != nil {
		role := strings.ToLower(strings.TrimSpace(user.Role))
		if role == "superadmin" || role == "super_admin" {
			return next(r)
		}
	}

	for _, allowed := range []string{
		"/admin",
		"/soporte/salir",
		"/seguridad",
		"/perfil",
		"/logout",
		"/configuracion/mercadopago/planes/checkout",
		"/onboarding/estado",
	} {
		if p == allowed || strings.HasPrefix(p, allowed+"/") {
			return next(r)
		}
	}

	tenant, ok := tenancy.FromContext(r)
	if !ok {
		return next(r)
	}

	if legacy.IsTenantSubscriptionReadOnly(r, tenant.ID) {
		return web.JSON(map[string]any{
			"code":    "SUBSCRIPTION_READ_ONLY",
			"message": legacy.SubscriptionReadOnlyMessage,
		}).WithStatus(http.StatusForbidden)
	}

	return next(r)
}
