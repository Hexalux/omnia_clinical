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

var ErrMercadoPagoNotConfigured = errors.New("mercadopago no está configurado (MERCADOPAGO_ACCESS_TOKEN)")

type MercadoPagoClient struct {
	BaseURL     string
	AccessToken string
	HTTPClient  *http.Client
}

type CheckoutPreferenceInput struct {
	Title             string  `json:"title"`
	Quantity          int     `json:"quantity"`
	UnitPrice         float64 `json:"unit_price"`
	CurrencyID        string  `json:"currency_id"`
	ExternalReference string  `json:"external_reference"`
	NotificationURL   string  `json:"notification_url,omitempty"`
}

type CheckoutPreferenceResult struct {
	ID               string `json:"id"`
	InitPoint        string `json:"init_point"`
	SandboxInitPoint string `json:"sandbox_init_point"`
}

func NewMercadoPagoClientFromEnv() *MercadoPagoClient {
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("MERCADOPAGO_BASE_URL")), "/")
	if base == "" {
		base = "https://api.mercadopago.com"
	}
	return &MercadoPagoClient{
		BaseURL:     base,
		AccessToken: strings.TrimSpace(os.Getenv("MERCADOPAGO_ACCESS_TOKEN")),
		HTTPClient:  &http.Client{Timeout: 15 * time.Second},
	}
}

func (c *MercadoPagoClient) CreatePreference(ctx context.Context, in CheckoutPreferenceInput) (CheckoutPreferenceResult, error) {
	if c == nil || c.AccessToken == "" {
		return CheckoutPreferenceResult{}, ErrMercadoPagoNotConfigured
	}
	if in.Quantity <= 0 {
		in.Quantity = 1
	}
	if in.CurrencyID == "" {
		in.CurrencyID = "MXN"
	}
	payload := map[string]any{
		"items": []map[string]any{
			{
				"title":       in.Title,
				"quantity":    in.Quantity,
				"unit_price":  in.UnitPrice,
				"currency_id": in.CurrencyID,
			},
		},
		"external_reference": in.ExternalReference,
	}
	if strings.TrimSpace(in.NotificationURL) != "" {
		payload["notification_url"] = strings.TrimSpace(in.NotificationURL)
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return CheckoutPreferenceResult{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(c.BaseURL, "/")+"/checkout/preferences", bytes.NewReader(raw))
	if err != nil {
		return CheckoutPreferenceResult{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.AccessToken)

	hc := c.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: 15 * time.Second}
	}
	resp, err := hc.Do(req)
	if err != nil {
		return CheckoutPreferenceResult{}, fmt.Errorf("mercadopago request failed: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return CheckoutPreferenceResult{}, fmt.Errorf("mercadopago HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var out CheckoutPreferenceResult
	if err := json.Unmarshal(body, &out); err != nil {
		return CheckoutPreferenceResult{}, err
	}
	return out, nil
}
