package gcal

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"time"

	"app/integrations"
)

type Config struct {
	Enabled      bool
	ClientID     string
	ClientSecret string
	RedirectURI  string
	WebhookToken string
	WebhookURL   string
}

func LoadConfig() Config {
	return buildConfig(
		os.Getenv("GOOGLE_CLIENT_ID"),
		os.Getenv("GOOGLE_CLIENT_SECRET"),
		os.Getenv("GOOGLE_REDIRECT_URI"),
		os.Getenv("GOOGLE_WEBHOOK_TOKEN"),
		os.Getenv("GOOGLE_CALENDAR_ENABLED"),
	)
}

// LoadConfigFromContext reads Google Calendar credentials from Super-Admin
// platform_integration_settings (AES-256) with automatic fallback to .env.
func LoadConfigFromContext(ctx context.Context) Config {
	return buildConfig(
		integrations.GetPlatformSetting(ctx, "GOOGLE_CLIENT_ID"),
		integrations.GetPlatformSetting(ctx, "GOOGLE_CLIENT_SECRET"),
		integrations.GetPlatformSetting(ctx, "GOOGLE_REDIRECT_URI"),
		integrations.GetPlatformSetting(ctx, "GOOGLE_WEBHOOK_TOKEN"),
		integrations.GetPlatformSetting(ctx, "GOOGLE_CALENDAR_ENABLED"),
	)
}

func buildConfig(clientID, clientSecret, redirectURI, webhookToken, enabledEnv string) Config {
	clientID = strings.TrimSpace(clientID)
	clientSecret = strings.TrimSpace(clientSecret)
	redirectURI = strings.TrimSpace(redirectURI)
	appURL := strings.TrimRight(strings.TrimSpace(os.Getenv("APP_URL")), "/")
	if redirectURI == "" && appURL != "" {
		redirectURI = appURL + "/agenda/google/callback"
	}
	webhookURL := ""
	if appURL != "" {
		webhookURL = appURL + "/api/webhooks/google-calendar"
	}
	enabledEnv = strings.ToLower(strings.TrimSpace(enabledEnv))
	enabled := (enabledEnv == "" || enabledEnv == "true" || enabledEnv == "1") && clientID != "" && clientSecret != ""

	return Config{
		Enabled:      enabled,
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURI:  redirectURI,
		WebhookToken: strings.TrimSpace(webhookToken),
		WebhookURL:   webhookURL,
	}
}

func stateSigningKey() []byte {
	key := strings.TrimSpace(os.Getenv("APP_KEY"))
	if key == "" {
		key = "omnia-clinical-gcal-state-dev-key"
	}
	sum := sha256.Sum256([]byte("gcal-oauth-state:" + key))
	return sum[:]
}

type OAuthState struct {
	TenantID int64 `json:"t"`
	UserID   int64 `json:"u"`
	IssuedAt int64 `json:"iat"`
}

func BuildState(tenantID, userID int64) (string, error) {
	payload, err := json.Marshal(OAuthState{
		TenantID: tenantID,
		UserID:   userID,
		IssuedAt: time.Now().UTC().Unix(),
	})
	if err != nil {
		return "", err
	}
	mac := hmac.New(sha256.New, stateSigningKey())
	mac.Write(payload)
	sig := mac.Sum(nil)
	return base64.RawURLEncoding.EncodeToString(payload) + "." + base64.RawURLEncoding.EncodeToString(sig), nil
}

func ParseState(raw string) (OAuthState, error) {
	parts := strings.Split(strings.TrimSpace(raw), ".")
	if len(parts) != 2 {
		return OAuthState{}, errors.New("estado OAuth inválido")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return OAuthState{}, errors.New("estado OAuth malformado")
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return OAuthState{}, errors.New("firma OAuth malformada")
	}
	mac := hmac.New(sha256.New, stateSigningKey())
	mac.Write(payload)
	if !hmac.Equal(sig, mac.Sum(nil)) {
		return OAuthState{}, errors.New("firma OAuth inválida")
	}
	var st OAuthState
	if err := json.Unmarshal(payload, &st); err != nil {
		return OAuthState{}, errors.New("payload OAuth inválido")
	}
	if time.Since(time.Unix(st.IssuedAt, 0)) > 15*time.Minute {
		return OAuthState{}, errors.New("la solicitud de conexión con Google expiró; intenta de nuevo")
	}
	return st, nil
}
