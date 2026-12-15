package webops

import (
	"os"
	"strings"
	"time"

	"go.laravel.com/config"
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
	wa := strings.TrimSpace(os.Getenv("WHATSAPP_BUSINESS_PHONE"))
	if wa == "" {
		wa = "529618093679"
	}
	return inertia.Props{
		"appName":        "Omnia Clinical",
		"canonicalUrl":   canonical,
		"year":           time.Now().Year(),
		"whatsappNumber": wa,
	}
}

func PublicSpecialties(r *web.Request) *web.Response {
	return inertia.Render("Public/Specialties", basePublicProps(r))
}

func PublicPlans(r *web.Request) *web.Response {
	props := basePublicProps(r)
	planes, _ := legacy.ListAdminPlanes(r)
	props["planes"] = planes
	return inertia.Render("Public/Plans", props)
}

func PublicSecurityNom024(r *web.Request) *web.Response {
	return inertia.Render("Public/SecurityNom024", basePublicProps(r))
}
