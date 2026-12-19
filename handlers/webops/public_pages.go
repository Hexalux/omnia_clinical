package webops

import (
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/legacy"
)

func basePublicProps(r *web.Request) inertia.Props {
	cfg := config.From(r)
	canonical := strings.TrimRight(cfg.App.URL, "/")
	if canonical == "" {
		canonical = "https://omnia.clinical"
	}
	return inertia.Props{
		"appName":        "Omnia Clinical",
		"canonicalUrl":   canonical,
		"year":           time.Now().Year(),
		"whatsappNumber": landingWhatsAppNumber(),
	}
}

// publicTitle sets a public page's <title> on the server, as written (no
// " · App" suffix), so crawlers that don't run JavaScript read the real title.
func publicTitle(r *web.Request, title string) {
	head.Merge(r, head.Head{Title: title, TitleTemplate: "%s"})
}

func PublicSpecialties(r *web.Request) *web.Response {
	publicTitle(r, "13 Plantillas Clínicas por Especialidad NOM | Omnia Clinical")
	return inertia.Render("Public/Specialties", basePublicProps(r))
}

func PublicPlans(r *web.Request) *web.Response {
	publicTitle(r, "Planes SaaS y On-Premise | Omnia Clinical")
	props := basePublicProps(r)
	planes, _ := legacy.ListAdminPlanes(r)
	props["planes"] = planes
	return inertia.Render("Public/Plans", props)
}

func PublicSecurityNom024(r *web.Request) *web.Response {
	publicTitle(r, "Seguridad, RLS PostgreSQL 17 y Cumplimiento NOM-024 | Omnia Clinical")
	return inertia.Render("Public/SecurityNom024", basePublicProps(r))
}
