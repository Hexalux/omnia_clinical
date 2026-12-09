package webops

import (
	"fmt"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func canonicalBaseURL(r *web.Request) string {
	base := strings.TrimRight(strings.TrimSpace(config.From(r).App.URL), "/")
	if base == "" {
		base = "https://omnia.clinical"
	}
	return base
}

func Landing(r *web.Request) *web.Response {
	cfg := config.From(r)
	appName := strings.TrimSpace(cfg.App.Name)
	if appName == "" {
		appName = "Omnia Clinical"
	}
	return inertia.Render("Welcome", inertia.Props{
		"appName":      appName,
		"canonicalUrl": canonicalBaseURL(r),
		"year":         time.Now().Year(),
	})
}

func Sitemap(r *web.Request) *web.Response {
	base := canonicalBaseURL(r)
	lastmod := time.Now().UTC().Format(time.RFC3339)
	xml := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"
        xmlns:xhtml="http://www.w3.org/1999/xhtml">
  <url>
    <loc>%s/</loc>
    <xhtml:link rel="alternate" hreflang="es-MX" href="%s/" />
    <xhtml:link rel="alternate" hreflang="x-default" href="%s/" />
    <lastmod>%s</lastmod>
    <changefreq>weekly</changefreq>
    <priority>1.0</priority>
  </url>
</urlset>
`, base, base, base, lastmod)

	return web.Text(xml).WithHeader("Content-Type", "application/xml; charset=UTF-8")
}
