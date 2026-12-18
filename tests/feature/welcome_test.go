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

func TestPublicSEOFilesListPublicPagesWithAbsoluteURLs(t *testing.T) {
	client := tests.New(t)

	sm := client.Get("/sitemap.xml").AssertOK()
	for _, path := range []string{"/especialidades</loc>", "/planes</loc>", "/seguridad-nom024</loc>", "/directorio</loc>"} {
		if !strings.Contains(sm.Body, path) {
			t.Fatalf("sitemap.xml no lista %s: %s", path, sm.Body)
		}
	}
	if strings.Contains(sm.Body, "<lastmod>") {
		t.Fatalf("sitemap.xml no debe llevar una fecha que cambia en cada petición: %s", sm.Body)
	}

	robots := client.Get("/robots.txt").AssertOK()
	if !strings.Contains(robots.Body, "Disallow: /dashboard") {
		t.Fatalf("robots.txt debe seguir bloqueando el área privada: %s", robots.Body)
	}
	if !strings.Contains(robots.Body, "Sitemap: http") || !strings.Contains(robots.Body, "/sitemap.xml") {
		t.Fatalf("robots.txt debe dar la URL completa del sitemap: %s", robots.Body)
	}

	llms := client.Get("/llms.txt").AssertOK()
	if !strings.HasPrefix(llms.Body, "# Omnia Clinical") || !strings.Contains(llms.Body, "/planes") {
		t.Fatalf("unexpected llms.txt content: %s", llms.Body)
	}
}
