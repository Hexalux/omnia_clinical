package security

import (
	"net/http"
	"net/url"
	"strings"

	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/models"
)

// Messages shown when a stale tab or a link the user can't open would
// otherwise end on a bare error page.
const (
	expiredPageMessage   = "La página estaba abierta desde antes y su sesión cambió. Ya la actualizamos; intenta de nuevo."
	forbiddenPageMessage = "Tu cuenta no tiene una clínica asignada, así que te llevamos a los indicadores de la plataforma."
)

// ValidateCSRF wraps the framework's CSRF check. A browser that sends a stale
// token (a tab opened before another tab signed in or out) gets the page back
// with a fresh token and a short message instead of the "419" error page.
// JSON clients still receive the 419. It must run after auth.Session, which
// it reads to pick a page to return to.
type ValidateCSRF struct {
	middleware.ValidateCSRFToken
}

func (m ValidateCSRF) Handle(r *web.Request, next web.Next) *web.Response {
	res := m.ValidateCSRFToken.Handle(r, next)
	if res == nil || res.Status != 419 || r.ExpectsJSON() {
		return res
	}
	back := web.Redirect(safeBackURL(r)).With("status", expiredPageMessage)
	// 303 makes the browser follow with a GET even after a PUT or DELETE.
	back.Status = http.StatusSeeOther
	return back
}

// FriendlyForbidden softens two 403s that a signed-in user can reach without
// doing anything wrong. A super admin without a clinic who lands on the clinic
// dashboard goes to the platform indicators. A form sent from a page whose
// action the user may not take returns to that page with a message, instead of
// an error over the form. Other 403s keep their status and render the Error
// page, which explains it and offers a way out.
type FriendlyForbidden struct{}

func (FriendlyForbidden) Handle(r *web.Request, next web.Next) *web.Response {
	res := next(r)
	if res == nil || res.Status != http.StatusForbidden || r.ExpectsJSON() {
		return res
	}
	user := models.CurrentUser(r)
	if user == nil {
		return res
	}

	if r.Method == http.MethodGet {
		if r.URL.Path == "/dashboard" && HomePath(user) != "/dashboard" {
			return web.Redirect(HomePath(user)).With("status", forbiddenPageMessage)
		}
		return res
	}
	if r.Header.Get("X-Inertia") != "" {
		return web.Redirect(safeBackURL(r)).With("status", "No tienes permiso para hacer esa acción.")
	}
	return res
}

// IsSuperAdminRole reports whether role is the platform super admin role.
func IsSuperAdminRole(role string) bool {
	role = strings.ToLower(strings.TrimSpace(role))
	return role == "superadmin" || role == "super_admin"
}

// HomePath is where a signed-in user lands: the clinic dashboard, or the
// platform indicators for a super admin without a clinic.
func HomePath(user *models.User) string {
	if user != nil && (user.TenantID == nil || *user.TenantID <= 0) && IsSuperAdminRole(user.Role) {
		return "/admin/indicadores"
	}
	return "/dashboard"
}

// SafeIntendedPath keeps the page a login should return to only when it is a
// path on this site that the user can be expected to open; otherwise it
// returns "". Pages under /admin are for super admins, and /api answers JSON.
func SafeIntendedPath(r *web.Request, user *models.User, intended string) string {
	if intended == "" {
		return ""
	}
	u, err := url.Parse(intended)
	if err != nil {
		return ""
	}
	if u.Host != "" && !strings.EqualFold(u.Host, r.Host) {
		return ""
	}
	path := u.EscapedPath()
	if path == "" || !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") {
		return ""
	}
	if strings.HasPrefix(path, "/api/") || path == "/api" {
		return ""
	}
	if (path == "/admin" || strings.HasPrefix(path, "/admin/")) && (user == nil || !IsSuperAdminRole(user.Role)) {
		return ""
	}
	if u.RawQuery != "" {
		path += "?" + u.RawQuery
	}
	return path
}

// safeBackURL returns the same-site page the request came from, or the login
// page when there is none.
func safeBackURL(r *web.Request) string {
	if ref := r.Header.Get("Referer"); ref != "" {
		if u, err := url.Parse(ref); err == nil && (u.Host == "" || strings.EqualFold(u.Host, r.Host)) {
			path := u.EscapedPath()
			if strings.HasPrefix(path, "/") && !strings.HasPrefix(path, "//") {
				if u.RawQuery != "" {
					path += "?" + u.RawQuery
				}
				return path
			}
		}
	}
	if models.CurrentUser(r) != nil {
		return HomePath(models.CurrentUser(r))
	}
	return "/login"
}

// intendedSessionKey is where the framework saves the page a guest tried to
// open before signing in.
const intendedSessionKey = "url.intended"

// RedirectAfterLogin sends a user who just signed in to the page they were
// trying to open, when SafeIntendedPath keeps it, or to their home page. A
// page saved by another tab or another account that this user can't open no
// longer ends the login on an error page.
func RedirectAfterLogin(r *web.Request, user *models.User) *web.Response {
	target := HomePath(user)
	if r.HasSession() {
		if intended, ok := r.Session().Pull[string](intendedSessionKey); ok {
			if path := SafeIntendedPath(r, user, intended); path != "" {
				target = path
			}
		}
	}
	return web.Redirect(target)
}
