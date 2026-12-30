package gcal

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"app/legacy"
)

func TestOAuthStateRoundtripAndTamperRejection(t *testing.T) {
	t.Setenv("APP_KEY", "test-omnia-gcal-key-2026")

	state, err := BuildState(42, 7)
	if err != nil {
		t.Fatalf("BuildState failed: %v", err)
	}
	parsed, err := ParseState(state)
	if err != nil {
		t.Fatalf("ParseState failed: %v", err)
	}
	if parsed.TenantID != 42 || parsed.UserID != 7 {
		t.Fatalf("unexpected state payload: %+v", parsed)
	}
	if _, err := ParseState(state + "x"); err == nil {
		t.Fatal("expected tampered state to fail verification")
	}
}

func TestBuildGoogleEventPrivacyModes(t *testing.T) {
	name := "María López"
	motivo := "Control hipertensión"
	start := time.Date(2026, 12, 15, 16, 0, 0, 0, time.UTC)
	end := start.Add(45 * time.Minute)
	cita := legacy.AgendaCita{
		ID:           101,
		TenantID:     5,
		Estado:       "confirmada",
		IniciaEn:     start,
		TerminaEn:    &end,
		Motivo:       &motivo,
		ProspectoNom: &name,
	}

	discreet := BuildGoogleEventFromCita(cita, "discreet", false)
	if strings.Contains(discreet.Summary, "María") || strings.Contains(discreet.Description, "hipertensión") {
		t.Fatalf("discreet mode leaked patient details: %+v", discreet)
	}
	if discreet.ExtendedProperties.Private["omnia_cita_id"] != "101" {
		t.Fatalf("expected omnia_cita_id=101, got %+v", discreet.ExtendedProperties)
	}

	full := BuildGoogleEventFromCita(cita, "full", true)
	if !strings.Contains(full.Summary, "María López") {
		t.Fatalf("full mode expected patient name in summary, got %q", full.Summary)
	}
	if full.ConferenceData == nil || full.ConferenceData.CreateRequest == nil {
		t.Fatal("expected Google Meet conferenceData when createMeet=true")
	}
}

func TestClientHTTPRoundtripAndSyncTokenGone(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(TokenResponse{
			AccessToken:  "access-xyz",
			RefreshToken: "refresh-xyz",
			ExpiresIn:    3600,
		})
	})
	mux.HandleFunc("/users/me/calendarList", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"items": []CalendarListEntry{
				{ID: "primary", Summary: "Dr. Juan", Primary: true, AccessRole: "owner"},
				{ID: "consultorio@group.calendar.google.com", Summary: "Consultorio Omnia", Primary: false, AccessRole: "owner"},
			},
		})
	})
	mux.HandleFunc("/calendars/primary/events", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			_ = json.NewEncoder(w).Encode(Event{
				ID:          "evt-123",
				HangoutLink: "https://meet.google.com/abc-defg-hij",
			})
			return
		}
		if r.URL.Query().Get("syncToken") == "stale-token" {
			w.WriteHeader(http.StatusGone)
			return
		}
		_ = json.NewEncoder(w).Encode(EventsListResponse{
			Items:         []Event{{ID: "ext-1", Summary: "Junta personal"}},
			NextSyncToken: "sync-v2",
		})
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()

	client := NewClient(Config{
		Enabled:      true,
		ClientID:     "cid",
		ClientSecret: "csec",
		RedirectURI:  "https://omniaclinical.hexalux.mx/agenda/google/callback",
	})
	client.TokenURL = srv.URL + "/token"
	client.CalendarBaseURL = srv.URL

	ctx := context.Background()
	tok, err := client.ExchangeCode(ctx, "auth-code-1")
	if err != nil || tok.AccessToken != "access-xyz" {
		t.Fatalf("ExchangeCode failed: tok=%+v err=%v", tok, err)
	}

	created, err := client.CreateEvent(ctx, tok.AccessToken, "primary", Event{Summary: "Consulta"}, true)
	if err != nil || created.ID != "evt-123" || created.MeetURL() != "https://meet.google.com/abc-defg-hij" {
		t.Fatalf("CreateEvent unexpected: %+v err=%v", created, err)
	}

	if _, err := client.ListEvents(ctx, tok.AccessToken, "primary", "stale-token", time.Time{}, time.Time{}); !errors.Is(err, ErrSyncTokenExpired) {
		t.Fatalf("expected ErrSyncTokenExpired on 410 Gone, got %v", err)
	}

	list, err := client.ListEvents(ctx, tok.AccessToken, "primary", "", time.Now(), time.Now().Add(time.Hour))
	if err != nil || len(list.Items) != 1 || list.NextSyncToken != "sync-v2" {
		t.Fatalf("ListEvents unexpected: %+v err=%v", list, err)
	}

	cals, err := client.ListCalendars(ctx, tok.AccessToken)
	if err != nil || len(cals) != 2 || cals[1].Summary != "Consultorio Omnia" {
		t.Fatalf("ListCalendars unexpected: %+v err=%v", cals, err)
	}
}

func TestRefreshTokenInvalidGrantReturnsErrTokenRevoked(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"invalid_grant","error_description":"Token has been expired or revoked."}`))
	}))
	defer srv.Close()

	client := NewClient(Config{Enabled: true, ClientID: "cid", ClientSecret: "csec"})
	client.TokenURL = srv.URL

	_, err := client.RefreshToken(context.Background(), "expired-refresh-token")
	if !errors.Is(err, ErrTokenRevoked) {
		t.Fatalf("expected ErrTokenRevoked on invalid_grant, got %v", err)
	}
}

func TestConnectionPublicDetectsNeedsReauth(t *testing.T) {
	rawErr := `google oauth error (400): { "error": "invalid_grant", "error_description": "Token has been expired or revoked." }`
	conn := &Connection{
		ID:            9,
		GoogleEmail:   "doc@clinic.mx",
		CalendarID:    "primary",
		PrivacyMode:   "discreet",
		SyncEnabled:   true,
		LastSyncError: &rawErr,
	}
	pub := conn.Public(true)
	if !pub.NeedsReauth {
		t.Fatal("expected NeedsReauth=true when last_sync_error contains invalid_grant")
	}
	if pub.LastSyncError != revokedTokenMessage {
		t.Fatalf("expected friendly Spanish message, got %q", pub.LastSyncError)
	}
	if pub.WebhookActive {
		t.Fatal("expected WebhookActive=false when NeedsReauth=true")
	}

	transient := "dial tcp: timeout"
	conn.LastSyncError = &transient
	pub2 := conn.Public(true)
	if pub2.NeedsReauth {
		t.Fatal("expected NeedsReauth=false for transient network error")
	}
}
