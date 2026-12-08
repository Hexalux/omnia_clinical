package feature_test

import (
	"net/http"
	"strings"
	"testing"

	"app/security"
	"app/tests"
)

func TestBetaSecurityHeadersAndAuthRateLimiting(t *testing.T) {
	security.ResetRateLimiters()
	t.Cleanup(security.ResetRateLimiters)

	client := tests.New(t)

	// 1. Baseline security headers on public landing & API
	t.Setenv("APP_ENV", "production")
	res := client.Get("/").AssertOK()
	if res.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("missing X-Content-Type-Options: nosniff")
	}
	if res.Header.Get("X-Frame-Options") != "DENY" {
		t.Fatalf("missing X-Frame-Options: DENY")
	}
	if !strings.Contains(res.Header.Get("Content-Security-Policy"), "default-src 'self'") {
		t.Fatalf("missing Content-Security-Policy header: %q", res.Header.Get("Content-Security-Policy"))
	}
	if !strings.Contains(res.Header.Get("Strict-Transport-Security"), "max-age=31536000") {
		t.Fatalf("missing HSTS header on HTTPS request")
	}

	// 2. Rate limiting on POST /api/v1/auth/tokens (30 req/min -> 31st MUST return 429)
	rlClient := client.WithHeader("X-Forwarded-For", "198.51.100.77")
	for i := 0; i < 30; i++ {
		r := rlClient.PostJSON("/api/v1/auth/tokens", map[string]any{
			"email": "nobody@omnia.clinical", "password": "wrong", "device_name": "rl-test",
		})
		if r.Status == http.StatusTooManyRequests {
			t.Fatalf("unexpected 429 on request #%d", i+1)
		}
	}
	blocked := rlClient.PostJSON("/api/v1/auth/tokens", map[string]any{
		"email": "nobody@omnia.clinical", "password": "wrong", "device_name": "rl-test",
	})
	if blocked.Status != http.StatusTooManyRequests {
		t.Fatalf("expected 429 Too Many Requests on 31st auth attempt, got %d", blocked.Status)
	}
	if blocked.Header.Get("Retry-After") == "" {
		t.Fatalf("expected Retry-After header on 429 response")
	}
}
