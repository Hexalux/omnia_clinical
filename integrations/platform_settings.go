package integrations

import (
	"context"
	"errors"
	"os"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/db"

	"app/security"
)

const PlatformSecretMask = "********"

type PlatformSettingDef struct {
	Key      string `json:"key"`
	Section  string `json:"section"`
	Label    string `json:"label"`
	IsSecret bool   `json:"is_secret"`
	EnvKey   string `json:"-"`
}

var PlatformSettingCatalog = []PlatformSettingDef{
	// WhatsApp Cloud API (Meta Platform — Embedded Signup v4+/v5)
	{Key: "META_APP_ID", Section: "whatsapp", Label: "Meta App ID", EnvKey: "META_APP_ID"},
	{Key: "META_CONFIG_ID", Section: "whatsapp", Label: "Meta Config ID (Embedded Signup v4)", EnvKey: "META_CONFIG_ID"},
	{Key: "META_APP_SECRET", Section: "whatsapp", Label: "Meta App Secret", IsSecret: true, EnvKey: "META_APP_SECRET"},
	{Key: "META_VERIFY_TOKEN", Section: "whatsapp", Label: "Meta Webhook Verify Token", IsSecret: true, EnvKey: "WHATSAPP_VERIFY_TOKEN"},
	{Key: "META_SYSTEM_TOKEN", Section: "whatsapp", Label: "Meta System User Token", IsSecret: true, EnvKey: "WHATSAPP_ACCESS_TOKEN"},
	{Key: "META_GRAPH_VERSION", Section: "whatsapp", Label: "Meta Graph API Version", EnvKey: "META_GRAPH_VERSION"},

	// Mercado Pago (Checkout Pro + OAuth Platform + Point/Orders API)
	{Key: "MERCADO_PAGO_ENVIRONMENT", Section: "mercado_pago", Label: "Entorno (sandbox / production)", EnvKey: "MERCADO_PAGO_ENVIRONMENT"},
	{Key: "MERCADO_PAGO_CLIENT_ID", Section: "mercado_pago", Label: "Client ID (App ID)", EnvKey: "MERCADO_PAGO_CLIENT_ID"},
	{Key: "MERCADO_PAGO_CLIENT_SECRET", Section: "mercado_pago", Label: "Client Secret", IsSecret: true, EnvKey: "MERCADO_PAGO_CLIENT_SECRET"},
	{Key: "MERCADO_PAGO_OAUTH_REDIRECT_URI", Section: "mercado_pago", Label: "Redirect URI OAuth", EnvKey: "MERCADO_PAGO_OAUTH_REDIRECT_URI"},
	{Key: "MERCADO_PAGO_WEBHOOK_SIGNING_SECRET", Section: "mercado_pago", Label: "Secreto de firma Webhooks", IsSecret: true, EnvKey: "MERCADO_PAGO_WEBHOOK_SIGNING_SECRET"},
	{Key: "MERCADO_PAGO_ACCESS_TOKEN", Section: "mercado_pago", Label: "Access Token Plataforma (Checkout Pro Planes)", IsSecret: true, EnvKey: "MERCADO_PAGO_ACCESS_TOKEN"},

	// IA Compartida (Créditos Omnia — Modelos 2026)
	{Key: "PLATFORM_GEMINI_API_KEY", Section: "ai", Label: "Google Gemini API Key", IsSecret: true, EnvKey: "PLATFORM_GEMINI_API_KEY"},
	{Key: "PLATFORM_OPENAI_API_KEY", Section: "ai", Label: "OpenAI API Key", IsSecret: true, EnvKey: "PLATFORM_OPENAI_API_KEY"},
	{Key: "PLATFORM_ANTHROPIC_API_KEY", Section: "ai", Label: "Anthropic Claude API Key", IsSecret: true, EnvKey: "PLATFORM_ANTHROPIC_API_KEY"},
	{Key: "PRINT_AGENT_LATEST_VERSION", Section: "printing", Label: "Versión oficial del Agente de Impresión", IsSecret: false, EnvKey: "PRINT_AGENT_LATEST_VERSION"},
	{Key: "PRINT_AGENT_WINDOWS_URL", Section: "printing", Label: "URL de descarga ejecutable Windows (.exe)", IsSecret: false, EnvKey: "PRINT_AGENT_WINDOWS_URL"},
	{Key: "PRINT_AGENT_WINDOWS_SHA256", Section: "printing", Label: "SHA-256 del instalador Windows", IsSecret: false, EnvKey: "PRINT_AGENT_WINDOWS_SHA256"},
	{Key: "PRINT_AGENT_RELEASE_NOTES", Section: "printing", Label: "Notas de la versión del Agente", IsSecret: false, EnvKey: "PRINT_AGENT_RELEASE_NOTES"},
	{Key: "GOOGLE_CALENDAR_ENABLED", Section: "google_calendar", Label: "Estado Google Calendar", IsSecret: false, EnvKey: "GOOGLE_CALENDAR_ENABLED"},
	{Key: "GOOGLE_CLIENT_ID", Section: "google_calendar", Label: "Google Client ID", IsSecret: false, EnvKey: "GOOGLE_CLIENT_ID"},
	{Key: "GOOGLE_CLIENT_SECRET", Section: "google_calendar", Label: "Google Client Secret", IsSecret: true, EnvKey: "GOOGLE_CLIENT_SECRET"},
	{Key: "GOOGLE_REDIRECT_URI", Section: "google_calendar", Label: "Google Redirect URI (opcional)", IsSecret: false, EnvKey: "GOOGLE_REDIRECT_URI"},
	{Key: "GOOGLE_WEBHOOK_TOKEN", Section: "google_calendar", Label: "Google Webhook Token", IsSecret: true, EnvKey: "GOOGLE_WEBHOOK_TOKEN"},
}

var platformSettingByKey = func() map[string]PlatformSettingDef {
	m := make(map[string]PlatformSettingDef, len(PlatformSettingCatalog))
	for _, d := range PlatformSettingCatalog {
		m[d.Key] = d
	}
	return m
}()

type platformSettingRow struct {
	SettingKey string    `db:"setting_key"`
	ValueText  *string   `db:"value_text"`
	ValueEnc   *string   `db:"value_enc"`
	IsSecret   bool      `db:"is_secret"`
	UpdatedAt  time.Time `db:"updated_at"`
}

type PlatformIntegrationsView struct {
	Values                      map[string]string `json:"values"`
	Configured                  map[string]bool   `json:"configured"`
	WhatsAppWebhookURL          string            `json:"whatsapp_webhook_url"`
	MercadoPagoWebhookURL       string            `json:"mercadopago_webhook_url"`
	MercadoPagoOAuthRedirectURI string            `json:"mercadopago_oauth_redirect_uri"`
	GoogleRedirectURI           string            `json:"google_redirect_uri"`
	GoogleWebhookURL            string            `json:"google_webhook_url"`
}

func normalizeBaseURL(raw string) string {
	b := strings.TrimRight(strings.TrimSpace(raw), "/")
	if b == "" {
		b = strings.TrimRight(strings.TrimSpace(os.Getenv("APP_URL")), "/")
	}
	if b == "" {
		b = "https://omniaclinical.hexalux.mx"
	}
	return b
}

// LoadPlatformIntegrationsView returns non-secret values in plain text and configured secrets masked as '********'.
func LoadPlatformIntegrationsView(ctx context.Context, baseURL string) PlatformIntegrationsView {
	base := normalizeBaseURL(baseURL)
	view := PlatformIntegrationsView{
		Values:                      make(map[string]string, len(PlatformSettingCatalog)),
		Configured:                  make(map[string]bool, len(PlatformSettingCatalog)),
		WhatsAppWebhookURL:          base + "/api/webhooks/whatsapp",
		MercadoPagoWebhookURL:       base + "/api/webhooks/mercadopago",
		MercadoPagoOAuthRedirectURI: base + "/api/tenants/integrations/mercadopago/oauth/callback",
		GoogleRedirectURI:           base + "/agenda/google/callback",
		GoogleWebhookURL:            base + "/api/webhooks/google-calendar",
	}

	rows, _ := db.Select[platformSettingRow](ctx,
		`select setting_key, value_text, value_enc, is_secret, updated_at from public.platform_integration_settings`,
	)
	byKey := make(map[string]platformSettingRow, len(rows))
	for _, r := range rows {
		byKey[r.SettingKey] = r
	}

	for _, def := range PlatformSettingCatalog {
		row, hasRow := byKey[def.Key]
		if def.IsSecret {
			hasVal := hasRow && row.ValueEnc != nil && strings.TrimSpace(*row.ValueEnc) != ""
			if !hasVal && def.EnvKey != "" && strings.TrimSpace(os.Getenv(def.EnvKey)) != "" {
				hasVal = true
			}
			view.Configured[def.Key] = hasVal
			if hasVal {
				view.Values[def.Key] = PlatformSecretMask
			} else {
				view.Values[def.Key] = ""
			}
			continue
		}

		val := ""
		if hasRow && row.ValueText != nil {
			val = strings.TrimSpace(*row.ValueText)
		}
		if val == "" && def.EnvKey != "" {
			val = strings.TrimSpace(os.Getenv(def.EnvKey))
		}
		if val == "" && def.Key == "META_GRAPH_VERSION" {
			val = "v24.0"
		}
		if val == "" && def.Key == "MERCADO_PAGO_ENVIRONMENT" {
			val = "sandbox"
		}
		if val == "" && def.Key == "GOOGLE_CALENDAR_ENABLED" {
			val = "true"
		}
		view.Values[def.Key] = val
		view.Configured[def.Key] = val != ""
	}

	return view
}

// SavePlatformSettings persists allowed platform keys. Secret values are encrypted with AES-256
// and existing secrets are preserved when the caller sends '********' or blank.
func SavePlatformSettings(ctx context.Context, input map[string]string, updatedByID int64) (int, error) {
	var updatedBy *int64
	if updatedByID > 0 {
		id := updatedByID
		updatedBy = &id
	}
	saved := 0
	for key, rawVal := range input {
		def, ok := platformSettingByKey[strings.TrimSpace(key)]
		if !ok {
			continue
		}
		val := strings.TrimSpace(rawVal)
		if def.IsSecret {
			if val == "" || val == PlatformSecretMask {
				continue
			}
			hasKey := strings.TrimSpace(os.Getenv("OMNIA_ENCRYPTION_KEYS")) != "" ||
				strings.TrimSpace(os.Getenv("OMNIA_ENCRYPTION_KEY")) != "" ||
				strings.TrimSpace(os.Getenv("SECURITY_KEYS")) != "" ||
				strings.TrimSpace(os.Getenv("APP_KEY")) != ""
			if !hasKey {
				if cfg := config.From(ctx); cfg != nil && strings.TrimSpace(cfg.App.Key) != "" {
					hasKey = true
				}
			}
			if strings.EqualFold(strings.TrimSpace(os.Getenv("APP_ENV")), "production") && !hasKey {
				return saved, errors.New("falta configurar OMNIA_ENCRYPTION_KEYS o APP_KEY en producción antes de guardar secretos de integración")
			}
			enc, err := security.EncryptVersioned(val)
			if err != nil {
				return saved, err
			}
			if _, err := db.Exec(ctx,
				`insert into public.platform_integration_settings (setting_key, value_text, value_enc, is_secret, updated_by, updated_at)
				 values (?, null, ?, true, ?, now())
				 on conflict (setting_key)
				 do update set value_text = null, value_enc = excluded.value_enc, is_secret = true, updated_by = excluded.updated_by, updated_at = now()`,
				def.Key, enc, updatedBy,
			); err != nil {
				return saved, err
			}
			saved++
			continue
		}

		if def.Key == "MERCADO_PAGO_ENVIRONMENT" {
			lower := strings.ToLower(val)
			if lower != "production" {
				lower = "sandbox"
			}
			val = lower
		}

		if _, err := db.Exec(ctx,
			`insert into public.platform_integration_settings (setting_key, value_text, value_enc, is_secret, updated_by, updated_at)
			 values (?, nullif(?, ''), null, false, ?, now())
			 on conflict (setting_key)
			 do update set value_text = excluded.value_text, value_enc = null, is_secret = false, updated_by = excluded.updated_by, updated_at = now()`,
			def.Key, val, updatedBy,
		); err != nil {
			return saved, err
		}
		saved++
	}
	return saved, nil
}

// GetPlatformSetting decrypts a setting from DB, falling back to its matching environment variable.
func GetPlatformSetting(ctx context.Context, key string) string {
	def, ok := platformSettingByKey[strings.TrimSpace(key)]
	if !ok {
		return ""
	}
	row, err := db.SelectOne[platformSettingRow](ctx,
		`select setting_key, value_text, value_enc, is_secret, updated_at
		 from public.platform_integration_settings
		 where setting_key = ? limit 1`,
		def.Key,
	)
	if err == nil {
		if def.IsSecret && row.ValueEnc != nil && strings.TrimSpace(*row.ValueEnc) != "" {
			if dec, derr := security.DecryptVersioned(*row.ValueEnc); derr == nil {
				return strings.TrimSpace(dec)
			}
		}
		if !def.IsSecret && row.ValueText != nil && strings.TrimSpace(*row.ValueText) != "" {
			return strings.TrimSpace(*row.ValueText)
		}
	}
	if def.EnvKey != "" {
		return strings.TrimSpace(os.Getenv(def.EnvKey))
	}
	return ""
}
