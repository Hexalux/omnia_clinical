package webops

import (
	"fmt"
	"os"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/mails"
)

func canonicalBaseURL(r *web.Request) string {
	base := strings.TrimRight(strings.TrimSpace(config.From(r).App.URL), "/")
	if base == "" {
		base = "https://omnia.clinical"
	}
	return base
}

func landingWhatsAppNumber() string {
	n := strings.TrimSpace(os.Getenv("LANDING_WHATSAPP_NUMBER"))
	if n == "" {
		return "529618093679"
	}
	return n
}

func landingDemoEmail() string {
	e := strings.TrimSpace(os.Getenv("LANDING_DEMO_EMAIL"))
	if e == "" {
		return "notificaciones@hexalux.mx"
	}
	return e
}

func Landing(r *web.Request) *web.Response {
	cfg := config.From(r)
	appName := strings.TrimSpace(cfg.App.Name)
	if appName == "" {
		appName = "Omnia Clinical"
	}
	return inertia.Render("Welcome", inertia.Props{
		"appName":        appName,
		"canonicalUrl":   canonicalBaseURL(r),
		"year":           time.Now().Year(),
		"whatsappNumber": landingWhatsAppNumber(),
	})
}

type DemoRequestForm struct {
	Name       string `json:"name"`
	ClinicName string `json:"clinic_name"`
	Email      string `json:"email" transform:"lowercase"`
	Phone      string `json:"phone"`
	Plan       string `json:"plan"`
	Notes      string `json:"notes"`
}

func (f *DemoRequestForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(140)),
		rule.Field(&f.ClinicName, rule.Required, rule.Max(160)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(160)),
	)
}

func SubmitDemoRequest(r *web.Request) *web.Response {
	form, err := r.Validate[DemoRequestForm]()
	if err != nil {
		return web.Fail(err)
	}

	plan := strings.TrimSpace(form.Plan)
	if plan == "" {
		plan = "Sin especificar"
	}
	phone := strings.TrimSpace(form.Phone)
	if phone == "" {
		phone = "No proporcionado"
	}

	mailable := mails.DemoRequestMail{
		Name:        strings.TrimSpace(form.Name),
		ClinicName:  strings.TrimSpace(form.ClinicName),
		Email:       strings.TrimSpace(form.Email),
		Phone:       phone,
		Plan:        plan,
		Notes:       strings.TrimSpace(form.Notes),
		SubmittedAt: time.Now().UTC().Format("2006-01-02 15:04 UTC"),
	}

	target := landingDemoEmail()
	smtpCfg := mails.LoadSMTPConfig(r)
	if smtpCfg.Source == "database" && smtpCfg.IsActive && smtpCfg.Host != "" {
		if rendered, rerr := mail.Render(r, mailable); rerr == nil {
			rendered.To = []mail.Address{mail.Addr(target)}
			_ = (mails.DynamicSMTPTransport{}).Send(r, rendered)
		}
	} else {
		_ = mail.To(mail.Addr(target)).Queue(r, mailable)
	}

	return web.RedirectRoute("home").With("status", "¡Gracias! Recibimos tu solicitud de demo y te contactaremos muy pronto.")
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
