package bootstrap

import (
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/middleware"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/mails"
	"app/models"
	"app/observability"
	"app/resources"
	"app/routes"
	"app/security"
	"app/services"
	"app/support"
	"app/tenancy"
)

func Options() laravel.Options {
	return laravel.Options{
		Configure: configure,
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Proxies = []string{"127.0.0.1", "::1"}
			m.Web.Append(observability.Middleware{})
			m.Web.Append(security.SecurityHeaders{})
			m.Web.Append(security.JSONFormValues{})
			m.API.Append(observability.Middleware{})
			m.API.Append(security.SecurityHeaders{})
			m.Web.Append(auth.Session[models.User]{})
			// A stale tab's token gets the page back with a message, not a 419 page.
			m.Web.Remove(middleware.ValidateCSRFToken{})
			m.Web.Append(security.ValidateCSRF{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
			// SSR (INERTIA_SSR) only for the public pages that crawlers read.
			m.Web.Append(security.PublicSSROnly{})
			// Inside Inertia, so its 302 to 303 conversion still applies.
			m.Web.Append(security.FriendlyForbidden{})
		},
		Views: resources.Views,
		Mailers: map[string]mail.Transport{
			"smtp": mails.DynamicSMTPTransport{},
			// With an active server in the Super-Admin SMTP panel, Resend and SES send through it too.
			"resend": mails.PanelFirstTransport{Provider: "resend"},
			"ses":    mails.PanelFirstTransport{Provider: "ses"},
		},

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	user := models.CurrentUser(r)
	props := inertia.Props{
		"name":            config.From(r).App.Name,
		"status":          r.Session().Get("status"),
		"auth":            map[string]any{"user": user},
		"tenant":          nil,
		"licenses":        []string{},
		"permissions":     []string{},
		"support_session": nil,
		"onboarding":      nil,
	}
	if activeSupport, ok := support.FromContext(r); ok {
		props["support_session"] = activeSupport
	}

	var activeTenant *models.Tenant
	if tenant, ok := tenancy.FromContext(r); ok {
		activeTenant = &tenant
	} else if user != nil && user.TenantID != nil && *user.TenantID > 0 {
		if tenant, err := model.Find[models.Tenant](r, *user.TenantID); err == nil {
			activeTenant = &tenant
		}
	}

	if activeTenant != nil {
		props["tenant"] = activeTenant
		if licenses, err := security.ActiveLicenses(r, activeTenant.ID); err == nil {
			props["licenses"] = licenses
		}
	}

	if user != nil {
		if perms, err := security.UserPermissions(r, user); err == nil {
			props["permissions"] = perms
		}
		if actions.IsTenantAdminRole(user.Role) && activeTenant != nil {
			if state, err := actions.GetUserOnboardingState(r, user.ID, activeTenant.ID, actions.TenantAdminTourKey); err == nil {
				props["onboarding"] = state
			}
		}
	}

	return props, nil
}

func configure(cfg *config.Config, env *config.Env) {
	if cfg.Mail.LogoURL == "" && cfg.App.URL != "" {
		cfg.Mail.LogoURL = strings.TrimRight(cfg.App.URL, "/") + "/images/omnia-clinical-logo-email.png"
	}

	legacyURL := env.String("LEGACY_OMNIA_DATABASE_URL", "")
	if legacyURL == "" {
		// Unified DB mode: reuse DATABASE_URL when no separate legacy DSN is provided.
		legacyURL = env.String("DATABASE_URL", "")
	}
	legacyRLSURL := env.String("DATABASE_RLS_URL", "")
	if legacyRLSURL == "" {
		legacyRLSURL = env.String("LEGACY_OMNIA_RLS_DATABASE_URL", "")
	}
	if legacyURL == "" && legacyRLSURL == "" {
		return
	}

	conns := map[string]config.Connection{}
	if legacyURL != "" {
		conns["legacy_omnia"] = config.Connection{
			URL:            legacyURL,
			MaxConnections: 20,
			Init:           []string{"set search_path to public, salud, catalogos, security"},
		}
	}
	if legacyRLSURL != "" {
		conns["legacy_omnia_rls"] = config.Connection{
			URL:            legacyRLSURL,
			MaxConnections: 30,
			Init:           []string{"set search_path to public, salud, catalogos, security"},
		}
	}
	cfg.Database.Connections = conns
}
