package integrations

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

var (
	ErrWhatsAppNotConfigured = errors.New("whatsapp cloud api no está configurado (WHATSAPP_PHONE_NUMBER_ID / WHATSAPP_ACCESS_TOKEN)")
	ErrConsentRequired       = errors.New("el destinatario no cuenta con consentimiento vigente para mensajería")
)

type WhatsAppClient struct {
	BaseURL       string
	PhoneNumberID string
	AccessToken   string
	HTTPClient    *http.Client
}

type WhatsAppSendResult struct {
	MessageID string `json:"message_id"`
	Recipient string `json:"recipient"`
	Status    string `json:"status"`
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
		HTTPClient:    &http.Client{Timeout: 12 * time.Second},
	}
}

func (c *WhatsAppClient) Configured() bool {
	return c != nil && c.PhoneNumberID != "" && c.AccessToken != ""
}

func (c *WhatsAppClient) SendText(ctx context.Context, to, body string) (WhatsAppSendResult, error) {
	if !c.Configured() {
		return WhatsAppSendResult{}, ErrWhatsAppNotConfigured
	}
	to = strings.TrimSpace(to)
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
