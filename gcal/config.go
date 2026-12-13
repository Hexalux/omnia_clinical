package gcal

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"time"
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
	clientID := strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_ID"))
	clientSecret := strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_SECRET"))
	redirectURI := strings.TrimSpace(os.Getenv("GOOGLE_REDIRECT_URI"))
	appURL := strings.TrimRight(strings.TrimSpace(os.Getenv("APP_URL")), "/")
	if redirectURI == "" && appURL != "" {
		redirectURI = appURL + "/agenda/google/callback"
	}
	webhookURL := ""
	if appURL != "" {
		webhookURL = appURL + "/api/webhooks/google-calendar"
	}
	enabledEnv := strings.ToLower(strings.TrimSpace(os.Getenv("GOOGLE_CALENDAR_ENABLED")))
	enabled := (enabledEnv == "" || enabledEnv == "true" || enabledEnv == "1") && clientID != "" && clientSecret != ""

	return Config{
		Enabled:      enabled,
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURI:  redirectURI,
		WebhookToken: strings.TrimSpace(os.Getenv("GOOGLE_WEBHOOK_TOKEN")),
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
