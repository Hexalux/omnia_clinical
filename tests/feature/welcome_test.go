package feature_test

import (
	"strings"
	"testing"

	"app/tests"
)

func TestPublicLandingPageAndSitemapRenderCleanly(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Welcome")
	client.Get("/login").AssertOK().AssertInertia("Auth/Login")

	sm := client.Get("/sitemap.xml").AssertOK()
	if !strings.Contains(sm.Body, "<urlset") || !strings.Contains(sm.Body, `hreflang="es-MX"`) {
		t.Fatalf("unexpected sitemap.xml content: %s", sm.Body)
	}
}
