package security

import (
	"os"
	"strings"

	"go.laravel.com/web"
)

// SecurityHeaders attaches baseline HTTP hardening headers to every Web and API response.
type SecurityHeaders struct{}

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
		WithHeader("Content-Security-Policy",
			"default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; font-src 'self' data:; connect-src 'self' ws: wss:; frame-ancestors 'none'; base-uri 'self'; form-action 'self'")

	if r.TLS != nil ||
		strings.EqualFold(r.URL.Scheme, "https") ||
		strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") ||
		strings.EqualFold(os.Getenv("APP_ENV"), "production") {
		resp = resp.WithHeader("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
	}
	return resp
}
