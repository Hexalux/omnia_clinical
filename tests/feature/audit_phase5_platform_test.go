package feature_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/integrations"
	"app/jobs"
	"app/mails"
	"app/models"
	"app/tests"
)

func TestPhase5PlatformMessagingMercadoPagoAndAPI(t *testing.T) {
	// 1. WhatsApp Cloud API real transport verified with httptest fake + consent guard
	waServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-wa-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"messages":[{"id":"wamid.HBgL5215512345678"}]}`))
	}))
	defer waServer.Close()

	waClient := &integrations.WhatsAppClient{
		BaseURL:       waServer.URL,
		PhoneNumberID: "123456789",
		AccessToken:   "test-wa-token",
		HTTPClient:    waServer.Client(),
	}

	// Without consent -> ErrConsentRequired
	err := (jobs.DispatchClinicMessage{
		TenantID:        1,
		MessageID:       10,
		Channel:         "whatsapp",
		Recipient:       "5215512345678",
		Body:            "Recordatorio de cita mañana a las 10:00.",
		ConsentVerified: false,
		WhatsAppClient:  waClient,
	}).Handle(t.Context())
	if !errors.Is(err, integrations.ErrConsentRequired) {
		t.Fatalf("expected ErrConsentRequired, got %v", err)
	}

	// With consent -> real HTTP call succeeds
	err = (jobs.DispatchClinicMessage{
		TenantID:        1,
		MessageID:       11,
		Channel:         "whatsapp",
		Recipient:       "5215512345678",
		Body:            "Recordatorio de cita mañana a las 10:00.",
		ConsentVerified: true,
		WhatsAppClient:  waClient,
	}).Handle(t.Context())
	if err != nil {
		t.Fatalf("WhatsApp dispatch with consent failed: %v", err)
	}

	// 2. MercadoPago Checkout Pro verified with httptest fake
	mpServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"pref-12345","init_point":"https://www.mercadopago.com.mx/checkout/v1/redirect?pref_id=pref-12345","sandbox_init_point":"https://sandbox.mercadopago.com.mx/checkout/v1/redirect?pref_id=pref-12345"}`))
	}))
	defer mpServer.Close()

	mpClient := &integrations.MercadoPagoClient{
		BaseURL:     mpServer.URL,
		AccessToken: "TEST-MP-TOKEN",
		HTTPClient:  mpServer.Client(),
	}
	pref, err := mpClient.CreatePreference(t.Context(), integrations.CheckoutPreferenceInput{
		Title:             "Suscripción Omnia Clinical Pro",
		UnitPrice:         1990.00,
		ExternalReference: "tenant-1-sub",
	})
	if err != nil || pref.ID != "pref-12345" {
		t.Fatalf("MercadoPago CreatePreference failed: %+v err=%v", pref, err)
	}

	// 3. Email channel via DispatchClinicMessage + API /api/v1/user + /api/v1/integration/events + Admin resend activation
	client := tests.New(t)
	emails := mailtest.New(client)
	ctx := client.Context()

	err = (jobs.DispatchClinicMessage{
		TenantID:        1,
		MessageID:       12,
		Channel:         "email",
		Recipient:       "paciente@omnia.clinical",
		Subject:         "Confirmación de cita",
		Body:            "Tu cita fue confirmada.",
		ConsentVerified: true,
	}).Handle(ctx)
	if err != nil {
		t.Fatalf("Email dispatch failed: %v", err)
	}
	if len(emails.Queued[mail.Message]()) != 1 {
		t.Fatalf("expected 1 queued email message, got %d", len(emails.Queued[mail.Message]()))
	}

	tenant := models.Tenant{Name: "Clínica Platform 5", IsActive: true, Estado: "activo"}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatal(err)
	}
	hashed, _ := hash.Make(ctx, "Phase5Secret#1")
	admin := client.Create(factories.User)
	_ = model.Update(ctx, &admin, db.Values{
		"tenant_id": tenant.ID,
		"role":      "super_admin",
		"password":  hashed,
	})
	admin, _ = model.Find[models.User](ctx, admin.ID)
	grantFullAccess(ctx, tenant.ID, admin.ID)

	// Issue Bearer token with api:read + integracion:send
	tokResp := client.PostJSON("/api/v1/auth/tokens", map[string]any{
		"email":       admin.Email,
		"password":    "Phase5Secret#1",
		"device_name": "phase5-bot",
		"scopes":      []string{"api:read", "integracion:send"},
	}).AssertCreated()
	var tokBody struct {
		AccessToken string `json:"access_token"`
	}
	_ = json.Unmarshal([]byte(tokResp.Body), &tokBody)

	authed := client.WithHeader("Authorization", "Bearer "+tokBody.AccessToken)
	authed.GetJSON("/api/v1/user").AssertOK().AssertSee(admin.Email)

	authed.PostJSON("/api/v1/integration/events", map[string]any{
		"event_type":      "lab.result.ready",
		"idempotency_key": "evt-2026-0001",
		"source":          "lis-edge",
		"payload":         map[string]any{"order_id": 42},
	}).AssertStatus(http.StatusAccepted).AssertSee("accepted")

	// The clinic's administrator has not activated the account yet.
	pending := models.User{TenantID: &tenant.ID, Name: "Admin pendiente", Email: "pendiente-phase5@clinica.mx", Role: "tenant_admin", Password: hashed, PasswordChangeRequired: true}
	if err := model.Create(ctx, &pending); err != nil {
		t.Fatal(err)
	}

	// Admin resend activation sends TenantAdminInvitation right away, so the panel can show a delivery error.
	client.ActingAs(&admin).Post(fmt.Sprintf("/admin/tenants/%d/reenviar-activacion", tenant.ID), nil).
		AssertRedirect("/admin")

	if len(emails.Sent[mails.TenantAdminInvitation]()) != 1 {
		t.Fatalf("expected 1 sent TenantAdminInvitation, got %d", len(emails.Sent[mails.TenantAdminInvitation]()))
	}
}
