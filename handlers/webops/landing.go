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
	publicTitle(r, "Omnia Clinical | ERP Médico, ECE NOM-024 y CFDI 4.0 en México")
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

// publicPages son las páginas que cualquiera puede leer sin cuenta. Alimentan el
// sitemap y el llms.txt; si agregas una ruta pública en routes/web.go, súmala aquí.
var publicPages = []struct {
	Path        string
	Title       string
	Description string
	Priority    string
}{
	{"/", "Inicio", "qué es Omnia Clinical, módulos, planes y preguntas frecuentes.", "1.0"},
	{"/especialidades", "Especialidades", "especialidades médicas que cubre el expediente.", "0.8"},
	{"/planes", "Planes", "planes y lo que incluye cada uno.", "0.8"},
	{"/seguridad-nom024", "Seguridad y NOM-024", "cómo cumple la NOM-024 y cómo protege los datos de cada clínica.", "0.8"},
	{"/directorio", "Directorio médico", "médicos y clínicas que publican su perfil y agenda.", "0.6"},
	{"/terminos", "Términos y condiciones", "", "0.3"},
	{"/privacidad", "Aviso de privacidad", "", "0.3"},
}

// Sitemap lista las páginas públicas. No lleva <lastmod>: una fecha que cambia en cada
// petición le dice a los buscadores que todo cambió siempre, y la ignoran.
func Sitemap(r *web.Request) *web.Response {
	base := canonicalBaseURL(r)
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"
        xmlns:xhtml="http://www.w3.org/1999/xhtml">
`)
	for _, page := range publicPages {
		loc := base + page.Path
		fmt.Fprintf(&b, `  <url>
    <loc>%s</loc>
    <xhtml:link rel="alternate" hreflang="es-MX" href="%s" />
    <xhtml:link rel="alternate" hreflang="x-default" href="%s" />
    <priority>%s</priority>
  </url>
`, loc, loc, loc, page.Priority)
	}
	b.WriteString("</urlset>\n")

	return web.Text(b.String()).WithHeader("Content-Type", "application/xml; charset=UTF-8")
}

// Robots sale de una ruta y no de public/robots.txt porque la línea Sitemap debe
// llevar la URL completa del dominio en el que corre la instalación.
func Robots(r *web.Request) *web.Response {
	base := canonicalBaseURL(r)
	body := `User-agent: *
Allow: /
Disallow: /login
Disallow: /register
Disallow: /forgot-password
Disallow: /reset-password
Disallow: /mfa
Disallow: /password
Disallow: /verify-email
Disallow: /confirm-password
Disallow: /dashboard
Disallow: /profile
Disallow: /admin/
Disallow: /tenant/
Disallow: /api/
Disallow: /docs
Disallow: /up

Sitemap: ` + base + "/sitemap.xml\n"

	return web.Text(body).WithHeader("Content-Type", "text/plain; charset=UTF-8")
}

// LLMsTxt resume Omnia Clinical en Markdown para asistentes de IA (formato llms.txt).
// La landing se dibuja en el navegador, así que este texto es lo que un asistente que
// no ejecuta JavaScript puede leer del producto.
func LLMsTxt(r *web.Request) *web.Response {
	base := canonicalBaseURL(r)
	var b strings.Builder
	b.WriteString(`# Omnia Clinical

> Omnia Clinical es un expediente clínico electrónico y sistema de gestión para consultorios, clínicas y hospitales en México, conforme a la NOM-004-SSA3-2012 y la NOM-024-SSA3-2012. Lo desarrolla, opera y soporta Hexalux, un estudio de software en Mérida, Yucatán.

- Expediente clínico electrónico: historia clínica única, notas médicas versionadas que no se pueden alterar, diagnósticos CIE-10, firma electrónica y receta con folio QR.
- Agenda y consultorios: agenda por médico, consultorios y salas sin traslapes, y sala de espera en tiempo real.
- Farmacia, CEDIS y compras: kárdex con caducidades, trazabilidad de insumos y órdenes de compra.
- Urgencias, hospitalización y quirófanos: triage Manchester, censo de camas, enfermería, balance hídrico y checklist quirúrgico de la OMS.
- Laboratorio e imagenología: estudios propios y de maquila, custodia de muestras con QR e informes radiológicos.
- Caja, cotizador y facturación CFDI 4.0: paquetes, punto de venta, honorarios médicos y cuenta hospitalaria.
- Seguridad: cada clínica opera aislada con Row-Level Security en PostgreSQL, verificación en dos pasos y auditoría de lecturas. Catálogos DGIS, CIE-10, CIE-9-MC y CLUES; intercambio GIIS y FHIR R4.

## Páginas

`)
	for _, page := range publicPages {
		if page.Description == "" {
			continue
		}
		fmt.Fprintf(&b, "- [%s](%s%s): %s\n", page.Title, base, page.Path, page.Description)
	}
	b.WriteString(`
## Optional

- [Omnia Clinical en hexalux.mx](https://hexalux.mx/omnia-clinical.html): ficha del producto en el sitio de Hexalux.
- [Hexalux](https://hexalux.mx/): el estudio que desarrolla Omnia Clinical.
`)
	for _, page := range publicPages {
		if page.Description == "" {
			fmt.Fprintf(&b, "- [%s](%s%s)\n", page.Title, base, page.Path)
		}
	}

	return web.Text(b.String()).WithHeader("Content-Type", "text/markdown; charset=UTF-8")
}
