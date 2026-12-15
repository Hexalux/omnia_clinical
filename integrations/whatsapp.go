package integrations

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

var (
	ErrWhatsAppNotConfigured = errors.New("whatsapp cloud api no está configurado (WHATSAPP_PHONE_NUMBER_ID / WHATSAPP_ACCESS_TOKEN)")
	ErrConsentRequired       = errors.New("el destinatario no cuenta con consentimiento vigente (opt-in) para mensajería de WhatsApp")
)

type WhatsAppClient struct {
	BaseURL       string
	PhoneNumberID string
	AccessToken   string
	BusinessPhone string
	HTTPClient    *http.Client
}

type WhatsAppSendResult struct {
	MessageID string `json:"message_id"`
	Recipient string `json:"recipient"`
	Status    string `json:"status"`
}

type WhatsAppTemplateRequest struct {
	To               string
	TemplateName     string
	LanguageCode     string // default "es_MX"
	BodyParams       []string
	DocumentURL      string // optional PDF/image link for prescriptions or lab results
	DocumentFilename string
}

func NewWhatsAppClientFromEnv() *WhatsAppClient {
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("WHATSAPP_API_URL")), "/")
	if base == "" {
		base = "https://graph.facebook.com/v21.0"
	}
	return &WhatsAppClient{
		BaseURL:       base,
		PhoneNumberID: strings.TrimSpace(os.Getenv("WHATSAPP_PHONE_NUMBER_ID")),
		AccessToken:   strings.TrimSpace(os.Getenv("WHATSAPP_ACCESS_TOKEN")),
		BusinessPhone: NormalizePhoneE164(os.Getenv("WHATSAPP_BUSINESS_PHONE"), "52"),
		HTTPClient:    &http.Client{Timeout: 12 * time.Second},
	}
}

func (c *WhatsAppClient) Configured() bool {
	return c != nil && c.PhoneNumberID != "" && c.AccessToken != ""
}

// NormalizePhoneE164 strips non-digits and prepends defaultCountryCode (e.g. "52") for 10-digit local numbers.
func NormalizePhoneE164(raw, defaultCountryCode string) string {
	var b strings.Builder
	for _, r := range raw {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	digits := b.String()
	if digits == "" {
		return ""
	}
	if len(digits) == 10 && defaultCountryCode != "" {
		return defaultCountryCode + digits
	}
	return digits
}

// VerifyWebhookSignature validates Meta's X-Hub-Signature-256 header using constant-time HMAC-SHA256.
func VerifyWebhookSignature(appSecret string, rawBody []byte, signatureHeader string) bool {
	appSecret = strings.TrimSpace(appSecret)
	if appSecret == "" || len(rawBody) == 0 {
		return false
	}
	mac := hmac.New(sha256.New, []byte(appSecret))
	mac.Write(rawBody)
	expected := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	return subtle.ConstantTimeCompare([]byte(expected), []byte(strings.TrimSpace(signatureHeader))) == 1
}

// BuildReceptionQRLink generates a wa.me link with a pre-filled opt-in message for clinic reception desks.
func BuildReceptionQRLink(businessPhoneE164, clinicName string) string {
	phone := NormalizePhoneE164(businessPhoneE164, "52")
	if phone == "" {
		return ""
	}
	clinic := strings.TrimSpace(clinicName)
	if clinic == "" {
		clinic = "la clínica"
	}
	prefill := fmt.Sprintf("Hola, autorizo a %s enviarme por WhatsApp la confirmación de mi cita, recordatorio 24h antes, recetas y resultados de estudios.", clinic)
	return fmt.Sprintf("https://wa.me/%s?text=%s", phone, url.QueryEscape(prefill))
}

func (c *WhatsAppClient) SendText(ctx context.Context, to, body string) (WhatsAppSendResult, error) {
	if !c.Configured() {
		return WhatsAppSendResult{}, ErrWhatsAppNotConfigured
	}
	to = NormalizePhoneE164(to, "52")
	body = strings.TrimSpace(body)
	if to == "" || body == "" {
		return WhatsAppSendResult{}, errors.New("destinatario y mensaje son obligatorios")
	}

	payload := map[string]any{
		"messaging_product": "whatsapp",
		"recipient_type":    "individual",
		"to":                to,
		"type":              "text",
		"text": map[string]any{
			"preview_url": false,
			"body":        body,
		},
	}
	return c.postMessage(ctx, to, payload)
}

// SendTemplate sends a Meta-approved Utility template (appointment_update, prescription, lab results).
func (c *WhatsAppClient) SendTemplate(ctx context.Context, req WhatsAppTemplateRequest) (WhatsAppSendResult, error) {
	if !c.Configured() {
		return WhatsAppSendResult{}, ErrWhatsAppNotConfigured
	}
	to := NormalizePhoneE164(req.To, "52")
	tpl := strings.TrimSpace(req.TemplateName)
	if to == "" || tpl == "" {
		return WhatsAppSendResult{}, errors.New("destinatario y nombre de plantilla son obligatorios")
	}
	lang := strings.TrimSpace(req.LanguageCode)
	if lang == "" {
		lang = "es_MX"
	}

	components := make([]map[string]any, 0, 2)
	if strings.TrimSpace(req.DocumentURL) != "" {
		doc := map[string]any{"link": strings.TrimSpace(req.DocumentURL)}
		if fn := strings.TrimSpace(req.DocumentFilename); fn != "" {
			doc["filename"] = fn
		}
		components = append(components, map[string]any{
			"type": "header",
			"parameters": []map[string]any{
				{"type": "document", "document": doc},
			},
		})
	}
	if len(req.BodyParams) > 0 {
		params := make([]map[string]any, 0, len(req.BodyParams))
		for _, v := range req.BodyParams {
			params = append(params, map[string]any{"type": "text", "text": v})
		}
		components = append(components, map[string]any{
			"type":       "body",
			"parameters": params,
		})
	}

	templateObj := map[string]any{
		"name":     tpl,
		"language": map[string]string{"code": lang},
	}
	if len(components) > 0 {
		templateObj["components"] = components
	}

	payload := map[string]any{
		"messaging_product": "whatsapp",
		"recipient_type":    "individual",
		"to":                to,
		"type":              "template",
		"template":          templateObj,
	}
	return c.postMessage(ctx, to, payload)
}

func (c *WhatsAppClient) postMessage(ctx context.Context, to string, payload map[string]any) (WhatsAppSendResult, error) {
	rawBody, err := json.Marshal(payload)
	if err != nil {
		return WhatsAppSendResult{}, err
	}

	endpoint := fmt.Sprintf("%s/%s/messages", strings.TrimRight(c.BaseURL, "/"), c.PhoneNumberID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(rawBody))
	if err != nil {
		return WhatsAppSendResult{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.AccessToken)

	hc := c.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: 12 * time.Second}
	}
	resp, err := hc.Do(req)
	if err != nil {
		return WhatsAppSendResult{}, fmt.Errorf("whatsapp request failed: %w", err)
	}
	defer resp.Body.Close()
	respBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return WhatsAppSendResult{}, fmt.Errorf("whatsapp HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(respBytes)))
	}

	var parsed struct {
		Messages []struct {
			ID string `json:"id"`
		} `json:"messages"`
	}
	_ = json.Unmarshal(respBytes, &parsed)
	msgID := ""
	if len(parsed.Messages) > 0 {
		msgID = parsed.Messages[0].ID
	}

	return WhatsAppSendResult{
		MessageID: msgID,
		Recipient: to,
		Status:    "sent",
	}, nil
}
