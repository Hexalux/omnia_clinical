package security

import (
	"os"
	"strings"

	"go.laravel.com/web"
)

// SecurityHeaders attaches baseline HTTP hardening headers to every Web and API response.
type SecurityHeaders struct{}

func isPublicMarketingPath(path string) bool {
	p := strings.TrimSpace(path)
	switch p {
	case "/", "/planes", "/especialidades", "/seguridad-nom024", "/terminos", "/privacidad":
		return true
	default:
		return p == "/directorio" || strings.HasPrefix(p, "/directorio/")
	}
}

func isWhatsAppEmbeddedSignupPath(path string) bool {
	return strings.TrimSpace(path) == "/configuracion/whatsapp"
}

func contentSecurityPolicyFor(path string) string {
	if isPublicMarketingPath(path) {
		return "default-src 'self'; script-src 'self' 'unsafe-inline' https://connect.facebook.net; style-src 'self' 'unsafe-inline' https://fonts.bunny.net; img-src 'self' data: blob: https://www.facebook.com https://*.facebook.com; font-src 'self' data: https://fonts.bunny.net; connect-src 'self' ws: wss: https://hexalux.mx https://www.facebook.com https://*.facebook.com https://connect.facebook.net; frame-src 'self' https://www.facebook.com; form-action 'self' https://www.facebook.com; frame-ancestors 'none'; base-uri 'self'"
	}
	if isWhatsAppEmbeddedSignupPath(path) {
		return "default-src 'self'; script-src 'self' 'unsafe-inline' https://connect.facebook.net; style-src 'self' 'unsafe-inline' https://fonts.bunny.net; img-src 'self' data: blob: https://www.facebook.com https://*.facebook.com; font-src 'self' data: https://fonts.bunny.net; connect-src 'self' ws: wss: https://www.facebook.com https://*.facebook.com https://connect.facebook.net https://graph.facebook.com; frame-src 'self' https://www.facebook.com https://*.facebook.com; form-action 'self' https://www.facebook.com; frame-ancestors 'none'; base-uri 'self'"
	}
	return "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline' https://fonts.bunny.net; img-src 'self' data: blob:; font-src 'self' data: https://fonts.bunny.net; connect-src 'self' ws: wss:; frame-ancestors 'none'; base-uri 'self'; form-action 'self'"
}

func (SecurityHeaders) Handle(r *web.Request, next web.Next) *web.Response {
	resp := next(r)
	if resp == nil {
		return nil
	}

	resp = resp.
		WithHeader("X-Content-Type-Options", "nosniff").
		WithHeader("X-Frame-Options", "DENY").
		WithHeader("Referrer-Policy", "strict-origin-when-cross-origin").
		WithHeader("Permissions-Policy", "camera=(), microphone=(), geolocation=()").
		WithHeader("Content-Security-Policy", contentSecurityPolicyFor(r.URL.Path))

	if r.TLS != nil ||
		strings.EqualFold(r.URL.Scheme, "https") ||
		strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") ||
		strings.EqualFold(os.Getenv("APP_ENV"), "production") {
		resp = resp.WithHeader("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
	}
	return resp
}

// NoStoreClinical prevents browser/proxy caching of protected clinical records (NOM-024 / LFPDPPP).
type NoStoreClinical struct{}

func (NoStoreClinical) Handle(r *web.Request, next web.Next) *web.Response {
	resp := next(r)
	if resp == nil {
		return nil
	}
	return resp.
		WithHeader("Cache-Control", "no-store, no-cache, must-revalidate, private").
		WithHeader("Pragma", "no-cache")
}
