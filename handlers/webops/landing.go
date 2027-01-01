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
	"app/security"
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

type HireRequestForm struct {
	Name          string        `json:"name"`
	ClinicName    string        `json:"clinic_name"`
	Email         string        `json:"email"`
	Phone         string        `json:"phone"`
	Plan          string        `json:"plan"`
	Billing       string        `json:"billing"`
	Notes         string            `json:"notes"`
	AcceptedTerms security.FlexBool `json:"accepted_terms"`
}

func (f *HireRequestForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(160)),
		rule.Field(&f.ClinicName, rule.Required, rule.Max(160)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(160)),
	)
}

func SubmitHireRequest(r *web.Request) *web.Response {
	form, err := r.Validate[HireRequestForm]()
	if err != nil {
		return web.Fail(err)
	}
	if !bool(form.AcceptedTerms) {
		var errs validation.Errors
		errs.Add("accepted_terms", "Debes aceptar los Términos y Condiciones y el Aviso de Privacidad para contratar.")
		return web.InvalidErrors(errs)
	}

	plan := strings.TrimSpace(form.Plan)
	if plan == "" {
		plan = "Sin especificar"
	}
	billing := strings.TrimSpace(form.Billing)
	if billing != "mensual" && billing != "anual" {
		billing = "anual"
	}
	phone := strings.TrimSpace(form.Phone)
	if phone == "" {
		phone = "No proporcionado"
	}

	notes := fmt.Sprintf("[CONTRATACIÓN · 60 días de prueba · Ciclo: %s · Términos aceptados: %s · IP: %s] %s",
		billing,
		time.Now().UTC().Format("2006-01-02 15:04 UTC"),
		r.IP(),
		strings.TrimSpace(form.Notes),
	)

	mailable := mails.DemoRequestMail{
		Name:        strings.TrimSpace(form.Name),
		ClinicName:  strings.TrimSpace(form.ClinicName),
		Email:       strings.TrimSpace(form.Email),
		Phone:       phone,
		Plan:        plan,
		Notes:       notes,
		SubmittedAt: time.Now().UTC().Format("2006-01-02 15:04 UTC"),
	}

	target := "contrataciones@hexalux.mx"
	smtpCfg := mails.LoadSMTPConfig(r)
	if smtpCfg.Source == "database" && smtpCfg.IsActive && smtpCfg.Host != "" {
		if rendered, rerr := mail.Render(r, mailable); rerr == nil {
			rendered.To = []mail.Address{mail.Addr(target)}
			rendered.Subject = "Nueva contratación (60 días de prueba) — " + strings.TrimSpace(form.ClinicName) + " (Omnia Clinical)"
			_ = (mails.DynamicSMTPTransport{}).Send(r, rendered)
		}
	} else {
		_ = mail.To(mail.Addr(target)).Queue(r, mailable)
	}

	return web.RedirectRoute("home").With("status", "¡Listo! Recibimos tu solicitud de contratación con 60 días de prueba. Nuestro equipo de contrataciones@hexalux.mx te contactará para activar tu cuenta.")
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

## Planes y precios (MXN + IVA)

Todos los planes incluyen **médicos ilimitados** (solo se licencian usuarios activos), **avisos y confirmaciones por WhatsApp** e **integración con Mercado Pago**. El pago anual de contado tiene **20% de descuento**.

| Plan | Mensual | Anual de contado (-20%) | Equiv. mensual anual | Usuarios activos | Consultorios / Sedes | Almacenamiento | Destacados |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Consultorio Esencial | $790 MXN/mes | $7,584 MXN/año | $632 MXN/mes | Hasta 3 | 1 consultorio | 2 GB adjuntos | ECE NOM-004/024, Receta con QR, Agenda + Google Calendar, WhatsApp, Mercado Pago, Directorio Médico público |
| Consultorio Integral (Más popular) | $1,690 MXN/mes | $16,224 MXN/año | $1,352 MXN/mes | Hasta 5 | 1 consultorio | 5 GB adjuntos | Todo en Esencial + Facturación CFDI 4.0 incluida, Farmacia FEFO y POS, Laboratorio |
| Clínica | $4,990 MXN/mes | $47,904 MXN/año | $3,992 MXN/mes | Hasta 20 | Hasta 10 consultorios | 20 GB adjuntos | Todo en Integral + Laboratorio e imagenología, RRHH, Checador LFT y Nómina, Indicadores KPIs y SUIVE-1 |
| Hospital Completo | $14,900 MXN/mes | $143,040 MXN/año | $11,920 MXN/mes | Hasta 50 | Hasta 20 consultorios | 100 GB adjuntos | 14 módulos, 30 camas hosp., 10 urgencias, 4 quirófanos, Kárdex MAR, Triage Manchester, CEYE, CEDIS y Compras |
| Corporativo On-Premise | Desde $28,000 MXN/mes | Desde $268,800 MXN/año | Desde $22,400 MXN/mes | A medida | A medida | Sin límite | Mono-tenant en servidor propio, asistente omnia:setup, soberanía total de datos |

### Paquetes Add-On flexibles (MXN + IVA / mes, -20% anual)

- Usuarios (asientos activos): +1 ($190), +3 ($490), +5 ($790), +10 ($1,390)
- Consultorios / Sedes: +1 ($290), +3 ($790), +5 ($1,190), +10 ($1,990)
- Camas de Hospitalización: +3 ($690), +6 ($1,290), +10 ($1,990)
- Camas de Urgencias (Adultos/Pediatría): +3 ($790), +6 ($1,490), +10 ($2,290)
- Quirófanos: +1 ($990), +3 ($2,690), +5 ($3,990)
- Almacenamiento Clínico (GB): +5 GB ($190), +10 GB ($340), +25 GB ($690), +50 GB ($1,190)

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
