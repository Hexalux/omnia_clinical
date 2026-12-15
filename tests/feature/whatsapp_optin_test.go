package feature_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.laravel.com/model"

	"app/actions"
	"app/integrations"
	"app/models"
	"app/tests"
)

func TestWhatsAppOptInEnforcementWebhookAndRevocation(t *testing.T) {
	t.Setenv("WHATSAPP_VERIFY_TOKEN", "verify-secret-2026")
	t.Setenv("WHATSAPP_APP_SECRET", "app-secret-2026")

	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Clínica WhatsApp", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatalf("create tenant: %v", err)
	}

	// 1. Sending template WITHOUT opt-in MUST fail with ErrConsentRequired
	waSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"messages":[{"id":"wamid.test.1"}]}`))
	}))
	defer waSrv.Close()
	waClient := &integrations.WhatsAppClient{
		BaseURL:       waSrv.URL,
		PhoneNumberID: "999",
		AccessToken:   "tok",
		HTTPClient:    waSrv.Client(),
	}

	_, err := actions.SendAppointmentConfirmation(ctx, waClient, actions.AppointmentWhatsAppInput{
		TenantID:    tenant.ID,
		CitaID:      101,
		PatientName: "Carlos Ruiz",
		Phone:       "9611112233",
		ClinicName:  tenant.Name,
		DateLabel:   "15/12/2026",
		TimeLabel:   "09:30",
	})
	if err != integrations.ErrConsentRequired {
		t.Fatalf("expected ErrConsentRequired without opt-in, got %v", err)
	}

	// 2. Meta GET webhook challenge verification (supports standard hub.mode / hub.verify_token)
	verifyRes := client.Get("/api/v1/webhooks/whatsapp?hub.mode=subscribe&hub.verify_token=verify-secret-2026&hub.challenge=123456")
	verifyRes.AssertOK()
	if strings.TrimSpace(verifyRes.Body) != "123456" {
		t.Fatalf("expected hub.challenge echo 123456, got %q", verifyRes.Body)
	}

	// 3. Inbound message (Reception QR scan) records opt-in automatically
	outcome, err := actions.HandleInboundWhatsAppMessage(ctx, actions.InboundWhatsAppEvent{
		TenantID:    tenant.ID,
		FromPhone:   "529611112233",
		ProfileName: "Carlos Ruiz",
		MessageID:   "wamid.inbound.qr.1",
		TextBody:    "Hola, autorizo recibir confirmación de mi cita",
	})
	if err != nil || outcome != "optin_recorded" {
		t.Fatalf("expected optin_recorded, got outcome=%q err=%v", outcome, err)
	}

	// 4. Now sending appointment confirmation succeeds and logs message
	sendRes, err := actions.SendAppointmentConfirmation(ctx, waClient, actions.AppointmentWhatsAppInput{
		TenantID:    tenant.ID,
		CitaID:      101,
		PatientName: "Carlos Ruiz",
		Phone:       "9611112233",
		ClinicName:  tenant.Name,
		DateLabel:   "15/12/2026",
		TimeLabel:   "09:30",
	})
	if err != nil || sendRes.MessageID != "wamid.test.1" {
		t.Fatalf("expected template send to succeed after opt-in, got res=%+v err=%v", sendRes, err)
	}

	// 5. Patient replies "BAJA" -> revokes opt-in immediately; subsequent send is blocked again
	outcome, err = actions.HandleInboundWhatsAppMessage(ctx, actions.InboundWhatsAppEvent{
		TenantID:  tenant.ID,
		FromPhone: "529611112233",
		MessageID: "wamid.inbound.baja.1",
		TextBody:  "BAJA",
	})
	if err != nil || outcome != "revoked" {
		t.Fatalf("expected revoked on BAJA, got outcome=%q err=%v", outcome, err)
	}

	_, err = actions.SendAppointmentReminder24h(ctx, waClient, actions.AppointmentWhatsAppInput{
		TenantID:    tenant.ID,
		CitaID:      101,
		PatientName: "Carlos Ruiz",
		Phone:       "9611112233",
		ClinicName:  tenant.Name,
		DateLabel:   "15/12/2026",
		TimeLabel:   "09:30",
	})
	if err != integrations.ErrConsentRequired {
		t.Fatalf("expected ErrConsentRequired after BAJA revocation, got %v", err)
	}

	// 6. Verify HMAC signature helper on webhook POST
	payload := `{"object":"whatsapp_business_account","entry":[]}`
	mac := hmac.New(sha256.New, []byte("app-secret-2026"))
	mac.Write([]byte(payload))
	sig := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	if !integrations.VerifyWebhookSignature("app-secret-2026", []byte(payload), sig) {
		t.Fatal("expected HMAC signature to verify")
	}
}
