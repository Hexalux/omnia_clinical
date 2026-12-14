package integrations

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNormalizePhoneE164AndReceptionQRLink(t *testing.T) {
	if got := NormalizePhoneE164("(961) 809-3679", "52"); got != "529618093679" {
		t.Fatalf("expected 529618093679, got %q", got)
	}
	if got := NormalizePhoneE164("+52 1 55 1234 5678", "52"); got != "5215512345678" {
		t.Fatalf("expected 5215512345678, got %q", got)
	}

	link := BuildReceptionQRLink("529618093679", "Clínica Norte")
	if !strings.HasPrefix(link, "https://wa.me/529618093679?text=") {
		t.Fatalf("unexpected reception QR link: %q", link)
	}
}

func TestVerifyWebhookSignature(t *testing.T) {
	secret := "meta-app-secret-2026"
	body := []byte(`{"object":"whatsapp_business_account","entry":[]}`)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	sig := "sha256=" + hex.EncodeToString(mac.Sum(nil))

	if !VerifyWebhookSignature(secret, body, sig) {
		t.Fatal("expected valid HMAC signature to pass")
	}
	if VerifyWebhookSignature(secret, body, "sha256=deadbeef") {
		t.Fatal("expected invalid HMAC signature to fail")
	}
	if VerifyWebhookSignature("", body, sig) {
		t.Fatal("expected empty secret to fail")
	}
}

func TestSendTemplatePayload(t *testing.T) {
	var captured map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Errorf("missing bearer auth header")
		}
		_ = json.NewDecoder(r.Body).Decode(&captured)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"messages":[{"id":"wamid.HBgM123"}]}`))
	}))
	defer srv.Close()

	client := &WhatsAppClient{
		BaseURL:       srv.URL,
		PhoneNumberID: "123456789",
		AccessToken:   "test-token",
		HTTPClient:    srv.Client(),
	}

	res, err := client.SendTemplate(context.Background(), WhatsAppTemplateRequest{
		To:               "9618093679",
		TemplateName:     "omnia_cita_confirmacion",
		LanguageCode:     "es_MX",
		BodyParams:       []string{"Ana López", "Clínica Norte", "15/12/2026", "10:00", "Sucursal Centro"},
		DocumentURL:      "https://omnia.clinical/recetas/REC-001.pdf",
		DocumentFilename: "receta-REC-001.pdf",
	})
	if err != nil {
		t.Fatalf("SendTemplate failed: %v", err)
	}
	if res.MessageID != "wamid.HBgM123" || res.Recipient != "529618093679" {
		t.Fatalf("unexpected send result: %+v", res)
	}
	if captured["type"] != "template" {
		t.Fatalf("expected payload type=template, got %v", captured["type"])
	}
}
